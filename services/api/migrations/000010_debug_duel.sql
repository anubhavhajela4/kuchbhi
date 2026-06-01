-- +goose Up
CREATE TABLE IF NOT EXISTS debug_challenges (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  slug TEXT NOT NULL UNIQUE,
  title TEXT NOT NULL,
  statement TEXT NOT NULL,
  buggy_code TEXT NOT NULL,
  language TEXT NOT NULL,
  difficulty INTEGER NOT NULL DEFAULT 1200,
  tags TEXT[] NOT NULL DEFAULT '{}',
  visible_tests JSONB NOT NULL DEFAULT '[]'::jsonb,
  expected_fixes JSONB NOT NULL DEFAULT '[]'::jsonb,
  hidden_bugs JSONB NOT NULL DEFAULT '[]'::jsonb,
  status TEXT NOT NULL DEFAULT 'published',
  time_limit_ms INTEGER NOT NULL DEFAULT 1500,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  CONSTRAINT debug_challenges_status_check CHECK (status IN ('draft', 'published', 'archived'))
);

CREATE INDEX IF NOT EXISTS debug_challenges_status_difficulty_idx
  ON debug_challenges(status, difficulty);

CREATE INDEX IF NOT EXISTS debug_challenges_language_status_idx
  ON debug_challenges(language, status);

CREATE INDEX IF NOT EXISTS debug_challenges_tags_gin_idx
  ON debug_challenges USING GIN (tags);

CREATE TABLE IF NOT EXISTS debug_matches (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  challenge_id UUID NOT NULL REFERENCES debug_challenges(id) ON DELETE RESTRICT,
  player_one_user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  player_two_user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  player_one_rating_before INTEGER NOT NULL,
  player_two_rating_before INTEGER NOT NULL,
  player_one_rating_after INTEGER,
  player_two_rating_after INTEGER,
  player_one_solved_at TIMESTAMPTZ,
  player_two_solved_at TIMESTAMPTZ,
  winner_user_id UUID,
  status TEXT NOT NULL DEFAULT 'active',
  phase TEXT NOT NULL DEFAULT 'countdown',
  finish_reason TEXT,
  timer_seconds INTEGER NOT NULL DEFAULT 180,
  countdown_started_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  started_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  finished_at TIMESTAMPTZ,
  reconnect_deadline_at TIMESTAMPTZ,
  match_seed TEXT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  CONSTRAINT debug_matches_status_check CHECK (status IN ('active', 'finished', 'cancelled', 'expired'))
);

CREATE INDEX IF NOT EXISTS debug_matches_status_started_idx
  ON debug_matches(status, started_at DESC);

CREATE INDEX IF NOT EXISTS debug_matches_player_one_idx
  ON debug_matches(player_one_user_id, status);

CREATE INDEX IF NOT EXISTS debug_matches_player_two_idx
  ON debug_matches(player_two_user_id, status);

CREATE INDEX IF NOT EXISTS debug_matches_active_idx
  ON debug_matches(status, reconnect_deadline_at)
  WHERE status = 'active';

CREATE TABLE IF NOT EXISTS debug_submissions (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  match_id UUID NOT NULL REFERENCES debug_matches(id) ON DELETE CASCADE,
  challenge_id UUID NOT NULL REFERENCES debug_challenges(id) ON DELETE CASCADE,
  user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  attempt_no INTEGER NOT NULL,
  language TEXT NOT NULL,
  source_code TEXT NOT NULL,
  source_hash TEXT NOT NULL,
  verdict TEXT NOT NULL,
  visible_test_result JSONB NOT NULL DEFAULT '{}'::jsonb,
  hidden_test_result JSONB NOT NULL DEFAULT '{}'::jsonb,
  bugs_fixed_count INTEGER NOT NULL DEFAULT 0,
  compile_ms INTEGER NOT NULL DEFAULT 0,
  run_ms INTEGER NOT NULL DEFAULT 0,
  submitted_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  CONSTRAINT debug_submissions_match_attempt_unique UNIQUE (match_id, user_id, attempt_no)
);

