package mealplan

import (
	"context"
	"strings"

	"github.com/mthstanley/stockpot/internal/core"
	"github.com/mthstanley/stockpot/internal/core/recipe"
	"github.com/mthstanley/stockpot/internal/core/user"
)

const EntityType = "meal plan"

// RecipeEntityType names a recipe's membership in a plan, which is reported
// as not found when the recipe isn't in the plan.
const RecipeEntityType = "meal plan recipe"

type MealPlan struct {
	ID    *int64
	Name  string
	Notes *string
	Owner user.User
}

// Validate checks the plan's own rules: its name must not be blank.
func (p MealPlan) Validate() error {
	if strings.TrimSpace(p.Name) == "" {
		return &core.InvalidEntity{Type: EntityType, Field: "name", Reason: "must not be empty"}
	}
	return nil
}

type Repository interface {
	GetByOwner(ctx context.Context, ownerID int64, page int32, size int32, search string) ([]MealPlan, error)
	CountByOwner(ctx context.Context, ownerID int64, search string) (int64, error)
	GetByID(ctx context.Context, id int64) (*MealPlan, error)
	Create(ctx context.Context, plan MealPlan) (*MealPlan, error)
	Update(ctx context.Context, plan MealPlan) (*MealPlan, error)
	DeleteByID(ctx context.Context, id int64) (*MealPlan, error)
	GetRecipes(ctx context.Context, planID int64, page int32, size int32, search string) ([]recipe.Recipe, error)
	CountRecipes(ctx context.Context, planID int64, search string) (int64, error)
	AddRecipe(ctx context.Context, planID int64, recipeID int64) error
	RemoveRecipe(ctx context.Context, planID int64, recipeID int64) error
}

type Service interface {
	GetByOwner(ctx context.Context, ownerID int64, page int32, size int32, search string) ([]MealPlan, error)
	CountByOwner(ctx context.Context, ownerID int64, search string) (int64, error)
	GetByID(ctx context.Context, id int64) (*MealPlan, error)
	Create(ctx context.Context, plan MealPlan) (*MealPlan, error)
	Update(ctx context.Context, plan MealPlan) (*MealPlan, error)
	DeleteByID(ctx context.Context, id int64) (*MealPlan, error)
	GetRecipes(ctx context.Context, planID int64, page int32, size int32, search string) ([]recipe.Recipe, error)
	CountRecipes(ctx context.Context, planID int64, search string) (int64, error)
	AddRecipe(ctx context.Context, planID int64, recipeID int64) (*recipe.Recipe, error)
	RemoveRecipe(ctx context.Context, planID int64, recipeID int64) (*recipe.Recipe, error)
}

type DefaultService struct {
	repo          Repository
	recipeService recipe.Service
}

func NewDefaultService(repo Repository, recipeService recipe.Service) *DefaultService {
	return &DefaultService{repo, recipeService}
}

func (s DefaultService) GetByOwner(ctx context.Context, ownerID int64, page int32, size int32, search string) ([]MealPlan, error) {
	return s.repo.GetByOwner(ctx, ownerID, page, size, search)
}

func (s DefaultService) CountByOwner(ctx context.Context, ownerID int64, search string) (int64, error) {
	return s.repo.CountByOwner(ctx, ownerID, search)
}

func (s DefaultService) GetByID(ctx context.Context, id int64) (*MealPlan, error) {
	return s.repo.GetByID(ctx, id)
}

func (s DefaultService) Create(ctx context.Context, plan MealPlan) (*MealPlan, error) {
	if err := plan.Validate(); err != nil {
		return nil, err
	}
	return s.repo.Create(ctx, plan)
}

func (s DefaultService) Update(ctx context.Context, plan MealPlan) (*MealPlan, error) {
	if err := plan.Validate(); err != nil {
		return nil, err
	}
	return s.repo.Update(ctx, plan)
}

func (s DefaultService) DeleteByID(ctx context.Context, id int64) (*MealPlan, error) {
	return s.repo.DeleteByID(ctx, id)
}

func (s DefaultService) GetRecipes(ctx context.Context, planID int64, page int32, size int32, search string) ([]recipe.Recipe, error) {
	return s.repo.GetRecipes(ctx, planID, page, size, search)
}

func (s DefaultService) CountRecipes(ctx context.Context, planID int64, search string) (int64, error) {
	return s.repo.CountRecipes(ctx, planID, search)
}

// AddRecipe adds an existing recipe to a plan and returns it. Adding a recipe
// that is already in the plan does nothing.
func (s DefaultService) AddRecipe(ctx context.Context, planID int64, recipeID int64) (*recipe.Recipe, error) {
	rec, err := s.recipeService.GetByID(ctx, recipeID)
	if err != nil {
		return nil, err
	}
	if err := s.repo.AddRecipe(ctx, planID, recipeID); err != nil {
		return nil, err
	}
	return rec, nil
}

// RemoveRecipe removes a recipe from a plan and returns it. A recipe that
// isn't in the plan is reported as not found.
func (s DefaultService) RemoveRecipe(ctx context.Context, planID int64, recipeID int64) (*recipe.Recipe, error) {
	rec, err := s.recipeService.GetByID(ctx, recipeID)
	if err != nil {
		return nil, err
	}
	if err := s.repo.RemoveRecipe(ctx, planID, recipeID); err != nil {
		return nil, err
	}
	return rec, nil
}
