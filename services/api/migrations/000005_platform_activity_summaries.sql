-- +goose Up
CREATE TABLE IF NOT EXISTS platform_activity_summaries (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  connected_profile_id UUID NOT NULL REFERENCES connected_profiles(id) ON DELETE CASCADE,
  user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  platform platform NOT NULL,
  handle TEXT NOT NULL,
  topic_distribution JSONB NOT NULL DEFAULT '[]',
  difficulty_distribution JSONB NOT NULL DEFAULT '{}',
  recent_problem_details JSONB NOT NULL DEFAULT '[]',
  window_7_days JSONB NOT NULL DEFAULT '{}',
  window_30_days JSONB NOT NULL DEFAULT '{}',
  data_notes TEXT[] NOT NULL DEFAULT '{}',
  generated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  UNIQUE (connected_profile_id),
  UNIQUE (user_id, platform)
);

CREATE INDEX IF NOT EXISTS platform_activity_summaries_user_id_idx ON platform_activity_summaries(user_id);

-- +goose Down
DROP TABLE IF EXISTS platform_activity_summaries;
