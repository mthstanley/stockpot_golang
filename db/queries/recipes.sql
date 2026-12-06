-- name: InsertIngredients :many
INSERT INTO ingredient (name) 
SELECT i.name
FROM unnest(
    @names::text[]
) AS i(name)
ON CONFLICT (name) DO NOTHING RETURNING *;

-- name: InsertRecipe :one
INSERT INTO recipe (
    title,
    description,
    author,
    prep_time,
    cook_time,
    inactive_time,
    yield_quantity,
    yield_units,
    min_servings,
    max_servings
) VALUES ($1, $2, $3, $4, $5, $6, $7, (SELECT id FROM unit WHERE name = @yield_units_name), $8, $9)
RETURNING *;

-- name: InsertSteps :many
INSERT INTO step (recipe, ordinal, instruction) 
SELECT 
    unnest(@recipe_ids::bigint[]) as recipe_id,
    unnest(@ordinals::integer[]) as ordinal,
    unnest(@instructions::text[]) as instruction
RETURNING *;

-- name: InsertRecipeIngredients :many
INSERT INTO recipe_ingredient (recipe, ingredient, quantity, units, preparation) 
SELECT 
    unnest(@recipe_ids::bigint[]) as recipe_id,
    unnest(ARRAY(SELECT i.id FROM unnest(@ingredient_names::text[]) WITH ORDINALITY as n(ingredient_name, ord) JOIN ingredient i ON n.ingredient_name = i.name ORDER BY n.ord)) as ingredient_id,
    unnest(@quantities::double precision[]) as quantity,
    unnest(ARRAY(SELECT u.id FROM unnest(@unit_names::text[]) WITH ORDINALITY as n(unit_name, ord) JOIN unit u ON n.unit_name = u.name ORDER BY n.ord)) as unit_id,
    unnest(@preparations::text[]) as preparation
RETURNING *;

-- name: UpsertRecipe :one
INSERT INTO recipe (
    id,
    title,
    description,
    author,
    prep_time,
    cook_time,
    inactive_time,
    yield_quantity,
    yield_units,
    min_servings,
    max_servings
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, (SELECT id FROM unit WHERE name = @yield_units_name), $9, $10)
ON CONFLICT (id) DO UPDATE SET
    title = EXCLUDED.title,
    description = EXCLUDED.description,
    author = EXCLUDED.author,
    prep_time = EXCLUDED.prep_time,
    cook_time = EXCLUDED.cook_time,
    inactive_time = EXCLUDED.inactive_time,
    yield_quantity = EXCLUDED.yield_quantity,
    yield_units = EXCLUDED.yield_units,
    min_servings = EXCLUDED.min_servings,
    max_servings = EXCLUDED.max_servings
RETURNING *;

-- name: UpsertSteps :many
INSERT INTO step (id, recipe, ordinal, instruction) 
SELECT 
    unnest(@ids::bigint[]) as id,
    unnest(@recipe_ids::bigint[]) as recipe_id,
    unnest(@ordinals::integer[]) as ordinal,
    unnest(@instructions::text[]) as instruction
ON CONFLICT (id) DO UPDATE SET
    recipe = EXCLUDED.recipe,
    ordinal = EXCLUDED.ordinal,
    instruction = EXCLUDED.instruction
RETURNING *;

-- name: DeleteSteps :exec
DELETE FROM step
WHERE recipe = $1 AND id != ALL(@step_ids::bigint[]);

-- name: UpsertRecipeIngredients :many
INSERT INTO recipe_ingredient (id, recipe, ingredient, quantity, units, preparation) 
SELECT 
    unnest(@ids::bigint[]) as id,
    unnest(@recipe_ids::bigint[]) as recipe_id,
    unnest(ARRAY(SELECT i.id FROM unnest(@ingredient_names::text[]) WITH ORDINALITY as n(ingredient_name, ord) JOIN ingredient i ON n.ingredient_name = i.name ORDER BY n.ord)) as ingredient_id,
    unnest(@quantities::double precision[]) as quantity,
    unnest(ARRAY(SELECT u.id FROM unnest(@unit_names::text[]) WITH ORDINALITY as n(unit_name, ord) JOIN unit u ON n.unit_name = u.name ORDER BY n.ord)) as unit_id,
    unnest(@preparations::text[]) as preparation
