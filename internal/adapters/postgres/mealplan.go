package postgres

import (
	"context"
	"errors"
	"fmt"
	"strconv"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	db "github.com/mthstanley/stockpot/db/sqlc"
	"github.com/mthstanley/stockpot/internal/core"
	"github.com/mthstanley/stockpot/internal/core/mealplan"
	"github.com/mthstanley/stockpot/internal/core/recipe"
)

type MealPlanRepository struct {
	db *pgxpool.Pool
}

func NewMealPlanRepository(db *pgxpool.Pool) *MealPlanRepository {
	return &MealPlanRepository{db}
}

func mealPlanNotFound(id int64, err error) error {
	return &core.EntityNotFound{Type: mealplan.EntityType, Ident: strconv.FormatInt(id, 10), Err: err}
}

// uniqueViolation is the Postgres error code for a broken unique constraint.
const uniqueViolation = "23505"

// mealPlanNameConflict reports a plan name the owner already uses when err is
// a violation of the meal_plan (owner, name) unique constraint. Otherwise it
// returns nil.
func mealPlanNameConflict(name string, err error) error {
	pgErr, ok := errors.AsType[*pgconn.PgError](err)
	if !ok || pgErr.Code != uniqueViolation || pgErr.ConstraintName != "meal_plan_owner_name_key" {
		return nil
	}
	return &core.EntityConflict{Type: mealplan.EntityType, Field: "name", Value: name, Err: err}
}

func (r MealPlanRepository) CountByOwner(ctx context.Context, ownerID int64, search string) (int64, error) {
	queries := db.New(r.db)
	return queries.CountMealPlansByOwner(ctx, db.CountMealPlansByOwnerParams{
		Owner:       ownerID,
		SearchQuery: search,
	})
}

func (r MealPlanRepository) GetByOwner(ctx context.Context, ownerID int64, page int32, size int32, search string) ([]mealplan.MealPlan, error) {
	queries := db.New(r.db)

	dbPlans, err := queries.GetMealPlansByOwner(ctx, db.GetMealPlansByOwnerParams{
		Owner:       ownerID,
		SearchQuery: search,
		Limit:       int64(size),
		Offset:      int64(page-1) * int64(size),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to retrieve meal plans: %w", err)
	}

	plans := make([]mealplan.MealPlan, 0, len(dbPlans))
	for _, p := range dbPlans {
		plans = append(plans, mealplan.MealPlan{
			ID:    &p.ID,
			Name:  p.Name,
			Notes: convertText(p.Notes),
			Owner: *convertToUserDomainModel(p.AppUser),
		})
	}
	return plans, nil
}

func (r MealPlanRepository) GetByID(ctx context.Context, id int64) (*mealplan.MealPlan, error) {
	queries := db.New(r.db)

	dbPlan, err := queries.GetMealPlan(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, mealPlanNotFound(id, err)
		}
		return nil, fmt.Errorf("failed to retrieve meal plan: %w", err)
	}

	return &mealplan.MealPlan{
		ID:    &dbPlan.ID,
		Name:  dbPlan.Name,
		Notes: convertText(dbPlan.Notes),
		Owner: *convertToUserDomainModel(dbPlan.AppUser),
	}, nil
}

func (r MealPlanRepository) Create(ctx context.Context, plan mealplan.MealPlan) (*mealplan.MealPlan, error) {
	queries := db.New(r.db)

	created, err := queries.InsertMealPlan(ctx, db.InsertMealPlanParams{
		Name:  plan.Name,
		Notes: convertToText(plan.Notes),
		Owner: *plan.Owner.ID,
	})
	if err != nil {
		if conflict := mealPlanNameConflict(plan.Name, err); conflict != nil {
			return nil, conflict
		}
		return nil, fmt.Errorf("failed to insert meal plan: %w", err)
	}
	return r.GetByID(ctx, created.ID)
}

