package mealplan

import (
	"errors"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/mthstanley/stockpot/internal/core"
	"github.com/mthstanley/stockpot/internal/core/recipe"
)

func TestMealPlanValidate(t *testing.T) {
	tests := []struct {
		name    string
		plan    MealPlan
		invalid bool
	}{
		{"valid name", MealPlan{Name: "This week"}, false},
		{"name with surrounding spaces", MealPlan{Name: "  This week  "}, false},
		{"empty name", MealPlan{Name: ""}, true},
		{"blank name", MealPlan{Name: " \t\n"}, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.plan.Validate()
			if !tt.invalid {
				if err != nil {
					t.Errorf("expected no error, got %v", err)
				}
				return
			}
			invalid, ok := errors.AsType[*core.InvalidEntity](err)
			if !ok {
				t.Fatalf("expected *core.InvalidEntity, got %v", err)
			}
			if invalid.Type != EntityType || invalid.Field != "name" {
				t.Errorf("expected an invalid meal plan name, got %+v", invalid)
			}
		})
	}
}

func TestBuildShoppingList(t *testing.T) {
	tests := []struct {
		name    string
		recipes []recipe.Recipe
		want    []ShoppingListItem
	}{
		{
			"same unit across recipes",
			[]recipe.Recipe{
				rec("carrots", ing("carrot", 10, "grams")),
				rec("potato", ing("carrot", 10, "grams")),
			},
			[]ShoppingListItem{
				{
					Ingredient: "carrot",
					Amounts:    []Amount{{Units: "grams", Quantity: 20}},
					Recipes:    []string{"carrots", "potato"},
				},
			},
		},
		{
			"different unit across recipes",
			[]recipe.Recipe{
				rec("carrots", ing("carrot", 10, "grams")),
				rec("potato", ing("carrot", 10, "cups")),
			},
			[]ShoppingListItem{
				{
					Ingredient: "carrot",
					Amounts:    []Amount{{Units: "cups", Quantity: 10}, {Units: "grams", Quantity: 10}},
					Recipes:    []string{"carrots", "potato"},
				},
			},
		},
		{
			"case and whitespace normalisation",
			[]recipe.Recipe{
				rec("bread", ing("Flour ", 2, "cups")),
				rec("cake", ing("  flour", 1, "cups")),
				rec("pancakes", ing("FLOUR", 1, "cups")),
			},
			[]ShoppingListItem{
				{
					Ingredient: "flour",
					Amounts:    []Amount{{Units: "cups", Quantity: 4}},
					Recipes:    []string{"bread", "cake", "pancakes"},
				},
			},
		},
		{
			"to taste sorts after numeric amounts",
			[]recipe.Recipe{
				rec("salad", ing("pepper", 0, "to taste")),
				rec("stew", ing("pepper", 2, "whole")),
			},
			[]ShoppingListItem{
				{
					Ingredient: "pepper",
					Amounts:    []Amount{{Units: "whole", Quantity: 2}, {Units: "to taste", Quantity: 0}},
					Recipes:    []string{"salad", "stew"},
				},
			},
		},
		{
			"recipe attribution",
			[]recipe.Recipe{
				rec("stew", ing("salt", 1, "teaspoons"), ing("salt", 0, "to taste"), ing("carrot", 2, "whole")),
				rec("salad", ing("carrot", 1, "whole")),
			},
			[]ShoppingListItem{
				{
					Ingredient: "carrot",
					Amounts:    []Amount{{Units: "whole", Quantity: 3}},
					Recipes:    []string{"salad", "stew"},
				},
				{
					Ingredient: "salt",
					Amounts:    []Amount{{Units: "teaspoons", Quantity: 1}, {Units: "to taste", Quantity: 0}},
					Recipes:    []string{"stew"},
				},
			},
		},
		{
			"sorting",
			[]recipe.Recipe{
				rec("soup", ing("onion", 1, "whole"), ing("butter", 2, "tablespoons")),
				rec("roux", ing("butter", 50, "grams"), ing("milk", 1, "cups")),
			},
			[]ShoppingListItem{
				{
					Ingredient: "butter",
					Amounts:    []Amount{{Units: "grams", Quantity: 50}, {Units: "tablespoons", Quantity: 2}},
					Recipes:    []string{"roux", "soup"},
				},
				{
					Ingredient: "milk",
					Amounts:    []Amount{{Units: "cups", Quantity: 1}},
					Recipes:    []string{"roux"},
				},
				{
					Ingredient: "onion",
					Amounts:    []Amount{{Units: "whole", Quantity: 1}},
					Recipes:    []string{"soup"},
				},
			},
		},
		{
			"empty input",
			nil,
			[]ShoppingListItem{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := BuildShoppingList(tt.recipes)

			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func ing(name string, qty float64, units string) recipe.RecipeIngredient {
	return recipe.RecipeIngredient{
		Ingredient: recipe.Ingredient{Name: name},
		Units:      recipe.Unit{Name: units},
		Quantity:   qty,
	}
}

func rec(title string, ingredients ...recipe.RecipeIngredient) recipe.Recipe {
	return recipe.Recipe{Title: title, Ingredients: ingredients}
}
