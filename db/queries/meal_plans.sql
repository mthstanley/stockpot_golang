-- name: InsertMealPlan :one
INSERT INTO meal_plan (name, notes, owner)
VALUES ($1, $2, $3)
RETURNING *;

-- name: UpdateMealPlan :one
UPDATE meal_plan
SET
    name = $2,
    notes = $3
WHERE id = $1
RETURNING *;

-- name: DeleteMealPlan :exec
DELETE FROM meal_plan
WHERE id = $1;

-- name: GetMealPlan :one
SELECT
    mp.id,
    mp.name,
    mp.notes,
    sqlc.embed(au)
FROM meal_plan AS mp
JOIN app_user au ON mp.owner = au.id
WHERE mp.id = $1;

-- name: GetMealPlansByOwner :many
SELECT
    mp.id,
    mp.name,
    mp.notes,
    sqlc.embed(au)
FROM meal_plan AS mp
JOIN app_user au ON mp.owner = au.id
WHERE mp.owner = @owner
    AND (@search_query::text = '' OR mp.name ILIKE '%' || @search_query::text || '%')
ORDER BY mp.created_at DESC, mp.id DESC
LIMIT sqlc.arg('limit')::bigint OFFSET sqlc.arg('offset')::bigint;

-- name: CountMealPlansByOwner :one
SELECT COUNT(1)
FROM meal_plan AS mp
WHERE mp.owner = @owner
    AND (@search_query::text = '' OR mp.name ILIKE '%' || @search_query::text || '%');

-- name: GetMealPlanRecipes :many
SELECT
    r.id as id,
    r.title as title,
    r.description as description,
    sqlc.embed(au),
    EXTRACT(EPOCH FROM r.prep_time)::bigint_nullable as prep_time,
    EXTRACT(EPOCH FROM r.cook_time)::bigint_nullable as cook_time,
    EXTRACT(EPOCH FROM r.inactive_time)::bigint_nullable as inactive_time,
    r.yield_quantity as yield_quantity,
    sqlc.embed(ru),
    r.min_servings as min_servings,
    r.max_servings as max_servings
FROM
    recipe AS r
    JOIN meal_plan_recipe mpr ON mpr.recipe = r.id AND mpr.meal_plan = @meal_plan
    JOIN app_user au ON r.author = au.id
    JOIN unit ru ON r.yield_units = ru.id
WHERE @search_query::text = '' OR r.search_vector @@ websearch_to_tsquery('english', @search_query::text)
ORDER BY
    CASE WHEN @search_query::text = '' THEN 0
    ELSE ts_rank(r.search_vector, websearch_to_tsquery('english', @search_query::text))
    END DESC,
    mpr.added_at ASC,
    r.id ASC
LIMIT sqlc.arg('limit')::bigint OFFSET sqlc.arg('offset')::bigint;

-- name: CountMealPlanRecipes :one
SELECT COUNT(1)
FROM recipe AS r
JOIN meal_plan_recipe mpr ON mpr.recipe = r.id AND mpr.meal_plan = @meal_plan
WHERE @search_query::text = '' OR r.search_vector @@ websearch_to_tsquery('english', @search_query::text);

-- name: GetAllMealPlanRecipes :many
SELECT
    r.id as id,
    r.title as title,
    r.description as description,
    sqlc.embed(au),
    EXTRACT(EPOCH FROM r.prep_time)::bigint_nullable as prep_time,
    EXTRACT(EPOCH FROM r.cook_time)::bigint_nullable as cook_time,
    EXTRACT(EPOCH FROM r.inactive_time)::bigint_nullable as inactive_time,
    r.yield_quantity as yield_quantity,
    sqlc.embed(ru),
    r.min_servings as min_servings,
    r.max_servings as max_servings
FROM
    recipe AS r
    JOIN meal_plan_recipe mpr ON mpr.recipe = r.id AND mpr.meal_plan = @meal_plan
    JOIN app_user au ON r.author = au.id
    JOIN unit ru ON r.yield_units = ru.id
ORDER BY
    mpr.added_at ASC,
    r.id ASC;

-- name: AddMealPlanRecipe :exec
INSERT INTO meal_plan_recipe (meal_plan, recipe)
VALUES (@meal_plan, @recipe)
ON CONFLICT DO NOTHING;

-- name: DeleteMealPlanRecipe :execrows
DELETE FROM meal_plan_recipe
WHERE meal_plan = @meal_plan AND recipe = @recipe;
