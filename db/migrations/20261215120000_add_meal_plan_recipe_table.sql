-- +goose Up
CREATE TABLE meal_plan_recipe (
  meal_plan BIGINT NOT NULL REFERENCES meal_plan (id) ON DELETE CASCADE,
  recipe BIGINT NOT NULL REFERENCES recipe (id) ON DELETE CASCADE,
  added_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (meal_plan, recipe)
);

-- +goose Down
DROP TABLE meal_plan_recipe;
