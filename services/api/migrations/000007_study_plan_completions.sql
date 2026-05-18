-- +goose Up
CREATE TABLE IF NOT EXISTS study_plan_item_completions (
  user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  plan_date DATE NOT NULL,
  item_id TEXT NOT NULL,
  completed_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (user_id, plan_date, item_id)
);

CREATE INDEX IF NOT EXISTS study_plan_item_completions_user_date_idx
  ON study_plan_item_completions(user_id, plan_date DESC);

-- +goose Down
DROP TABLE IF EXISTS study_plan_item_completions;
