"use client";

import Link from "next/link";
import { useRouter, useSearchParams } from "next/navigation";
import type { FormEvent, ReactNode } from "react";
import { useCallback, useEffect, useState } from "react";
import { KineticLoader } from "@/components/kinetic-loader";
import {
  ArrowRight,
  BookOpenCheck,
  Brain,
  CheckCircle2,
  Clock3,
  CreditCard,
  ExternalLink,
  Plus,
  RefreshCw,
  Settings2,
  Trash2,
  X,
} from "lucide-react";

import {
  nextSections,
  platformColors,
  platformLabels,
  platformSecondaryColors,
} from "@/features/dashboard/constants";
import { useDashboardData } from "@/features/dashboard/use-dashboard-data";
import { FlexCardOverlay } from "@/features/flex-card/flex-card";
import { apiGet } from "@/lib/api";
import { difficultyBackgroundColor, difficultyColor } from "@/lib/difficulty";
import type {
  ActivityPoint,
  ConnectedProfile,
  DashboardResponse,
  FlexCard,
  FlexCardResponse,
  Platform,
  PlatformSolved,
  ProfileAnalysisResponse,
  RatingPoint,
  StudyPlanItem,
  TopicRadarPoint,
} from "@/types/api";

const ratingPlatforms = ["leetcode", "codeforces", "codechef"] satisfies Platform[];
const profilePlatforms = ["codeforces", "leetcode", "codechef"] satisfies Platform[];

type DashboardCoachSignal = {
  label: string;
  tone: string;
  value: string;
};

type DashboardCoachInsight = DashboardResponse["coachInsight"] & {
  signals: DashboardCoachSignal[];
  sourceLabel: string;
};

