package mealplan

import (
	"cmp"
	"context"
	"maps"
	"slices"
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

type Amount struct {
	Quantity float64
	Units    string
}

type ShoppingListItem struct {
	Ingredient string
	Amounts    []Amount
	Recipes    []string
}

type Repository interface {
	GetByOwner(ctx context.Context, ownerID int64, page int32, size int32, search string) ([]MealPlan, error)
	CountByOwner(ctx context.Context, ownerID int64, search string) (int64, error)
	GetByID(ctx context.Context, id int64) (*MealPlan, error)
	Create(ctx context.Context, plan MealPlan) (*MealPlan, error)
	Update(ctx context.Context, plan MealPlan) (*MealPlan, error)
	DeleteByID(ctx context.Context, id int64) (*MealPlan, error)
	GetRecipes(ctx context.Context, planID int64, page int32, size int32, search string) ([]recipe.Recipe, error)
	GetAllRecipes(ctx context.Context, planID int64) ([]recipe.Recipe, error)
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
	GetAllRecipes(ctx context.Context, planID int64) ([]recipe.Recipe, error)
	CountRecipes(ctx context.Context, planID int64, search string) (int64, error)
	AddRecipe(ctx context.Context, planID int64, recipeID int64) (*recipe.Recipe, error)
	RemoveRecipe(ctx context.Context, planID int64, recipeID int64) (*recipe.Recipe, error)
	ShoppingList(ctx context.Context, planID int64) ([]ShoppingListItem, error)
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

func (s DefaultService) GetAllRecipes(ctx context.Context, planID int64) ([]recipe.Recipe, error) {
	return s.repo.GetAllRecipes(ctx, planID)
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

// toTasteUnit is the unit of an amount with no fixed quantity, which sorts
// after the numeric amounts in a shopping list item.
const toTasteUnit = "to taste"

// amountRank orders numeric amounts before "to taste" ones.
func amountRank(a Amount) int {
	if a.Units == toTasteUnit {
		return 1
	}
	return 0
}

func BuildShoppingList(recipes []recipe.Recipe) []ShoppingListItem {
	type IngredientAccumulator struct {
		amounts map[string]float64
		recipes map[string]struct{}
	}
	accumulator := map[string]IngredientAccumulator{}

	for _, recipe := range recipes {
		for _, ingredient := range recipe.Ingredients {
			name := strings.ToLower(strings.TrimSpace(ingredient.Ingredient.Name))
			if val, ok := accumulator[name]; ok {
				if a, ok := val.amounts[ingredient.Units.Name]; ok {
					val.amounts[ingredient.Units.Name] = a + ingredient.Quantity
				} else {
					val.amounts[ingredient.Units.Name] = ingredient.Quantity
				}
				if _, exists := val.recipes[recipe.Title]; !exists {
					val.recipes[recipe.Title] = struct{}{}
				}
				accumulator[name] = val
			} else {
				accumulator[name] = IngredientAccumulator{
					amounts: map[string]float64{
						ingredient.Units.Name: ingredient.Quantity,
					},
					recipes: map[string]struct{}{
						recipe.Title: {},
					},
				}
			}
		}
	}

	shoppingList := make([]ShoppingListItem, 0, len(accumulator))
	for ingredient, acc := range accumulator {
		amounts := make([]Amount, 0, len(acc.amounts))
		for unit, quantity := range acc.amounts {
			amounts = append(amounts, Amount{Quantity: quantity, Units: unit})
		}
		slices.SortFunc(amounts, func(a, b Amount) int {
			return cmp.Or(
				cmp.Compare(amountRank(a), amountRank(b)),
				cmp.Compare(a.Units, b.Units),
			)
		})
		shoppingList = append(shoppingList, ShoppingListItem{
			Ingredient: ingredient,
			Amounts:    amounts,
			Recipes:    slices.Sorted(maps.Keys(acc.recipes)),
		})
	}
	slices.SortFunc(shoppingList, func(a, b ShoppingListItem) int {
		return cmp.Compare(a.Ingredient, b.Ingredient)
	})
	return shoppingList
}

func (s DefaultService) ShoppingList(ctx context.Context, planID int64) ([]ShoppingListItem, error) {
	recipes, err := s.GetAllRecipes(ctx, planID)
	if err != nil {
		return nil, err
	}

	shoppingList := BuildShoppingList(recipes)
	return shoppingList, nil
}