CREATE INDEX IF NOT EXISTS debug_submissions_match_user_time_idx
  ON debug_submissions(match_id, user_id, submitted_at DESC);

CREATE INDEX IF NOT EXISTS debug_submissions_user_time_idx
  ON debug_submissions(user_id, submitted_at DESC);

CREATE TABLE IF NOT EXISTS debug_ratings (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  match_id UUID NOT NULL REFERENCES debug_matches(id) ON DELETE CASCADE,
  season_id TEXT NOT NULL,
  rating_before INTEGER NOT NULL,
  rating_after INTEGER NOT NULL,
  rating_delta INTEGER NOT NULL,
  k_factor INTEGER NOT NULL,
  result TEXT NOT NULL,
  provisional BOOLEAN NOT NULL DEFAULT TRUE,
  win_streak_after INTEGER NOT NULL DEFAULT 0,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  CONSTRAINT debug_ratings_match_user_unique UNIQUE (match_id, user_id)
);

CREATE INDEX IF NOT EXISTS debug_ratings_user_created_idx
  ON debug_ratings(user_id, created_at DESC);

CREATE INDEX IF NOT EXISTS debug_ratings_season_rating_idx
  ON debug_ratings(season_id, rating_after DESC);

CREATE TABLE IF NOT EXISTS matchmaking_queue (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  rating INTEGER NOT NULL,
  rating_bucket TEXT NOT NULL,
  language TEXT NOT NULL,
  status TEXT NOT NULL DEFAULT 'queued',
  redis_entry_key TEXT,
  ws_session_id TEXT,
  matched_match_id UUID REFERENCES debug_matches(id) ON DELETE SET NULL,
  enqueued_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  last_seen_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  expires_at TIMESTAMPTZ NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  CONSTRAINT matchmaking_queue_status_check CHECK (status IN ('queued', 'matched', 'expired', 'cancelled'))
);

CREATE INDEX IF NOT EXISTS matchmaking_queue_status_bucket_idx
  ON matchmaking_queue(status, rating_bucket, enqueued_at);

CREATE INDEX IF NOT EXISTS matchmaking_queue_expires_idx
  ON matchmaking_queue(expires_at);

CREATE UNIQUE INDEX IF NOT EXISTS matchmaking_queue_active_user_idx
  ON matchmaking_queue(user_id)
  WHERE status IN ('queued', 'matched');

INSERT INTO debug_challenges (
  slug,
  title,
  statement,
  buggy_code,
  language,
  difficulty,
  tags,
  visible_tests,
  expected_fixes,
  hidden_bugs,
  time_limit_ms,
  status
)
VALUES
(
  'binary-search-boundary-bug',
  'Binary Search Boundary Bug',
  'The search is almost correct but misses the lower bound and midpoint update case.',
  'int search(vector<int>& a, int target) { int low = 0, high = (int)a.size(); while (low < high) { int mid = (low + high) / 2; if (a[mid] < target) low = mid + 1; else high = mid; } return low; }',
  'cpp',
  1280,
  ARRAY['binary-search', 'indexing', 'loop-invariant'],
  '[{"name":"sample-1","input":"5 7\n1 3 5 7 9","expected":"3"},{"name":"sample-2","input":"4 6\n1 2 4 8","expected":"2"}]'::jsonb,
  '["high = (int)a.size() - 1", "low <= high"]'::jsonb,
  '[{"category":"off_by_one","fixToken":"high = (int)a.size() - 1"},{"category":"wrong_condition","fixToken":"low <= high"}]'::jsonb,
  1500,
  'published'
)
ON CONFLICT (slug) DO NOTHING;

-- +goose Down
DROP TABLE IF EXISTS matchmaking_queue;
DROP TABLE IF EXISTS debug_ratings;
DROP TABLE IF EXISTS debug_submissions;
DROP TABLE IF EXISTS debug_matches;
DROP TABLE IF EXISTS debug_challenges;