export function DashboardView() {
  const router = useRouter();
  const searchParams = useSearchParams();
  const [settingsOpen, setSettingsOpen] = useState(false);
  const [profilePlatform, setProfilePlatform] = useState<Platform>("leetcode");
  const [profileHandle, setProfileHandle] = useState("");
  const [onboardingHandles, setOnboardingHandles] = useState<Record<Platform, string>>({
    codeforces: "",
    leetcode: "",
    codechef: "",
  });
  const [ratingPlatform, setRatingPlatform] = useState<Platform>("leetcode");
  const [flexCard, setFlexCard] = useState<FlexCard | null>(null);
  const [flexCardOpen, setFlexCardOpen] = useState(false);
  const [flexCardLoading, setFlexCardLoading] = useState(false);
  const [flexCardError, setFlexCardError] = useState<string | null>(null);
  const {
    analysis,
    dashboard,
    enhancementLoading,
    featuredQuestion,
    loading,
    profiles,
    removeProfile,
    saveProfile,
    saveProfiles,
    setSyncMessage,
    submittingProfile,
    syncAllProfiles,
    syncingProfile,
    syncMessage,
  } = useDashboardData();

  const selectedRatingHistory =
    dashboard.ratingHistoryByPlatform[ratingPlatform] ?? [];
  const openFlexFromRoute = searchParams.get("flex") === "card";
  const coachInsight = buildDashboardCoachInsight(dashboard, analysis);

  useEffect(() => {
    if (selectedRatingHistory.length > 0) {
      return;
    }

    const firstPlatformWithRating = ratingPlatforms.find(
      (option) => (dashboard.ratingHistoryByPlatform[option] ?? []).length > 0,
    );
    if (firstPlatformWithRating && firstPlatformWithRating !== ratingPlatform) {
      setRatingPlatform(firstPlatformWithRating);
    }
  }, [dashboard.ratingHistoryByPlatform, ratingPlatform, selectedRatingHistory.length]);

  useEffect(() => {
    if (searchParams.get("settings") !== "profiles") {
      return;
    }

    const firstProfile = profiles[0];
    if (firstProfile) {
      setProfilePlatform(firstProfile.platform);
      setProfileHandle(firstProfile.handle);
    }
    setSettingsOpen(true);
  }, [profiles, searchParams]);

  const openFlexCard = useCallback(async () => {
    setFlexCardOpen(true);
    setFlexCardLoading(true);
    setFlexCardError(null);

    try {
      const response = await apiGet<FlexCardResponse>("/flex-card");
      setFlexCard(response.card);
    } catch (err) {
      const message = err instanceof Error ? err.message : "Failed to generate flex card";
      setFlexCardError(message);
    } finally {
      setFlexCardLoading(false);
    }
  }, []);

  useEffect(() => {
    if (loading || profiles.length === 0 || !openFlexFromRoute || flexCardOpen || flexCardLoading) {
      return;
    }

    void openFlexCard();
  }, [
    flexCardLoading,
    flexCardOpen,
    loading,
    openFlexCard,
    openFlexFromRoute,
    profiles.length,
  ]);

  function selectProfilePlatform(nextPlatform: Platform) {
    const existingProfile = profiles.find((profile) => profile.platform === nextPlatform);
    setProfilePlatform(nextPlatform);
    setProfileHandle(existingProfile?.handle ?? "");
    setSyncMessage(null);
  }

  async function handleSaveProfile(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const saved = await saveProfile(profilePlatform, profileHandle);
    if (saved) {
      const existingProfile = profiles.find((profile) => profile.platform === profilePlatform);
      setProfileHandle(existingProfile?.handle ?? profileHandle.trim());
    }
  }

  async function handleOnboardingSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    await saveProfiles(onboardingHandles);
  }

  function closeProfileSettings() {
    setSettingsOpen(false);
    if (searchParams.get("settings") === "profiles") {
      router.replace("/dashboard", { scroll: false });
    }
  }

  function closeFlexCard() {
    setFlexCardOpen(false);
    if (openFlexFromRoute) {
      router.replace("/dashboard", { scroll: false });
    }
  }

  if (loading) {
    return <KineticLoader />;
  }

  if (profiles.length === 0) {
    return (
      <OnboardingProfiles
        handles={onboardingHandles}
        onChange={setOnboardingHandles}
        onSubmit={handleOnboardingSubmit}
        submitting={submittingProfile}
        syncMessage={syncMessage}
      />
    );
  }

  return (
  <div className="space-y-6">
    <section className="grid gap-6 xl:grid-cols-[minmax(0,1fr)_380px]">
      <div className="glass-panel overflow-hidden rounded-xl shadow-glow">
        <div className="space-y-7 p-6 lg:p-8">
          <div className="grid gap-5 lg:grid-cols-[minmax(0,0.95fr)_minmax(320px,0.78fr)] lg:items-stretch">
            <div className="flex min-h-[260px] flex-col justify-between rounded-xl border border-white/10 bg-[linear-gradient(135deg,rgba(47,217,244,0.10),rgba(5,5,5,0.18)_45%,rgba(221,183,255,0.08))] p-5">
              <div>
                <p className="font-mono text-[11px] uppercase tracking-[0.22em] text-tertiary">
                  your cp snapshot
                </p>
                <h1 className="mt-4 max-w-2xl text-4xl font-bold leading-[1.05] sm:text-5xl break-words whitespace-normal">
                  {coachInsight.greeting}
                </h1>
                <p className="mt-5 max-w-2xl text-base leading-8 text-muted-foreground">
                  {coachInsight.summary}
                </p>
              </div>
              <div className="mt-6 flex flex-wrap gap-2">
                <Link
                  className="inline-flex h-10 items-center gap-2 rounded-md bg-primary px-4 text-sm font-bold text-primary-foreground shadow-glow transition hover:-translate-y-0.5"
                  href="/analysis"
                >
                  Open analysis
                  <ArrowRight className="h-4 w-4" aria-hidden="true" />
                </Link>
                <button
                  className="inline-flex h-10 items-center gap-2 rounded-md border border-white/10 bg-white/[0.04] px-4 text-sm font-semibold text-primary transition hover:border-primary/40 hover:bg-primary/10"
                  onClick={() => {
                    void openFlexCard();
                  }}
                  type="button"
                >
                  <CreditCard className="h-4 w-4" aria-hidden="true" />
                  Flex card
                </button>
              </div>
            </div>

            <div className="grid gap-4">
              <AnalysisCoachCard
                insight={coachInsight}
                loading={enhancementLoading && !analysis}
              />
            </div>
          </div>

          <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-4">
            {dashboard.metrics.map((metric) => (
              <MetricTile
                key={metric.label}
                label={metric.label}
                value={metric.value}
                detail={metric.detail}
              />
            ))}
          </div>

          <div className="grid gap-4 rounded-xl border border-white/10 bg-black/20 p-4 md:grid-cols-3">
            {[...dashboard.weakTopics, ...dashboard.strongTopics.slice(0, 1)].length ? (
              <>
                {dashboard.weakTopics.map((topic) => (
                  <TopicBar
                    key={topic.topic}
                    label={topic.topic}
                    score={topic.score}
                    tone="weak"
                  />
                ))}
                {dashboard.strongTopics.slice(0, 1).map((topic) => (
                  <TopicBar
                    key={topic.topic}
                    label={topic.topic}
                    score={topic.score}
                    tone="strong"
                  />
                ))}
              </>
            ) : (
              <div className="md:col-span-3">
                <EmptyChart
                  label="No topic data yet"
                  detail="Run profile sync to show topic counts from your public profile."
                />
              </div>
            )}
          </div>
        </div>
      </div>

      <aside className="glass-panel rounded-xl p-4">
        <CurrentRatingsPanel
          dashboard={dashboard}
          profiles={profiles}
          onOpenSettings={() => {
            const firstProfile = profiles[0];
            if (firstProfile) {
              setProfilePlatform(firstProfile.platform);
              setProfileHandle(firstProfile.handle);
            }
            setSettingsOpen(true);
          }}
          onSyncAll={() => {
            void syncAllProfiles();
          }}
          syncingProfile={syncingProfile}
          syncMessage={syncMessage}
        />
      </aside>
    </section>

    <MeaningfulStreakSection
      activeDays30={analysis?.consistency.activeDays30 ?? 0}
      currentStreakDays={analysis?.consistency.currentStreakDays ?? 0}
      loading={enhancementLoading && !featuredQuestion}
      question={featuredQuestion}
    />

    <section className="grid gap-6 xl:grid-cols-[1.2fr_0.8fr]">
      <ChartPanel
        title="Rating trajectory"
        eyebrow="contest performance"
        footer="Switches between backend rating histories for each platform."
      >
        <RatingSwitcher
          current={ratingPlatform}
          histories={dashboard.ratingHistoryByPlatform}
          onChange={setRatingPlatform}
        />
        <RatingChart
          color={platformColors[ratingPlatform]}
          data={selectedRatingHistory}
          platform={ratingPlatform}
        />
        <RecentSubmissionList activities={dashboard.recentActivity} />
      </ChartPanel>

      <div className="space-y-6">
        <ChartPanel
          title="Practice rhythm"
          eyebrow="cumulative weekly activity"
          footer="Accepted vs submitted across all active profiles."
        >
          <ActivityBars data={dashboard.activityTrend} />
        </ChartPanel>

        <div className="glass-panel rounded-xl p-4">
          <p className="font-mono text-[11px] uppercase text-tertiary">
            platform breakdown
          </p>
          <div className="mt-4 space-y-4">
            {dashboard.platformSolved.length ? (
              dashboard.platformSolved.map((entry) => (
                <PlatformProgress
                  entry={entry}
                  key={entry.platform}
                />
              ))
            ) : (
              <p className="text-sm leading-6 text-muted-foreground">
                Sync a profile to load solved counts.
              </p>
            )}
          </div>
        </div>

        <div className="glass-panel rounded-xl p-4">
          <p className="font-mono text-[11px] uppercase text-tertiary">
            topic coverage
          </p>
          <div className="mt-4">
            <TopicCoveragePie data={dashboard.topicRadar} />
          </div>
        </div>
      </div>
    </section>

    <section>
      <div className="mb-3 flex items-end justify-between gap-3">
        <div>
          <p className="font-mono text-[11px] uppercase text-tertiary">
            next up
          </p>
          <h2 className="mt-1 text-xl font-semibold">Keep moving</h2>
        </div>
      </div>
      <div className="grid gap-4 md:grid-cols-2 xl:grid-cols-4">
        {nextSections.map((section) => {
          const Icon = section.icon;

          return (
            <Link
              className="glass-panel group rounded-xl p-4 transition hover:border-primary/30 hover:shadow-glow-cyan"
              href={section.href}
              key={section.title}
            >
              <div className="flex items-start justify-between gap-4">
                <div className="flex h-10 w-10 items-center justify-center rounded-md border border-white/10 bg-white/[0.03] text-primary">
                  <Icon className="h-5 w-5" aria-hidden="true" />
                </div>
                <span className="rounded-full border border-white/10 px-2 py-1 font-mono text-[10px] uppercase text-muted-foreground">
                  {section.status}
                </span>
              </div>
              <h3 className="mt-4 text-lg font-semibold">{section.title}</h3>
              <p className="mt-2 text-sm leading-6 text-muted-foreground">
                {section.body}
              </p>
              <span className="mt-4 inline-flex items-center gap-2 text-sm font-semibold text-primary">
                Open
                <ArrowRight
                  className="h-4 w-4 transition group-hover:translate-x-1"
                  aria-hidden="true"
                />
              </span>
            </Link>
          );
        })}
      </div>
    </section>

    <ProfileSettingsSidebar
      currentHandle={profileHandle}
      currentPlatform={profilePlatform}
      onClose={closeProfileSettings}
      onHandleChange={setProfileHandle}
      onOpenFlexCard={() => {
        setSettingsOpen(false);
        void openFlexCard();
      }}
      onPlatformChange={selectProfilePlatform}
      onRemove={removeProfile}
      onSubmit={handleSaveProfile}
      open={settingsOpen}
      profiles={profiles}
      submitting={submittingProfile}
      syncMessage={syncMessage}
    />
    {flexCardOpen ? (
      <FlexCardOverlay
        card={flexCard}
        error={flexCardError}
        loading={flexCardLoading}
        onClose={closeFlexCard}
      />
    ) : null}
  </div>
);
}

