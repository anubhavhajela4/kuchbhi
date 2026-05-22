-- +goose Up
CREATE TABLE IF NOT EXISTS platform_profile_stats (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  connected_profile_id UUID NOT NULL REFERENCES connected_profiles(id) ON DELETE CASCADE,
  user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  platform platform NOT NULL,
  handle TEXT NOT NULL,
  display_name TEXT,
  avatar_url TEXT,
  ranking INTEGER,
  reputation INTEGER,
  total_solved INTEGER NOT NULL DEFAULT 0,
  easy_solved INTEGER NOT NULL DEFAULT 0,
  medium_solved INTEGER NOT NULL DEFAULT 0,
  hard_solved INTEGER NOT NULL DEFAULT 0,
  topic_stats JSONB NOT NULL DEFAULT '[]',
  language_stats JSONB NOT NULL DEFAULT '[]',
  badges JSONB NOT NULL DEFAULT '[]',
  contest_ranking JSONB NOT NULL DEFAULT '{}',
  profile_payload JSONB NOT NULL DEFAULT '{}',
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  UNIQUE (connected_profile_id),
  UNIQUE (user_id, platform)
);

CREATE INDEX IF NOT EXISTS platform_profile_stats_user_id_idx ON platform_profile_stats(user_id);

-- +goose Down
DROP TABLE IF EXISTS platform_profile_stats;
