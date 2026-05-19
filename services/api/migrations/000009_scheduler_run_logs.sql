-- +goose Up
CREATE TABLE IF NOT EXISTS scheduler_run_logs (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  job_name TEXT NOT NULL,
  status TEXT NOT NULL DEFAULT 'running',
  started_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  finished_at TIMESTAMPTZ,
  profiles_seen INTEGER NOT NULL DEFAULT 0,
  profiles_synced INTEGER NOT NULL DEFAULT 0,
  failures INTEGER NOT NULL DEFAULT 0,
  error TEXT,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS scheduler_run_logs_job_started_idx
  ON scheduler_run_logs(job_name, started_at DESC);

CREATE INDEX IF NOT EXISTS sync_jobs_status_created_idx
  ON sync_jobs(status, created_at);

-- +goose Down
DROP INDEX IF EXISTS sync_jobs_status_created_idx;
DROP TABLE IF EXISTS scheduler_run_logs;