function OnboardingProfiles({
  handles,
  onChange,
  onSubmit,
  submitting,
  syncMessage,
}: {
  handles: Record<Platform, string>;
  onChange: (handles: Record<Platform, string>) => void;
  onSubmit: (event: FormEvent<HTMLFormElement>) => void;
  submitting: boolean;
  syncMessage: string | null;
}) {
  const hasAnyHandle = profilePlatforms.some((platform) => handles[platform].trim().length > 0);

  return (
    <section className="mx-auto max-w-3xl">
      <div className="glass-panel rounded-xl p-6 shadow-glow lg:p-8">
        <p className="font-mono text-[11px] uppercase text-tertiary">
          profile setup
        </p>
        <h1 className="mt-4 text-3xl font-bold leading-tight sm:text-4xl">
          Connect your coding handles before opening the dashboard.
        </h1>
        <p className="mt-4 max-w-2xl text-sm leading-7 text-muted-foreground">
          Add the handles you want to track. The dashboard will unlock after at least one platform is connected, and initial sync will be queued automatically.
        </p>

        <form className="mt-6 space-y-4" onSubmit={onSubmit}>
          {profilePlatforms.map((platform) => (
            <label
              className="block rounded-lg border border-white/10 bg-black/30 p-4"
              key={platform}
            >
              <span className="flex items-center justify-between gap-3">
                <span>
                  <span className="block text-sm font-semibold">
                    {platformLabels[platform]}
                  </span>
                  <span className="mt-1 block font-mono text-[10px] uppercase text-muted-foreground">
                    optional handle
                  </span>
                </span>
                <span
                  className="h-2 w-16 rounded-full"
                  style={{ backgroundColor: platformColors[platform] }}
                />
              </span>
              <input
                className="focus-ring mt-3 h-11 w-full rounded-md border border-white/10 bg-black px-3 font-mono text-sm"
                value={handles[platform]}
                onChange={(event) =>
                  onChange({ ...handles, [platform]: event.target.value })
                }
                placeholder={`${platform}_handle`}
              />
            </label>
          ))}

          {syncMessage ? (
            <p
              className="rounded-md border border-primary/20 bg-primary/10 px-3 py-2 text-xs text-muted-foreground"
              role="status"
            >
              {syncMessage}
            </p>
          ) : null}

          <button
            className="flex h-11 w-full items-center justify-center gap-2 rounded-md bg-primary px-4 text-sm font-bold text-primary-foreground shadow-glow disabled:opacity-60"
            disabled={submitting || !hasAnyHandle}
            type="submit"
          >
            <Plus className="h-4 w-4" aria-hidden="true" />
            {submitting ? "Connecting..." : "Connect profiles"}
          </button>
        </form>
      </div>
    </section>
  );
}

function AnalysisCoachCard({
  insight,
  loading,
}: {
  insight: DashboardCoachInsight;
  loading: boolean;
}) {
  return (
    <div className="relative min-h-[124px] overflow-hidden rounded-xl border border-tertiary/20 bg-[linear-gradient(135deg,rgba(47,217,244,0.11),rgba(5,5,5,0.34))] p-5">
      <div className="absolute right-4 top-4 text-tertiary/20">
        <Brain className="h-16 w-16" aria-hidden="true" />
      </div>
      <div className="relative">
        <div className="flex items-center justify-between gap-3">
          <p className="font-mono text-[11px] uppercase tracking-[0.18em] text-tertiary">
            coach insight
          </p>
          <span className="rounded-full border border-white/10 bg-white/[0.04] px-2 py-1 font-mono text-[9px] uppercase text-muted-foreground">
            {loading ? "loading" : insight.sourceLabel}
          </span>
        </div>
        <h2 className="mt-3 text-2xl font-semibold leading-tight">
          {insight.focusTopic}
        </h2>
        <p className="mt-3 line-clamp-3 text-sm leading-6 text-muted-foreground">
          {insight.action}
        </p>
        {insight.signals.length ? (
          <div className="mt-4 grid grid-cols-2 gap-2">
            {insight.signals.map((signal) => (
              <div
                className="rounded-lg border border-white/10 bg-black/24 px-3 py-2"
                key={signal.label}
              >
                <p className="font-mono text-[9px] uppercase tracking-[0.16em] text-muted-foreground">
                  {signal.label}
                </p>
                <p
                  className="mt-1 truncate text-sm font-bold"
                  style={{ color: signal.tone }}
                >
                  {signal.value}
                </p>
              </div>
            ))}
          </div>
        ) : null}
      </div>
    </div>
  );
}

function MeaningfulStreakSection({
  activeDays30,
  currentStreakDays,
  loading,
  question,
}: {
  activeDays30: number;
  currentStreakDays: number;
  loading: boolean;
  question: StudyPlanItem | null;
}) {
  const streakTarget = 7;
  const streakProgress = Math.min(100, Math.round((currentStreakDays / streakTarget) * 100));
  const activeProgress = Math.min(100, Math.round((activeDays30 / 30) * 100));
  const platformColor = question ? platformColors[question.platform] ?? "#c8d3ff" : "#adc6ff";

  return (
    <section className="glass-panel overflow-hidden rounded-xl border border-primary/15 shadow-glow">
      <div className="grid gap-5 p-5 lg:grid-cols-[minmax(280px,0.8fr)_minmax(0,1.2fr)] lg:p-6">
        <div className="rounded-xl border border-white/10 bg-[linear-gradient(135deg,rgba(255,207,90,0.12),rgba(47,217,244,0.08),rgba(5,5,5,0.18))] p-5">
          <div className="flex items-center gap-2">
            <Clock3 className="h-4 w-4 text-primary" aria-hidden="true" />
            <p className="font-mono text-[11px] uppercase tracking-[0.2em] text-primary">
              build a meaningful streak
            </p>
          </div>
          <div className="mt-5 flex items-end justify-between gap-4">
            <div>
              <p className="text-5xl font-black leading-none text-foreground">
                {currentStreakDays}
              </p>
              <p className="mt-2 text-sm font-semibold text-muted-foreground">
                day current streak
              </p>
            </div>
            <div className="text-right">
              <p className="text-2xl font-bold text-primary">{activeDays30}/30</p>
              <p className="mt-1 font-mono text-[10px] uppercase tracking-[0.14em] text-muted-foreground">
                active days
              </p>
            </div>
          </div>
          <div className="mt-5">
            <div className="flex items-center justify-between font-mono text-[10px] uppercase tracking-[0.14em] text-muted-foreground">
              <span>7 day streak</span>
              <span>{streakProgress}%</span>
            </div>
            <div className="mt-2 h-2 overflow-hidden rounded-full bg-white/10">
              <div
                className="h-full rounded-full bg-primary"
                style={{ width: `${Math.max(6, streakProgress)}%` }}
              />
            </div>
            <div className="mt-3 h-1 overflow-hidden rounded-full bg-white/10">
              <div
                className="h-full rounded-full bg-tertiary"
                style={{ width: `${Math.max(6, activeProgress)}%` }}
              />
            </div>
          </div>
        </div>

        <FeaturedQuestionCard
          loading={loading}
          platformColor={platformColor}
          question={question}
        />
      </div>
    </section>
  );
}

function FeaturedQuestionCard({
  loading,
  platformColor,
  question,
}: {
  loading: boolean;
  platformColor: string;
  question: StudyPlanItem | null;
}) {
  if (!question) {
    return (
      <div className="min-h-[190px] rounded-xl border border-white/10 bg-black/25 p-5">
        <div className="flex items-center justify-between gap-3">
          <div className="flex items-center gap-2">
            <BookOpenCheck className="h-4 w-4 text-primary" aria-hidden="true" />
            <p className="font-mono text-[11px] uppercase tracking-[0.18em] text-primary">
              today&apos;s streak question
            </p>
          </div>
          {loading ? (
            <span className="rounded-full border border-white/10 bg-white/[0.04] px-2 py-1 font-mono text-[9px] uppercase text-muted-foreground">
              loading
            </span>
          ) : null}
        </div>
        <h3 className="mt-3 text-xl font-semibold">Generate today&apos;s plan</h3>
        <p className="mt-2 text-sm leading-6 text-muted-foreground">
          Your core medium problem will appear here after study-plan data is available.
        </p>
      </div>
    );
  }

  return (
    <a
      className="group grid min-h-[190px] rounded-xl border border-primary/20 bg-[linear-gradient(135deg,rgba(173,198,255,0.12),rgba(255,207,90,0.08),rgba(5,5,5,0.32))] p-5 transition hover:-translate-y-0.5 hover:border-primary/45 hover:shadow-glow"
      href={question.url}
      rel="noreferrer"
      target="_blank"
    >
      <div className="flex items-start justify-between gap-3">
        <div>
          <p className="font-mono text-[11px] uppercase tracking-[0.18em]" style={{ color: platformColor }}>
            today&apos;s streak question
          </p>
          <p className="mt-3 text-sm font-black uppercase tracking-[0.14em] text-white">
            Today&apos;s question
          </p>
          <h3 className="mt-3 line-clamp-2 text-2xl font-semibold transition group-hover:text-primary">
            {question.title}
          </h3>
        </div>
        <ExternalLink className="h-4 w-4 shrink-0 text-primary" aria-hidden="true" />
      </div>
      <p className="mt-3 line-clamp-2 text-sm leading-6 text-muted-foreground">
        Keep the streak meaningful with one focused medium problem from your current plan.
      </p>
      <div className="mt-4 flex flex-wrap gap-2">
        <span
          className="rounded-full px-2 py-1 font-mono text-[10px] uppercase"
          style={{ backgroundColor: `${platformColor}1f`, color: platformColor }}
        >
          {platformLabels[question.platform] ?? question.platform}
        </span>
        <span className="rounded-full border border-white/10 bg-white/[0.04] px-2 py-1 font-mono text-[10px] uppercase text-muted-foreground">
          {question.topic}
        </span>
        <span
          className="rounded-full border border-white/10 px-2 py-1 font-mono text-[10px] uppercase"
          style={{
            backgroundColor: difficultyBackgroundColor(questionDifficultyLabel(question)),
            borderColor: `${difficultyColor(questionDifficultyLabel(question), "#ffffff")}22`,
            color: difficultyColor(questionDifficultyLabel(question), "rgb(156 163 175)"),
          }}
        >
          {questionDifficultyLabel(question)}
        </span>
      </div>
    </a>
  );
}

