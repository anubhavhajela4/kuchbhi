-- +goose Up
CREATE TABLE IF NOT EXISTS study_plan_snapshots (
  user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  plan_date DATE NOT NULL,
  payload JSONB NOT NULL,
  generated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (user_id, plan_date)
);

CREATE INDEX IF NOT EXISTS study_plan_snapshots_user_date_idx
  ON study_plan_snapshots(user_id, plan_date DESC);

-- +goose Down
DROP TABLE IF EXISTS study_plan_snapshots;