func (r MealPlanRepository) Update(ctx context.Context, plan mealplan.MealPlan) (*mealplan.MealPlan, error) {
	queries := db.New(r.db)

	updated, err := queries.UpdateMealPlan(ctx, db.UpdateMealPlanParams{
		ID:    *plan.ID,
		Name:  plan.Name,
		Notes: convertToText(plan.Notes),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, mealPlanNotFound(*plan.ID, err)
		}
		if conflict := mealPlanNameConflict(plan.Name, err); conflict != nil {
			return nil, conflict
		}
		return nil, fmt.Errorf("failed to update meal plan: %w", err)
	}
	return r.GetByID(ctx, updated.ID)
}

func (r MealPlanRepository) DeleteByID(ctx context.Context, id int64) (*mealplan.MealPlan, error) {
	result, err := r.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get meal plan before deleting: %w", err)
	}

	queries := db.New(r.db)
	if err := queries.DeleteMealPlan(ctx, id); err != nil {
		return nil, fmt.Errorf("failed to delete meal plan: %w", err)
	}

	return result, nil
}

func (r MealPlanRepository) CountRecipes(ctx context.Context, planID int64, search string) (int64, error) {
	queries := db.New(r.db)
	return queries.CountMealPlanRecipes(ctx, db.CountMealPlanRecipesParams{
		MealPlan:    planID,
		SearchQuery: search,
	})
}

func (r MealPlanRepository) GetRecipes(ctx context.Context, planID int64, page int32, size int32, search string) ([]recipe.Recipe, error) {
	queries := db.New(r.db)

	dbRows, err := queries.GetMealPlanRecipes(ctx, db.GetMealPlanRecipesParams{
		MealPlan:    planID,
		SearchQuery: search,
		Limit:       int64(size),
		Offset:      int64(page-1) * int64(size),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to retrieve meal plan recipes: %w", err)
	}

	dbRecipes := make([]db.GetRecipesRow, 0, len(dbRows))
	for _, row := range dbRows {
		dbRecipes = append(dbRecipes, db.GetRecipesRow(row))
	}
	return hydrateRecipes(ctx, queries, dbRecipes)
}

func (r MealPlanRepository) GetAllRecipes(ctx context.Context, planID int64) ([]recipe.Recipe, error) {
	queries := db.New(r.db)

	dbRows, err := queries.GetAllMealPlanRecipes(ctx, planID)
	if err != nil {
		return nil, fmt.Errorf("failed to retrieve meal plan recipes: %w", err)
	}

	dbRecipes := make([]db.GetRecipesRow, 0, len(dbRows))
	for _, row := range dbRows {
		dbRecipes = append(dbRecipes, db.GetRecipesRow(row))
	}
	return hydrateRecipes(ctx, queries, dbRecipes)
}

// AddRecipe adds a recipe to a plan. Adding one that is already in the plan
// does nothing.
func (r MealPlanRepository) AddRecipe(ctx context.Context, planID int64, recipeID int64) error {
	queries := db.New(r.db)
	if err := queries.AddMealPlanRecipe(ctx, db.AddMealPlanRecipeParams{MealPlan: planID, Recipe: recipeID}); err != nil {
		return fmt.Errorf("failed to add recipe to meal plan: %w", err)
	}
	return nil
}

// RemoveRecipe removes a recipe from a plan, and reports it as not found when
// it isn't in the plan.
func (r MealPlanRepository) RemoveRecipe(ctx context.Context, planID int64, recipeID int64) error {
	queries := db.New(r.db)
	rows, err := queries.DeleteMealPlanRecipe(ctx, db.DeleteMealPlanRecipeParams{MealPlan: planID, Recipe: recipeID})
	if err != nil {
		return fmt.Errorf("failed to remove recipe from meal plan: %w", err)
	}
	if rows == 0 {
		return &core.EntityNotFound{
			Type:  mealplan.RecipeEntityType,
			Ident: strconv.FormatInt(recipeID, 10),
		}
	}
	return nil
}