function CurrentRatingsPanel({
  dashboard,
  profiles,
  onOpenSettings,
  onSyncAll,
  syncingProfile,
  syncMessage,
}: {
  dashboard: DashboardResponse;
  profiles: ConnectedProfile[];
  onOpenSettings: () => void;
  onSyncAll: () => void;
  syncingProfile: Platform | "all" | null;
  syncMessage: string | null;
}) {
  return (
    <div>
      <div className="flex items-start justify-between gap-3">
        <div>
          <p className="font-mono text-[11px] uppercase text-tertiary">
            profile ratings
          </p>
          <p className="mt-1 text-sm text-muted-foreground">
            Current rating from latest synced contests
          </p>
        </div>
        <button
          className="flex h-9 w-9 shrink-0 items-center justify-center rounded-md border border-white/10 bg-white/[0.03] text-primary"
          type="button"
          onClick={onOpenSettings}
          aria-label="Open profile settings"
        >
          <Settings2 className="h-4 w-4" aria-hidden="true" />
        </button>
      </div>

      <div className="mt-4 grid gap-2 sm:grid-cols-2 xl:grid-cols-1">
        {profiles.map((profile) => (
          <CurrentRatingCard
            dashboard={dashboard}
            key={profile.id}
            profile={profile}
          />
        ))}
      </div>

      <div className="mt-4 flex gap-2">
        <button
          className={`flex h-10 flex-1 items-center justify-center gap-2 rounded-md bg-primary px-3 text-xs font-bold text-primary-foreground shadow-glow disabled:opacity-60 transition-all duration-300 ${syncingProfile === "all" ? "animate-pulse" : ""}`}
          type="button"
          onClick={onSyncAll}
          disabled={syncingProfile !== null || profiles.length === 0}
        >
          <RefreshCw
            className={`h-3.5 w-3.5 transition-transform ${syncingProfile === "all" ? "animate-spin" : ""}`}
            aria-hidden="true"
          />
          {syncingProfile === "all" ? "Queueing..." : "Queue sync"}
        </button>
        <button
          className="flex h-10 flex-1 items-center justify-center gap-2 rounded-md border border-white/10 bg-white/[0.03] px-3 text-xs font-semibold text-primary"
          type="button"
          onClick={onOpenSettings}
        >
          <Settings2 className="h-3.5 w-3.5" aria-hidden="true" />
          Settings
        </button>
      </div>

      {syncMessage ? (
        <p
          className="mt-3 rounded-md border border-primary/20 bg-primary/10 px-3 py-2 text-xs text-muted-foreground"
          role="status"
        >
          {syncMessage}
        </p>
      ) : null}
    </div>
  );
}

function CurrentRatingCard({
  dashboard,
  profile,
}: {
  dashboard: DashboardResponse;
  profile: ConnectedProfile;
}) {
  const color = platformColors[profile.platform];
  const solvedEntry = dashboard.platformSolved.find((entry) => entry.platform === profile.platform);
  const currentRating = currentRatingForPlatform(profile.platform, dashboard);
  const maxRating = solvedEntry?.maxRating ?? maxRatingForPlatform(profile.platform, dashboard);
  const title = ratingTitleForPlatform(profile.platform, currentRating);

  return (
    <div
      className="rounded-lg border bg-black/30 p-4"
      style={{
        borderColor: `${color}35`,
        boxShadow: `inset 3px 0 0 ${color}`,
      }}
    >
      <div className="flex items-start justify-between gap-3">
        <div className="min-w-0">
          <p className="truncate font-semibold">{profile.handle}</p>
          <p className="mt-1 font-mono text-[10px] uppercase text-muted-foreground">
            {platformLabels[profile.platform]}
          </p>
        </div>
        <p className="text-2xl font-bold leading-none" style={{ color }}>
          {currentRating ?? "Unrated"}
        </p>
      </div>
      <div className="mt-4 grid grid-cols-2 gap-2 text-xs">
        <div className="rounded-md bg-white/[0.03] p-2">
          <p className="font-mono uppercase text-muted-foreground">peak</p>
          <p className="mt-1 font-semibold" style={{ color }}>
            {maxRating ?? "NA"}
          </p>
        </div>
        <div className="rounded-md bg-white/[0.03] p-2">
          <p className="font-mono uppercase text-muted-foreground">title</p>
          <p className="mt-1 font-semibold" style={{ color }}>
            {title}
          </p>
        </div>
      </div>
      <p className="mt-3 text-xs text-muted-foreground">
        {formatLastSync(profile.lastSyncedAt)}
      </p>
    </div>
  );
}

function RecentSubmissionList({ activities }: { activities: DashboardResponse["recentActivity"] }) {
  return (
    <div className="mt-3 border-t border-white/10 pt-3">
      <div className="mb-3 flex items-end justify-between gap-3">
        <div>
          <p className="font-mono text-[11px] uppercase text-tertiary">
            recent submissions
          </p>
          <h3 className="mt-1 text-sm font-semibold">Latest synced activity</h3>
        </div>
      </div>
      {activities.length ? (
        <div className="grid gap-2 md:grid-cols-2">
          {activities.slice(0, 6).map((activity) => (
            <a
              className="group rounded-lg border border-white/10 bg-black/30 p-3 transition hover:border-primary/30 hover:bg-white/[0.04]"
              href={activity.url || "#"}
              key={activity.id}
              rel="noreferrer"
              target="_blank"
            >
              <div className="flex items-center justify-between gap-3">
                <span
                  className="rounded-full border border-white/10 px-2 py-1 font-mono text-[10px] uppercase"
                  style={{
                    backgroundColor: difficultyBackgroundColor(activity.difficulty),
                    borderColor: `${difficultyColor(activity.difficulty, "#ffffff")}22`,
                    color: difficultyColor(activity.difficulty, "rgb(156 163 175)"),
                  }}
                >
                  {platformLabels[activity.platform]} · {activity.difficulty}
                </span>
                <span className={`font-mono text-[10px] uppercase ${verdictTone(activity.verdict)}`}>
                  {activity.verdict.replaceAll("_", " ")}
                </span>
              </div>
              <h4 className="mt-2 line-clamp-1 text-sm font-semibold transition group-hover:text-primary">
                {activity.title}
              </h4>
              <p className="mt-1 text-xs text-muted-foreground">
                {formatDateTime(activity.submittedAt)}
              </p>
            </a>
          ))}
        </div>
      ) : (
        <div className="rounded-lg border border-dashed border-white/15 bg-white/[0.02] p-4 text-sm text-muted-foreground">
          Recent submissions will appear here after sync.
        </div>
      )}
    </div>
  );
}

