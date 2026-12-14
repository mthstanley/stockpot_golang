package mealplan

import (
	"context"

	"github.com/mthstanley/stockpot/internal/core/user"
)

const EntityType = "meal plan"

type MealPlan struct {
	ID    *int64
	Name  string
	Notes *string
	Owner user.User
}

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
	repo Repository
}

func NewDefaultService(repo Repository) *DefaultService {
	return &DefaultService{repo}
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
	return s.repo.Create(ctx, plan)
}

func (s DefaultService) Update(ctx context.Context, plan MealPlan) (*MealPlan, error) {
	return s.repo.Update(ctx, plan)
}

func (s DefaultService) DeleteByID(ctx context.Context, id int64) (*MealPlan, error) {
	return s.repo.DeleteByID(ctx, id)
}
