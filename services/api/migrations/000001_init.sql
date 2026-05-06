-- +goose Up
CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TYPE platform AS ENUM ('codeforces', 'leetcode', 'codechef');
CREATE TYPE sync_status AS ENUM ('pending', 'syncing', 'active', 'failed');
CREATE TYPE data_confidence AS ENUM ('high', 'medium', 'low');

CREATE TABLE users (
  id UUID PRIMARY KEY,
  email TEXT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE connected_profiles (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  platform platform NOT NULL,
  handle TEXT NOT NULL,
  status sync_status NOT NULL DEFAULT 'pending',
  data_confidence data_confidence NOT NULL DEFAULT 'low',
  last_synced_at TIMESTAMPTZ,
  last_error TEXT,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  UNIQUE (user_id, platform)
);

CREATE TABLE sync_jobs (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  connected_profile_id UUID NOT NULL REFERENCES connected_profiles(id) ON DELETE CASCADE,
  status sync_status NOT NULL DEFAULT 'pending',
  started_at TIMESTAMPTZ,
  finished_at TIMESTAMPTZ,
  error TEXT,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE raw_snapshots (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  connected_profile_id UUID NOT NULL REFERENCES connected_profiles(id) ON DELETE CASCADE,
  source TEXT NOT NULL,
  payload JSONB NOT NULL,
  fetched_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE problems (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  platform platform NOT NULL,
  external_id TEXT NOT NULL,
  title TEXT NOT NULL,
  url TEXT,
  difficulty INTEGER,
  tags TEXT[] NOT NULL DEFAULT '{}',
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  UNIQUE (platform, external_id)
);

CREATE TABLE submissions (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  connected_profile_id UUID NOT NULL REFERENCES connected_profiles(id) ON DELETE CASCADE,
  problem_id UUID REFERENCES problems(id) ON DELETE SET NULL,
  platform platform NOT NULL,
  external_id TEXT NOT NULL,
  verdict TEXT NOT NULL,
  language TEXT,
  submitted_at TIMESTAMPTZ NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  UNIQUE (platform, external_id)
);

CREATE TABLE rating_events (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  connected_profile_id UUID NOT NULL REFERENCES connected_profiles(id) ON DELETE CASCADE,
  platform platform NOT NULL,
  contest_id TEXT NOT NULL,
  contest_name TEXT NOT NULL,
  rank INTEGER,
  old_rating INTEGER,
  new_rating INTEGER,
  rated_at TIMESTAMPTZ NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  UNIQUE (platform, connected_profile_id, contest_id)
);

CREATE TABLE analysis_snapshots (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  consistency_score INTEGER NOT NULL DEFAULT 0,
  strong_topics JSONB NOT NULL DEFAULT '[]',
  weak_topics JSONB NOT NULL DEFAULT '[]',
  recommended_difficulty TEXT NOT NULL DEFAULT 'pending',
  summary JSONB NOT NULL DEFAULT '{}',
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE daily_plans (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  plan_date DATE NOT NULL,
  focus_topic TEXT NOT NULL,
  reason TEXT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  UNIQUE (user_id, plan_date)
);

CREATE TABLE daily_plan_items (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  daily_plan_id UUID NOT NULL REFERENCES daily_plans(id) ON DELETE CASCADE,
  problem_id UUID REFERENCES problems(id) ON DELETE SET NULL,
  title TEXT NOT NULL,
  platform platform NOT NULL,
  difficulty TEXT NOT NULL,
  reason TEXT NOT NULL,
  completed_at TIMESTAMPTZ,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX connected_profiles_user_id_idx ON connected_profiles(user_id);
CREATE INDEX submissions_user_id_submitted_at_idx ON submissions(user_id, submitted_at DESC);
CREATE INDEX submissions_problem_id_idx ON submissions(problem_id);
CREATE INDEX rating_events_user_id_rated_at_idx ON rating_events(user_id, rated_at DESC);
CREATE INDEX analysis_snapshots_user_id_created_at_idx ON analysis_snapshots(user_id, created_at DESC);
CREATE INDEX daily_plans_user_id_plan_date_idx ON daily_plans(user_id, plan_date DESC);

-- +goose Down
DROP TABLE IF EXISTS daily_plan_items;
DROP TABLE IF EXISTS daily_plans;
DROP TABLE IF EXISTS analysis_snapshots;
DROP TABLE IF EXISTS rating_events;
DROP TABLE IF EXISTS submissions;
DROP TABLE IF EXISTS problems;
DROP TABLE IF EXISTS raw_snapshots;
DROP TABLE IF EXISTS sync_jobs;
DROP TABLE IF EXISTS connected_profiles;
DROP TABLE IF EXISTS users;

DROP TYPE IF EXISTS data_confidence;
DROP TYPE IF EXISTS sync_status;
DROP TYPE IF EXISTS platform;