function ProfileSettingsSidebar({
  currentHandle,
  currentPlatform,
  onClose,
  onHandleChange,
  onOpenFlexCard,
  onPlatformChange,
  onRemove,
  onSubmit,
  open,
  profiles,
  submitting,
  syncMessage,
}: {
  currentHandle: string;
  currentPlatform: Platform;
  onClose: () => void;
  onHandleChange: (handle: string) => void;
  onOpenFlexCard: () => void;
  onPlatformChange: (platform: Platform) => void;
  onRemove: (profile: ConnectedProfile) => void;
  onSubmit: (event: FormEvent<HTMLFormElement>) => void;
  open: boolean;
  profiles: ConnectedProfile[];
  submitting: boolean;
  syncMessage: string | null;
}) {
  return (
    <div
      className={`fixed inset-0 z-50 transition ${
        open ? "pointer-events-auto" : "pointer-events-none"
      }`}
      aria-hidden={!open}
    >
      <button
        className={`absolute inset-0 bg-black/60 transition-opacity ${
          open ? "opacity-100" : "opacity-0"
        }`}
        type="button"
        onClick={onClose}
        aria-label="Close profile settings"
      />
      <aside
        className={`absolute right-0 top-0 h-full w-full max-w-md overflow-y-auto border-l border-white/10 bg-background p-5 shadow-2xl transition-transform duration-200 ${
          open ? "translate-x-0" : "translate-x-full"
        }`}
      >
        <div className="flex items-start justify-between gap-3">
          <div>
            <p className="font-mono text-[11px] uppercase text-tertiary">
              profile settings
            </p>
            <h2 className="mt-2 text-2xl font-semibold">Connect or update handles</h2>
          </div>
          <button
            className="flex h-9 w-9 items-center justify-center rounded-md border border-white/10 bg-white/[0.03] text-primary"
            type="button"
            onClick={onClose}
            aria-label="Close settings"
          >
            <X className="h-4 w-4" aria-hidden="true" />
          </button>
        </div>

        <form
          className="mt-5 rounded-lg border border-white/10 bg-black/30 p-3"
          onSubmit={onSubmit}
        >
          <div className="grid grid-cols-3 gap-2">
            {profilePlatforms.map((option) => (
              <button
                className={`rounded-md border px-2 py-2 text-left transition ${
                  currentPlatform === option
                    ? "border-primary bg-primary/10 text-primary"
                    : "border-white/10 bg-white/[0.03] text-muted-foreground"
                }`}
                key={option}
                onClick={() => onPlatformChange(option)}
                type="button"
              >
                <span className="block font-mono text-[10px] uppercase">
                  {platformLabels[option]}
                </span>
                <span
                  className="mt-2 block h-1 rounded-full"
                  style={{ backgroundColor: platformColors[option] }}
                />
              </button>
            ))}
          </div>

          <label className="mt-3 block text-sm font-medium">
            {platformLabels[currentPlatform]} handle
            <input
              className="focus-ring mt-2 h-10 w-full rounded-md border border-white/10 bg-black px-3 font-mono text-sm"
              value={currentHandle}
              onChange={(event) => onHandleChange(event.target.value)}
              placeholder={`${currentPlatform}_handle`}
              required
            />
          </label>

          <button
            className="mt-3 flex h-10 w-full items-center justify-center gap-2 rounded-md bg-primary px-4 text-sm font-bold text-primary-foreground shadow-glow disabled:opacity-60"
            type="submit"
            disabled={submitting}
          >
            <Plus className="h-4 w-4" aria-hidden="true" />
            {submitting ? "Saving..." : `Save ${platformLabels[currentPlatform]}`}
          </button>
        </form>

        {syncMessage ? (
          <p
            className="mt-3 rounded-md border border-primary/20 bg-primary/10 px-3 py-2 text-xs text-muted-foreground"
            role="status"
          >
            {syncMessage}
          </p>
        ) : null}

        <button
          className="mt-4 flex w-full items-center justify-between gap-3 rounded-lg border border-primary/20 bg-primary/10 px-4 py-3 text-sm font-semibold text-primary transition hover:border-primary/40 hover:bg-primary/15"
          onClick={onOpenFlexCard}
          type="button"
        >
          <span className="flex items-center gap-2">
            <CreditCard className="h-4 w-4" aria-hidden="true" />
            Generate flex card
          </span>
          <ArrowRight className="h-4 w-4" aria-hidden="true" />
        </button>

        <div className="mt-5 space-y-3">
          {profiles.map((profile) => (
            <ProfileCard
              key={profile.id}
              profile={profile}
              onRemove={onRemove}
            />
          ))}
        </div>
      </aside>
    </div>
  );
}

function RatingSwitcher({
  current,
  histories,
  onChange,
}: {
  current: Platform;
  histories: Partial<Record<Platform, RatingPoint[]>>;
  onChange: (platform: Platform) => void;
}) {
  return (
    <div className="mb-3 grid grid-cols-3 gap-2">
      {ratingPlatforms.map((option) => {
        const hasData = (histories[option] ?? []).length > 0;
        const selected = current === option;

        return (
          <button
            className={`rounded-md border px-3 py-2 text-left transition ${
              selected
                ? "border-primary bg-primary/10 text-primary"
                : "border-white/10 bg-white/[0.03] text-muted-foreground"
            } ${hasData ? "" : "opacity-60"}`}
            key={option}
            onClick={() => onChange(option)}
            type="button"
          >
            <span className="block font-mono text-[10px] uppercase">
              {platformLabels[option]}
            </span>
            <span className="mt-1 block text-xs">
              {hasData ? `${histories[option]?.length ?? 0} contests` : "No rating"}
            </span>
          </button>
        );
      })}
    </div>
  );
}

