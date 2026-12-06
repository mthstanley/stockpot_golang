package mealplan

import (
	"context"
	"fmt"

	"github.com/mthstanley/stockpot/internal/core/recipe"
	"github.com/mthstanley/stockpot/internal/core/user"
)

const EntityType = "meal plan"

type MealPlan struct {
	ID      *int64
	Name    string
	Notes   *string
	Owner   user.User
	Recipes []recipe.Recipe
}

// Repository stores meal plans. It only reads and writes the IDs of a plan's
// recipes, so the Recipes it returns have nothing but their ID set.
type Repository interface {
	GetByOwner(ctx context.Context, ownerID int64, page int32, size int32, search string) ([]MealPlan, error)
	CountByOwner(ctx context.Context, ownerID int64, search string) (int64, error)
	GetByID(ctx context.Context, id int64) (*MealPlan, error)
	Create(ctx context.Context, plan MealPlan) (*MealPlan, error)
	Update(ctx context.Context, plan MealPlan) (*MealPlan, error)
	DeleteByID(ctx context.Context, id int64) (*MealPlan, error)
}

type Service interface {
	GetByOwner(ctx context.Context, ownerID int64, page int32, size int32, search string) ([]MealPlan, error)
	CountByOwner(ctx context.Context, ownerID int64, search string) (int64, error)
	GetByID(ctx context.Context, id int64) (*MealPlan, error)
	Create(ctx context.Context, plan MealPlan) (*MealPlan, error)
	Update(ctx context.Context, plan MealPlan) (*MealPlan, error)
	DeleteByID(ctx context.Context, id int64) (*MealPlan, error)
}

type DefaultService struct {
	repo          Repository
	recipeService recipe.Service
}

func NewDefaultService(repo Repository, recipeService recipe.Service) *DefaultService {
	return &DefaultService{repo, recipeService}
}

func (s DefaultService) GetByOwner(ctx context.Context, ownerID int64, page int32, size int32, search string) ([]MealPlan, error) {
	plans, err := s.repo.GetByOwner(ctx, ownerID, page, size, search)
	if err != nil {
		return nil, err
	}
	return s.hydrate(ctx, plans)
}

func (s DefaultService) CountByOwner(ctx context.Context, ownerID int64, search string) (int64, error) {
	return s.repo.CountByOwner(ctx, ownerID, search)
}

func (s DefaultService) GetByID(ctx context.Context, id int64) (*MealPlan, error) {
	plan, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return s.hydrateOne(ctx, *plan)
}

func (s DefaultService) Create(ctx context.Context, plan MealPlan) (*MealPlan, error) {
	saved, err := s.repo.Create(ctx, plan)
	if err != nil {
		return nil, err
	}
	return s.hydrateOne(ctx, *saved)
}

func (s DefaultService) Update(ctx context.Context, plan MealPlan) (*MealPlan, error) {
	saved, err := s.repo.Update(ctx, plan)
	if err != nil {
		return nil, err
	}
	return s.hydrateOne(ctx, *saved)
}

func (s DefaultService) DeleteByID(ctx context.Context, id int64) (*MealPlan, error) {
	plan, err := s.repo.DeleteByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return s.hydrateOne(ctx, *plan)
}

func (s DefaultService) hydrateOne(ctx context.Context, plan MealPlan) (*MealPlan, error) {
	plans, err := s.hydrate(ctx, []MealPlan{plan})
	if err != nil {
		return nil, err
	}
	return &plans[0], nil
}

// hydrate replaces the ID-only recipes the repository returns with full
// recipes, fetched in one call for every plan. Each plan keeps the recipe
// order the repository gave it. A recipe that no longer exists is left out.
func (s DefaultService) hydrate(ctx context.Context, plans []MealPlan) ([]MealPlan, error) {
	var ids []int64
	for _, p := range plans {
		for _, r := range p.Recipes {
			if r.ID != nil {
				ids = append(ids, *r.ID)
			}
		}
	}

	recipes, err := s.recipeService.GetByIDs(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("failed to get meal plan recipes: %w", err)
	}
	byID := make(map[int64]recipe.Recipe, len(recipes))
	for _, r := range recipes {
		byID[*r.ID] = r
	}

	result := make([]MealPlan, 0, len(plans))
	for _, p := range plans {
		hydrated := make([]recipe.Recipe, 0, len(p.Recipes))
		for _, r := range p.Recipes {
			if r.ID == nil {
				continue
			}
			if full, ok := byID[*r.ID]; ok {
				hydrated = append(hydrated, full)
			}
		}
		p.Recipes = hydrated
		result = append(result, p)
	}
	return result, nil
}