ON CONFLICT (id) DO UPDATE SET
    recipe = EXCLUDED.recipe,
    ingredient = EXCLUDED.ingredient,
    quantity = EXCLUDED.quantity,
    units = EXCLUDED.units,
    preparation = EXCLUDED.preparation
RETURNING *;

-- name: DeleteRecipeIngredients :exec
DELETE FROM recipe_ingredient
WHERE recipe = $1 AND id != ALL(@ingredient_ids::bigint[]);

-- name: GetRecipe :one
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
    JOIN app_user au ON r.author = au.id
    JOIN unit ru ON r.yield_units = ru.id
WHERE r.id = $1;

-- name: GetRecipeSteps :many
SELECT
    s.id,
    s.recipe,
    s.ordinal,
    s.instruction
FROM step s
WHERE s.recipe = $1
ORDER BY s.ordinal;

-- name: GetRecipeIngredients :many
SELECT
    ri.id,
    ri.recipe,
    sqlc.embed(i),
    ri.quantity,
    sqlc.embed(riu),
    ri.preparation
FROM recipe_ingredient ri
JOIN ingredient i ON i.id = ri.ingredient
JOIN unit riu ON ri.units = riu.id
WHERE ri.recipe = $1
ORDER BY ri.id;

-- name: GetRecipes :many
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
    JOIN app_user au ON r.author = au.id
    JOIN unit ru ON r.yield_units = ru.id
WHERE @search_query::text = '' OR r.search_vector @@ websearch_to_tsquery('english', @search_query::text)
ORDER BY
    CASE WHEN @search_query::text = '' THEN 0
    ELSE ts_rank(r.search_vector, websearch_to_tsquery('english', @search_query::text))
    END DESC,
    r.id ASC
LIMIT sqlc.arg('limit')::bigint OFFSET sqlc.arg('offset')::bigint;

-- name: GetRecipesByIDs :many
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
    JOIN app_user au ON r.author = au.id
    JOIN unit ru ON r.yield_units = ru.id
WHERE r.id = ANY(@ids::bigint[])
ORDER BY r.id ASC;

-- name: GetAllRecipeSteps :many
SELECT
    s.id,
    s.recipe,
    s.ordinal,
    s.instruction
FROM step s
WHERE s.recipe = ANY(@recipe_ids::bigint[])
ORDER BY s.recipe, s.ordinal;

-- name: GetAllRecipeIngredients :many
SELECT
    ri.id,
    ri.recipe,
    sqlc.embed(i),
    ri.quantity,
    sqlc.embed(riu),
    ri.preparation
FROM recipe_ingredient ri
JOIN ingredient i ON i.id = ri.ingredient
JOIN unit riu ON ri.units = riu.id
WHERE ri.recipe = ANY(@recipe_ids::bigint[])
ORDER BY ri.recipe, ri.id;

-- name: DeleteRecipe :exec
DELETE FROM recipe
WHERE id = $1;

-- name: GetUnits :many
SELECT *
FROM unit
WHERE name != 'unknown';

-- name: CountRecipes :one
SELECT COUNT(1)
FROM recipe AS r
WHERE @search_query::text = '' OR r.search_vector @@ websearch_to_tsquery('english', @search_query::text);

-- name: UpdateRecipeSearchVector :exec
UPDATE recipe r
SET
  search_vector = setweight (to_tsvector ('english', coalesce(title, '')), 'A') || setweight (
    to_tsvector ('english', coalesce(description, '')),
    'B'
  ) || setweight (
    to_tsvector (
      'english',
      coalesce(
        (
          SELECT
            string_agg (i.name, ' ')
          FROM
            recipe_ingredient AS ri
            JOIN ingredient AS i on ri.ingredient = i.id
          WHERE
            ri.recipe = r.id
        ),
        ''
      )
    ),
    'C'
  )
WHERE
  r.id = $1;