function RatingChart({
  color,
  data,
  platform,
}: {
  color: string;
  data: RatingPoint[];
  platform: Platform;
}) {
  if (data.length === 0) {
    return (
      <EmptyChart
        label="No rating history yet"
        detail={`Connect and sync a rated ${platformLabels[platform]} profile to populate this chart.`}
      />
    );
  }

  const width = 640;
  const height = 250;
  const padding = 32;
  const min = Math.min(...data.map((point) => point.rating)) - 80;
  const max = Math.max(...data.map((point) => point.rating)) + 80;
  const range = max - min || 1;
  const points = data.map((point, index) => {
    const x = padding + (index / Math.max(data.length - 1, 1)) * (width - padding * 2);
    const y = height - padding - ((point.rating - min) / range) * (height - padding * 2);
    return { ...point, displayLabel: formatRatingLabel(point), x, y };
  });
  const labelEvery = Math.max(1, Math.ceil(points.length / 6));
  const linePath = points
    .map((point, index) => `${index === 0 ? "M" : "L"} ${point.x} ${point.y}`)
    .join(" ");
  const areaPath = `${linePath} L ${points[points.length - 1].x} ${height - padding} L ${points[0].x} ${height - padding} Z`;

  return (
    <div className="h-[300px]">
      <svg className="h-full w-full" role="img" viewBox={`0 0 ${width} ${height}`}>
        <title>Rating trajectory chart</title>
        <defs>
          <linearGradient id="nativeRatingGradient" x1="0" x2="0" y1="0" y2="1">
            <stop offset="0%" stopColor={color} stopOpacity="0.38" />
            <stop offset="100%" stopColor={color} stopOpacity="0" />
          </linearGradient>
        </defs>
        <rect
          fill="rgba(255,255,255,0.025)"
          height={height - padding * 2}
          rx="8"
          width={width - padding * 2}
          x={padding}
          y={padding}
        />
        {[0, 1, 2, 3].map((row) => {
          const y = padding + row * ((height - padding * 2) / 3);
          const value = Math.round(max - row * (range / 3));
          return (
            <g key={row}>
              <line
                stroke="rgba(255,255,255,0.08)"
                x1={padding}
                x2={width - padding}
                y1={y}
                y2={y}
              />
              <text
                fill="#7b8195"
                fontSize="11"
                textAnchor="end"
                x={padding - 8}
                y={y + 4}
              >
                {value}
              </text>
            </g>
          );
        })}
        <path d={areaPath} fill="url(#nativeRatingGradient)" />
        <path d={linePath} fill="none" stroke={color} strokeWidth="3" />
        {points.map((point, index) => (
          <g key={`${point.ratedAt}-${point.contestName}-${index}`}>
            <title>
              {`${point.contestName || platformLabels[platform]} · ${point.displayLabel} · ${point.rating}`}
            </title>
            <circle cx={point.x} cy={point.y} fill="#050505" r="5" stroke="#2fd9f4" strokeWidth="2" />
            {index === points.length - 1 ? (
              <text
                fill="#eef2ff"
                fontSize="11"
                textAnchor="middle"
                x={point.x}
                y={point.y - 12}
              >
                {point.rating}
              </text>
            ) : null}
            {index % labelEvery === 0 || index === points.length - 1 ? (
              <text fill="#c2c6d6" fontSize="11" textAnchor="middle" x={point.x} y={height - 8}>
                {point.displayLabel}
              </text>
            ) : null}
          </g>
        ))}
        <text fill={color} fontSize="13" textAnchor="end" x={width - padding} y={points[points.length - 1].y - 14}>
          {points[points.length - 1].rating}
        </text>
      </svg>
    </div>
  );
}

function ActivityBars({ data }: { data: ActivityPoint[] }) {
  if (data.length === 0) {
    return (
      <EmptyChart
        label="No practice activity yet"
        detail="Synced submissions will appear here once the backend returns activity."
      />
    );
  }

  const maxAttempted = Math.max(...data.map((point) => point.attempted), 1);

  return (
    <div className="flex h-[220px] items-end gap-3 px-1 pt-4">
      {data.map((point) => {
        const attemptedHeight = `${Math.max((point.attempted / maxAttempted) * 100, 8)}%`;
        const solvedHeight = `${Math.max((point.solved / maxAttempted) * 100, 4)}%`;

        return (
          <div className="flex h-full min-w-0 flex-1 flex-col items-center justify-end gap-2" key={point.label}>
            <div className="relative flex h-full w-full max-w-12 items-end justify-center rounded-t-md bg-white/[0.04]">
              <span className="absolute -top-4 font-mono text-[10px] text-primary">
                {point.solved}/{point.attempted}
              </span>
              <div
                className="absolute bottom-0 w-full rounded-t-md bg-primary/20"
                style={{ height: attemptedHeight }}
              />
              <div
                className="absolute bottom-0 w-2/3 rounded-t-md bg-tertiary"
                style={{ height: solvedHeight }}
              />
            </div>
            <span className="font-mono text-[10px] text-muted-foreground">{point.label}</span>
          </div>
        );
      })}
    </div>
  );
}

function EmptyChart({ detail, label }: { detail: string; label: string }) {
  return (
    <div className="flex h-[260px] flex-col items-center justify-center rounded-lg border border-dashed border-white/15 bg-white/[0.02] px-6 text-center">
      <p className="font-mono text-[11px] uppercase text-primary">{label}</p>
      <p className="mt-3 max-w-sm text-sm leading-6 text-muted-foreground">
        {detail}
      </p>
    </div>
  );
}

function MetricTile({
  detail,
  label,
  value,
}: {
  detail: string;
  label: string;
  value: string;
}) {
  const valueSize = value.length > 5 ? "text-3xl" : "text-4xl";

  return (
    <div className="min-h-[132px] rounded-lg border border-white/10 bg-black/30 p-4">
      <p className="font-mono text-[10px] uppercase leading-5 text-muted-foreground">
        {label}
      </p>
      <p className={`mt-3 font-bold leading-none text-foreground ${valueSize}`}>
        {value}
      </p>
      <p className="mt-3 max-w-[11rem] text-sm leading-5 text-muted-foreground">
        {detail}
      </p>
    </div>
  );
}

function TopicBar({
  label,
  score,
  tone,
}: {
  label: string;
  score: number;
  tone: "strong" | "weak";
}) {
  const color = tone === "strong" ? "#2fd9f4" : "#ddb7ff";

  return (
    <div>
      <div className="flex items-center justify-between gap-3 text-sm">
        <span className="font-semibold capitalize">{label}</span>
        <span className="font-mono text-muted-foreground">{score}</span>
      </div>
      <div className="mt-3 h-2.5 overflow-hidden rounded-full bg-white/10">
        <div
          className="h-full rounded-full"
          style={{ backgroundColor: color, width: `${score}%` }}
        />
      </div>
    </div>
  );
}

const topicPieColors = [
  "#2fd9f4",
  "#ddb7ff",
  "#64f4ac",
  "#ffb454",
  "#ff6b6b",
  "#7aa2ff",
  "#f472b6",
  "#c8d3ff",
];

