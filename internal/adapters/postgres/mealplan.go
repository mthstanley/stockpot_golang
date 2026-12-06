package postgres

import (
	"context"
	"errors"
	"fmt"
	"strconv"

	"github.com/jackc/pgx/v5"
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
			ID:      &p.ID,
			Name:    p.Name,
			Notes:   convertText(p.Notes),
			Owner:   *convertToUserDomainModel(p.AppUser),
			Recipes: []recipe.Recipe{},
		})
	}

	if err := attachRecipeIDs(ctx, queries, plans); err != nil {
		return nil, err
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

	plans := []mealplan.MealPlan{{
		ID:      &dbPlan.ID,
		Name:    dbPlan.Name,
		Notes:   convertText(dbPlan.Notes),
		Owner:   *convertToUserDomainModel(dbPlan.AppUser),
		Recipes: []recipe.Recipe{},
	}}
	if err := attachRecipeIDs(ctx, queries, plans); err != nil {
		return nil, err
	}
	return &plans[0], nil
}

func (r MealPlanRepository) Create(ctx context.Context, plan mealplan.MealPlan) (*mealplan.MealPlan, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to create db transaction: %w", err)
	}

	defer func() { _ = tx.Rollback(ctx) }()
	qtx := db.New(r.db).WithTx(tx)

	created, err := qtx.InsertMealPlan(ctx, db.InsertMealPlanParams{
		Name:  plan.Name,
		Notes: convertToText(plan.Notes),
		Owner: *plan.Owner.ID,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to insert meal plan: %w", err)
	}

	if err := setMealPlanRecipes(ctx, qtx, created.ID, plan.Recipes); err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return r.GetByID(ctx, created.ID)
}

func (r MealPlanRepository) Update(ctx context.Context, plan mealplan.MealPlan) (*mealplan.MealPlan, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to create db transaction: %w", err)
	}

	defer func() { _ = tx.Rollback(ctx) }()
	qtx := db.New(r.db).WithTx(tx)

	updated, err := qtx.UpdateMealPlan(ctx, db.UpdateMealPlanParams{
		ID:    *plan.ID,
		Name:  plan.Name,
		Notes: convertToText(plan.Notes),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, mealPlanNotFound(*plan.ID, err)
		}
		return nil, fmt.Errorf("failed to update meal plan: %w", err)
	}

	if err := setMealPlanRecipes(ctx, qtx, updated.ID, plan.Recipes); err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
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

// setMealPlanRecipes makes the plan's recipes exactly the given ones: it
// removes the rows that are no longer included, then adds the new ones.
// Callers run it inside a transaction.
func setMealPlanRecipes(ctx context.Context, qtx *db.Queries, planID int64, recipes []recipe.Recipe) error {
	recipeIDs := make([]int64, 0, len(recipes))
	for _, r := range recipes {
		if r.ID != nil {
			recipeIDs = append(recipeIDs, *r.ID)
		}
	}

	err := qtx.DeleteMealPlanRecipesExcept(ctx, db.DeleteMealPlanRecipesExceptParams{
		MealPlan:  planID,
		RecipeIds: recipeIDs,
	})
	if err != nil {
		return fmt.Errorf("failed to remove meal plan recipes: %w", err)
	}

	err = qtx.InsertMealPlanRecipes(ctx, db.InsertMealPlanRecipesParams{
		MealPlan:  planID,
		RecipeIds: recipeIDs,
	})
	if err != nil {
		return fmt.Errorf("failed to add meal plan recipes: %w", err)
	}
	return nil
}

// attachRecipeIDs fills in each plan's Recipes with ID-only recipes, in one
// query for all the plans.
func attachRecipeIDs(ctx context.Context, queries *db.Queries, plans []mealplan.MealPlan) error {
	if len(plans) == 0 {
		return nil
	}

	planIDs := make([]int64, 0, len(plans))
	index := make(map[int64]int, len(plans))
	for i, p := range plans {
		planIDs = append(planIDs, *p.ID)
		index[*p.ID] = i
	}

	rows, err := queries.GetMealPlanRecipeIDs(ctx, planIDs)
	if err != nil {
		return fmt.Errorf("failed to retrieve meal plan recipes: %w", err)
	}

	for _, row := range rows {
		i, ok := index[row.MealPlan]
		if !ok {
			return errors.New("missing meal plan for meal plan recipe")
		}
		plans[i].Recipes = append(plans[i].Recipes, recipe.Recipe{ID: &row.Recipe})
	}
	return nil
}
