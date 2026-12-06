-- +goose Up
CREATE TABLE meal_plan (
  id BIGSERIAL PRIMARY KEY,
  name TEXT NOT NULL,
  notes TEXT,
  owner BIGINT NOT NULL REFERENCES app_user (id) ON DELETE CASCADE,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE meal_plan_recipe (
  meal_plan BIGINT NOT NULL REFERENCES meal_plan (id) ON DELETE CASCADE,
  recipe BIGINT NOT NULL REFERENCES recipe (id) ON DELETE CASCADE,
  PRIMARY KEY (meal_plan, recipe)
);

-- +goose Down
DROP TABLE meal_plan_recipe;

DROP TABLE meal_plan;