function TopicCoveragePie({ data }: { data: TopicRadarPoint[] }) {
  const topicSlices = buildTopicPieSlices(data);
  const [hovered, setHovered] = useState<string | null>(null);

  if (topicSlices.length === 0) {
    return (
      <EmptyChart
        label="No topic data yet"
        detail="Topic counts will appear after profile sync."
      />
    );
  }

  const total = topicSlices.reduce((sum, slice) => sum + slice.value, 0);
  const radius = 74;
  const circumference = 2 * Math.PI * radius;
  let offset = 0;

  const hoveredSlice = hovered ? topicSlices.find((s) => s.label === hovered) : null;

  return (
    <div className="grid gap-4 lg:grid-cols-[220px_1fr] lg:items-center">
      <div className="relative mx-auto h-[220px] w-[220px]">
        <svg
          className="h-full w-full -rotate-90"
          role="img"
          viewBox="0 0 220 220"
          aria-label="Topic coverage pie chart"
          style={{ overflow: "visible" }}
        >
          {/* Track ring */}
          <circle
            cx="110"
            cy="110"
            fill="none"
            r={radius}
            stroke="rgba(255,255,255,0.08)"
            strokeWidth="34"
          />
          {topicSlices.map((slice) => {
            const dashLength = (slice.value / total) * circumference;
            const dashOffset = offset;
            offset += dashLength;
            const isHovered = hovered === slice.label;

            return (
              <circle
                cx="110"
                cy="110"
                fill="none"
                key={slice.label}
                r={radius}
                stroke={slice.color}
                strokeDasharray={`${dashLength} ${Math.max(circumference - dashLength, 0)}`}
                strokeDashoffset={-dashOffset}
                strokeLinecap="butt"
                strokeWidth={isHovered ? 44 : hovered ? 28 : 34}
                style={{
                  transition: "stroke-width 0.2s ease, filter 0.2s ease, opacity 0.2s ease",
                  filter: isHovered
                    ? `drop-shadow(0 0 8px ${slice.color})`
                    : "none",
                  opacity: hovered && !isHovered ? 0.4 : 1,
                  cursor: "pointer",
                }}
                onMouseEnter={() => setHovered(slice.label)}
                onMouseLeave={() => setHovered(null)}
              >
                <title>
                  {`${slice.label}: ${slice.value} solved (${formatTopicShare(slice.value, total)})`}
                </title>
              </circle>
            );
          })}
        </svg>

        {/* Center label — swaps to hovered topic */}
        <div className="pointer-events-none absolute inset-0 flex flex-col items-center justify-center text-center">
          <span
            className="font-mono text-[10px] uppercase"
            style={{
              color: hoveredSlice ? hoveredSlice.color : "hsl(var(--muted-foreground))",
              transition: "color 0.2s ease",
            }}
          >
            {hoveredSlice ? hoveredSlice.label : "total"}
          </span>
          <span
            className="mt-1 text-3xl font-bold leading-none"
            style={{
              color: hoveredSlice ? hoveredSlice.color : "inherit",
              transition: "color 0.2s ease",
            }}
          >
            {hoveredSlice
              ? formatCompactNumber(hoveredSlice.value)
              : formatCompactNumber(total)}
          </span>
          <span className="mt-1 text-xs text-muted-foreground">
            {hoveredSlice
              ? formatTopicShare(hoveredSlice.value, total)
              : "tagged solves"}
          </span>
        </div>
      </div>

      {/* Legend */}
      <div className="grid gap-2 sm:grid-cols-2 lg:grid-cols-1">
        {topicSlices.map((slice) => {
          const isHovered = hovered === slice.label;
          return (
            <div
              className="flex items-center justify-between gap-3 rounded-md border px-3 py-2 cursor-pointer"
              key={slice.label}
              style={{
                borderColor: isHovered ? `${slice.color}60` : "rgba(255,255,255,0.1)",
                background: isHovered ? `${slice.color}12` : "rgba(255,255,255,0.03)",
                transition: "border-color 0.2s ease, background 0.2s ease",
              }}
              onMouseEnter={() => setHovered(slice.label)}
              onMouseLeave={() => setHovered(null)}
            >
              <span className="flex min-w-0 items-center gap-2">
                <span
                  className="shrink-0 rounded-full"
                  style={{
                    backgroundColor: slice.color,
                    width: isHovered ? 10 : 10,
                    height: isHovered ? 10 : 10,
                    boxShadow: isHovered ? `0 0 6px ${slice.color}` : "none",
                    transition: "box-shadow 0.2s ease",
                  }}
                />
                <span
                  className="truncate text-sm font-medium capitalize"
                  style={{
                    color: isHovered ? slice.color : "inherit",
                    transition: "color 0.2s ease",
                  }}
                >
                  {slice.label}
                </span>
              </span>
              <span
                className="shrink-0 font-mono text-[11px]"
                style={{
                  color: isHovered ? slice.color : "hsl(var(--muted-foreground))",
                  transition: "color 0.2s ease",
                }}
              >
                {slice.value} · {formatTopicShare(slice.value, total)}
              </span>
            </div>
          );
        })}
      </div>
    </div>
  );
}

function buildTopicPieSlices(data: TopicRadarPoint[]) {
  const sorted = data
    .filter((topic) => topic.score > 0)
    .sort((first, second) => second.score - first.score);
  const visible = sorted.slice(0, 7).map((topic, index) => ({
    label: topic.topic,
    value: topic.score,
    color: topicPieColors[index % topicPieColors.length],
  }));
  const otherTotal = sorted
    .slice(7)
    .reduce((sum, topic) => sum + topic.score, 0);

  if (otherTotal > 0) {
    visible.push({
      label: "Other",
      value: otherTotal,
      color: topicPieColors[7],
    });
  }

  return visible;
}

function formatTopicShare(value: number, total: number) {
  if (total <= 0) {
    return "0%";
  }

  return `${Math.round((value / total) * 100)}%`;
}

function formatCompactNumber(value: number) {
  return new Intl.NumberFormat(undefined, {
    maximumFractionDigits: 1,
    notation: value >= 1000 ? "compact" : "standard",
  }).format(value);
}

function ProfileCard({
  onRemove,
  profile,
}: {
  onRemove: (profile: ConnectedProfile) => void;
  profile: ConnectedProfile;
}) {
  const color = platformColors[profile.platform];
  const secondaryColor = platformSecondaryColors[profile.platform];

  return (
    <div
      className="rounded-lg border bg-black/30 p-3"
      style={{
        borderColor: `${color}30`,
        boxShadow: `inset 3px 0 0 ${secondaryColor}`,
      }}
    >
      <div className="flex items-start justify-between gap-3">
        <div className="flex min-w-0 items-center gap-3">
          <div
            className="flex h-9 w-9 shrink-0 items-center justify-center rounded-md border text-xs font-bold"
            style={{
              borderColor: `${color}55`,
              color,
              backgroundColor: `${color}14`,
            }}
          >
            {platformLabels[profile.platform].slice(0, 2).toUpperCase()}
          </div>
          <div className="min-w-0">
            <p className="truncate font-semibold">{profile.handle}</p>
            <p className="mt-1 font-mono text-[10px] uppercase text-muted-foreground">
              {platformLabels[profile.platform]}
            </p>
          </div>
        </div>
        <button
          className="flex h-8 w-8 shrink-0 items-center justify-center rounded-md border border-white/10 bg-white/[0.03] text-danger"
          type="button"
          onClick={() => onRemove(profile)}
          aria-label={`Remove ${profile.handle}`}
        >
          <Trash2 className="h-3.5 w-3.5" aria-hidden="true" />
        </button>
      </div>

      <div className="mt-4 grid grid-cols-2 gap-2 text-xs">
        <div className="rounded-md bg-white/[0.03] p-2">
          <p className="font-mono uppercase text-muted-foreground">status</p>
          <StatusBadge status={profile.status} />
        </div>
        <div className="rounded-md bg-white/[0.03] p-2">
          <p className="font-mono uppercase text-muted-foreground">confidence</p>
          <p className="mt-1 font-semibold">{profile.dataConfidence}</p>
        </div>
      </div>

      <div className="mt-3 flex items-center gap-2 text-xs text-muted-foreground">
        {profile.lastSyncedAt ? (
          <CheckCircle2 className="h-3.5 w-3.5 text-success" aria-hidden="true" />
        ) : (
          <Clock3 className="h-3.5 w-3.5 text-primary" aria-hidden="true" />
        )}
        <span>{formatLastSync(profile.lastSyncedAt)}</span>
      </div>
    </div>
  );
}

function PlatformProgress({
  entry,
}: {
  entry: PlatformSolved;
}) {
  const knownSolved = entry.easySolved + entry.mediumSolved + entry.hardSolved;
  const unknownSolved = Math.max(entry.solved - knownSolved, 0);
  const distributionTotal = Math.max(entry.solved, knownSolved, 1);
  const segments = [
    { label: "Easy", value: entry.easySolved, color: difficultyColor("Easy") },
    { label: "Medium", value: entry.mediumSolved, color: difficultyColor("Medium") },
    { label: "Hard", value: entry.hardSolved, color: difficultyColor("Hard") },
    { label: "Unrated", value: unknownSolved, color: "rgba(255,255,255,0.18)" },
  ].filter((segment) => segment.value > 0);

  return (
    <div>
      <div className="mb-2 flex items-center justify-between gap-3 text-sm">
        <span>{platformLabels[entry.platform]}</span>
        <span className="font-mono text-muted-foreground">
          {entry.solved} solved
        </span>
      </div>
      <div className="flex h-2 overflow-hidden rounded-full bg-white/10">
        {segments.map((segment) => (
          <div
            className="h-full"
            key={segment.label}
            style={{
              backgroundColor: segment.color,
              width: `${(segment.value / distributionTotal) * 100}%`,
            }}
          />
        ))}
      </div>
      <div className="mt-2 flex flex-wrap gap-x-3 gap-y-1 font-mono text-[10px] uppercase text-muted-foreground">
        <span style={{ color: difficultyColor("Easy") }}>Easy {entry.easySolved}</span>
        <span style={{ color: difficultyColor("Medium") }}>Medium {entry.mediumSolved}</span>
        <span style={{ color: difficultyColor("Hard") }}>Hard {entry.hardSolved}</span>
        {unknownSolved > 0 ? <span>Unrated {unknownSolved}</span> : null}
      </div>
    </div>
  );
}

