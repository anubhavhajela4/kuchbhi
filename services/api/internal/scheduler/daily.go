package scheduler

import (
	"context"
	"fmt"
	"log/slog"
	"sort"
	"strings"
	"time"

	"github.com/anubhavhajela4/kuchbhi/services/api/internal/planner"
	"github.com/anubhavhajela4/kuchbhi/services/api/internal/profiles"
	profilesync "github.com/anubhavhajela4/kuchbhi/services/api/internal/sync"
)

type Config struct {
	Enabled    bool
	TimeOfDay  string
	Location   string
	RunOnStart bool
}

type Service struct {
	config   Config
	logger   *slog.Logger
	runs     *Repository
	profiles *profiles.Repository
	sync     *profilesync.Service
	planner  *planner.Service
	now      func() time.Time
}

func NewService(config Config, logger *slog.Logger, runRepository *Repository, profileRepository *profiles.Repository, syncService *profilesync.Service, plannerService *planner.Service) *Service {
	if logger == nil {
		logger = slog.Default()
	}
	return &Service{
		config:   config,
		logger:   logger,
		runs:     runRepository,
		profiles: profileRepository,
		sync:     syncService,
		planner:  plannerService,
		now:      time.Now,
	}
}

func (s *Service) Run(ctx context.Context) {
	if s == nil || !s.config.Enabled {
		s.logger.Info("daily scheduler disabled")
		<-ctx.Done()
		return
	}

	location, err := loadLocation(s.config.Location)
	if err != nil {
		s.logger.Error("daily scheduler location invalid", "location", s.config.Location, "error", err)
		<-ctx.Done()
		return
	}
	hour, minute, err := ParseTimeOfDay(s.config.TimeOfDay)
	if err != nil {
		s.logger.Error("daily scheduler time invalid", "time", s.config.TimeOfDay, "error", err)
		<-ctx.Done()
		return
	}

	s.logger.Info("daily scheduler enabled", "time", s.config.TimeOfDay, "location", location.String(), "run_on_start", s.config.RunOnStart)
	if s.config.RunOnStart {
		s.runOnceWithTimeout(ctx)
	}

	for {
		now := s.now().In(location)
		wait := NextRun(now, hour, minute).Sub(now)
		if wait < 0 {
			wait = 0
		}
		timer := time.NewTimer(wait)
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
			s.runOnceWithTimeout(ctx)
		}
	}
}

func (s *Service) runOnceWithTimeout(ctx context.Context) {
	runCtx, cancel := context.WithTimeout(ctx, 30*time.Minute)
	defer cancel()
	if err := s.RunOnce(runCtx); err != nil {
		s.logger.Error("daily scheduler run failed", "error", err)
	}
}

func (s *Service) RunOnce(ctx context.Context) error {
	if s == nil || s.profiles == nil || s.sync == nil || s.planner == nil {
		return fmt.Errorf("daily scheduler dependencies are not configured")
	}

	runID, err := s.runs.StartRun(ctx, "daily_profile_sync_and_plan")
	if err != nil {
		s.logger.Error("failed to start daily scheduler run log", "error", err)
	}
	summary := RunSummary{}
	defer func() {
		if finishErr := s.runs.FinishRun(context.WithoutCancel(ctx), runID, summary); finishErr != nil {
			s.logger.Error("failed to finish daily scheduler run log", "error", finishErr, "runID", runID)
		}
	}()

	connectedProfiles, err := s.profiles.ListConnectedProfiles(ctx)
	if err != nil {
		summary.Error = err.Error()
		return err
	}
	summary.ProfilesSeen = len(connectedProfiles)

	userIDs := map[string]struct{}{}
	for _, profile := range connectedProfiles {
		userIDs[profile.UserID] = struct{}{}
		if err := s.syncProfile(ctx, profile); err != nil {
			summary.Failures++
			s.logger.Error("daily profile sync failed", "userID", profile.UserID, "platform", profile.Platform, "handle", profile.Handle, "error", err)
			continue
		}
		summary.ProfilesSynced++
		s.logger.Info("daily profile sync complete", "userID", profile.UserID, "platform", profile.Platform, "handle", profile.Handle)
	}

	users := make([]string, 0, len(userIDs))
	for userID := range userIDs {
		users = append(users, userID)
	}
	sort.Strings(users)
	for _, userID := range users {
		if _, err := s.planner.Today(ctx, userID); err != nil {
			summary.Failures++
			s.logger.Error("daily study plan precompute failed", "userID", userID, "error", err)
			continue
		}
		s.logger.Info("daily study plan precomputed", "userID", userID)
	}

	return nil
}

func (s *Service) syncProfile(ctx context.Context, profile profiles.ConnectedProfile) error {
	syncCtx, cancel := context.WithTimeout(ctx, 3*time.Minute)
	defer cancel()

	switch strings.ToLower(profile.Platform) {
	case "leetcode":
		_, err := s.sync.SyncLeetCodeProfile(syncCtx, profile.UserID)
		return err
	case "codeforces":
		_, err := s.sync.SyncCodeforcesProfile(syncCtx, profile.UserID)
		return err
	case "codechef":
		_, err := s.sync.SyncCodeChefProfile(syncCtx, profile.UserID)
		return err
	default:
		return fmt.Errorf("unsupported platform %q", profile.Platform)
	}
}

func ParseTimeOfDay(value string) (int, int, error) {
	parsed, err := time.Parse("15:04", strings.TrimSpace(value))
	if err != nil {
		return 0, 0, fmt.Errorf("parse HH:MM time: %w", err)
	}
	return parsed.Hour(), parsed.Minute(), nil
}

func NextRun(now time.Time, hour int, minute int) time.Time {
	next := time.Date(now.Year(), now.Month(), now.Day(), hour, minute, 0, 0, now.Location())
	if !next.After(now) {
		next = next.AddDate(0, 0, 1)
	}
	return next
}

func loadLocation(value string) (*time.Location, error) {
	if strings.TrimSpace(value) == "" {
		return time.Local, nil
	}
	return time.LoadLocation(value)
}
