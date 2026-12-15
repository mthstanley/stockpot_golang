-- +goose Up
CREATE TABLE meal_plan (
  id BIGSERIAL PRIMARY KEY,
  name TEXT NOT NULL CHECK (btrim(name) <> ''),
  notes TEXT,
  owner BIGINT NOT NULL REFERENCES app_user (id) ON DELETE CASCADE,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  CONSTRAINT meal_plan_owner_name_key UNIQUE (owner, name)
);

-- +goose Down
DROP TABLE meal_plan;