function ChartPanel({
  children,
  eyebrow,
  footer,
  title,
}: {
  children: ReactNode;
  eyebrow: string;
  footer: string;
  title: string;
}) {
  return (
    <div className="glass-panel overflow-hidden rounded-xl">
      <div className="border-b border-white/10 px-4 py-3">
        <p className="font-mono text-[11px] uppercase text-tertiary">{eyebrow}</p>
        <h2 className="mt-1 text-lg font-semibold">{title}</h2>
      </div>
      <div className="p-3">{children}</div>
      <p className="border-t border-white/10 px-4 py-3 text-xs text-muted-foreground">
        {footer}
      </p>
    </div>
  );
}

function StatusBadge({ status }: { status: ConnectedProfile["status"] }) {
  const color =
    status === "active"
      ? "text-success"
      : status === "failed"
        ? "text-danger"
        : "text-primary";

  return (
    <span className={`mt-1 block font-mono text-[11px] uppercase ${color}`}>
      {status}
    </span>
  );
}

function currentRatingForPlatform(platform: Platform, dashboard: DashboardResponse) {
  const platformSolved = dashboard.platformSolved.find((entry) => entry.platform === platform);
  if (platformSolved?.currentRating != null) {
    return platformSolved.currentRating;
  }

  const history = dashboard.ratingHistoryByPlatform[platform] ?? [];
  if (history.length === 0) {
    return null;
  }

  return history[history.length - 1].rating;
}

function buildDashboardCoachInsight(
  dashboard: DashboardResponse,
  analysis: ProfileAnalysisResponse | null,
): DashboardCoachInsight {
  const fallback = {
    ...dashboard.coachInsight,
    signals: [],
    sourceLabel: "dashboard",
  };

  if (!analysis) {
    return fallback;
  }

  const displayName =
    dashboard.user.username?.trim() ||
    dashboard.user.email?.split("@")[0] ||
    "coder";
  const aiInsight = pickBalancedAIInsight(analysis);
  const behavior = analysis.profileNarrative.behaviorPatterns[0];
  const strength = analysis.profileNarrative.strengths[0];
  const weakness = analysis.profileNarrative.weaknesses[0];
  const recommendation = analysis.recommendations[0];
  const gap = analysis.topicAnalysis.gaps[0] ?? analysis.topicAnalysis.weak[0];
  const strong = analysis.topicAnalysis.strong[0];
  const focusTopic =
    aiInsight?.title ||
    behavior?.title ||
    recommendation?.title ||
    "AI profile readout";
  const summary =
    aiInsight?.insight ||
    behavior?.detail ||
    analysis.focus;
  const action =
    recommendation?.actions[0] ||
    recommendation?.reason ||
    strength?.detail ||
    weakness?.detail ||
    analysis.benchmark.explanation ||
    gap?.reason ||
    fallback.action;

  return {
    greeting: `Welcome, ${displayName}`,
    focusTopic,
    summary,
    action,
    signals: buildCoachSignals(analysis, strong),
    sourceLabel:
      analysis.aiInsights.length > 0 || analysis.profileNarrative.source === "ai"
        ? "ai coach"
        : "analysis",
  };
}

function pickBalancedAIInsight(analysis: ProfileAnalysisResponse) {
  const balancedKeywords = [
    "accuracy",
    "behavior",
    "consistency",
    "growth",
    "momentum",
    "quality",
    "rhythm",
    "speed",
    "velocity",
  ];

  return (
    analysis.aiInsights.find((insight) => {
      const text = `${insight.title} ${insight.insight}`.toLowerCase();
      return balancedKeywords.some((keyword) => text.includes(keyword));
    }) ?? analysis.aiInsights[0]
  );
}

function buildCoachSignals(
  analysis: ProfileAnalysisResponse,
  strongTopic?: ProfileAnalysisResponse["topicAnalysis"]["strong"][number],
): DashboardCoachSignal[] {
  const signals: DashboardCoachSignal[] = [
    {
      label: "consistency",
      tone: "#64f4ac",
      value: `${analysis.consistency.score}/100`,
    },
    {
      label: "accuracy",
      tone: "#2fd9f4",
      value: `${Math.round(analysis.overview.acceptanceRate30)}%`,
    },
    {
      label: "speed",
      tone: "#ffcf5a",
      value:
        analysis.velocity.label ||
        `${analysis.overview.solveVelocity30.toFixed(1)} solved/day`,
    },
    {
      label: "growth",
      tone: "#ddb7ff",
      value:
        analysis.growth.label ||
        `${formatSignedNumber(analysis.growth.ratingChange90)} in 90d`,
    },
  ];

  if (strongTopic?.topic) {
    signals[3] = {
      label: "strongest topic",
      tone: "#ddb7ff",
      value: strongTopic.topic,
    };
  }

  return signals;
}

function formatSignedNumber(value: number) {
  if (value > 0) {
    return `+${value}`;
  }

  return String(value);
}

function questionDifficultyLabel(question: StudyPlanItem) {
  const parts = [question.stage, question.difficulty];
  if (question.rating != null && question.rating > 0) {
    parts.push(String(question.rating));
  }
  return parts.filter(Boolean).join(" / ");
}

function maxRatingForPlatform(platform: Platform, dashboard: DashboardResponse) {
  const history = dashboard.ratingHistoryByPlatform[platform] ?? [];
  if (history.length === 0) {
    return null;
  }

  return Math.max(...history.map((point) => point.rating));
}

function ratingTitleForPlatform(platform: Platform, rating: number | null) {
  if (rating == null || rating <= 0) {
    return "Unrated";
  }

  if (platform === "codechef") {
    if (rating >= 2500) return "7 star";
    if (rating >= 2200) return "6 star";
    if (rating >= 2000) return "5 star";
    if (rating >= 1800) return "4 star";
    if (rating >= 1600) return "3 star";
    if (rating >= 1400) return "2 star";
    return "1 star";
  }

  if (platform === "codeforces") {
    if (rating >= 3000) return "Legendary GM";
    if (rating >= 2600) return "International GM";
    if (rating >= 2400) return "Grandmaster";
    if (rating >= 2300) return "International Master";
    if (rating >= 2100) return "Master";
    if (rating >= 1900) return "Candidate Master";
    if (rating >= 1600) return "Expert";
    if (rating >= 1400) return "Specialist";
    if (rating >= 1200) return "Pupil";
    return "Newbie";
  }

  if (rating >= 2200) {
    return "Guardian";
  }
  if (rating >= 1850) {
    return "Knight";
  }
  return "Contestant";
}

function formatLastSync(value: string | null) {
  if (!value) {
    return "Waiting for first sync";
  }

  return `Last synced ${new Date(value).toLocaleDateString()}`;
}

function formatDateTime(value: string) {
  if (!value) {
    return "Sync time unavailable";
  }

  return new Date(value).toLocaleString();
}

function formatRatingLabel(point: RatingPoint) {
  if (!point.ratedAt) {
    return point.label;
  }

  return new Date(point.ratedAt).toLocaleDateString(undefined, {
    day: "2-digit",
    month: "short",
    year: "2-digit",
  });
}

function verdictTone(verdict: string) {
  if (verdict === "accepted") {
    return "text-success";
  }

  if (verdict === "time_limit" || verdict === "runtime_error") {
    return "text-primary";
  }

  return "text-danger";
}
