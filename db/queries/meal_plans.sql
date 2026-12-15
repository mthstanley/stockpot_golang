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
