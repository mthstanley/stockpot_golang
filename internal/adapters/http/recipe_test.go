package http

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/mthstanley/stockpot/internal/core/recipe"
	"github.com/mthstanley/stockpot/internal/core/user"
)

func int64Ptr(v int64) *int64 { return &v }

func TestConvertToGetRecipeEmptyListsMarshalAsArrays(t *testing.T) {
	tests := []struct {
		name string
		rec  recipe.Recipe
	}{
		{name: "nil slices", rec: recipe.Recipe{}},
		{name: "empty slices", rec: recipe.Recipe{
			Ingredients: []recipe.RecipeIngredient{},
			Steps:       []recipe.Step{},
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data, err := json.Marshal(convertToGetRecipe(tt.rec))
			if err != nil {
				t.Fatalf("expected no error, got %v", err)
			}
			got := string(data)
			for _, want := range []string{`"ingredients":[]`, `"steps":[]`} {
				if !strings.Contains(got, want) {
					t.Errorf("expected JSON to contain %s, got %s", want, got)
				}
			}
		})
	}
}

func TestConvertToGetRecipePreservesLists(t *testing.T) {
	rec := recipe.Recipe{
		ID:     int64Ptr(1),
		Author: user.User{ID: int64Ptr(2), Name: "joe"},
		Ingredients: []recipe.RecipeIngredient{
			{ID: int64Ptr(10), Ingredient: recipe.Ingredient{Name: "carrots"}, Quantity: 1, Units: recipe.Unit{Name: "grams"}},
			{ID: int64Ptr(11), Ingredient: recipe.Ingredient{Name: "butter"}, Quantity: 2, Units: recipe.Unit{Name: "cups"}},
		},
		Steps: []recipe.Step{
			{ID: int64Ptr(20), Ordinal: 1, Instruction: "melt butter"},
		},
	}

	got := convertToGetRecipe(rec)

	wantIngredients := []GetRecipeIngredient{
		{ID: 10, Ingredient: "carrots", Quantity: 1, Units: "grams"},
		{ID: 11, Ingredient: "butter", Quantity: 2, Units: "cups"},
	}
	if diff := cmp.Diff(wantIngredients, got.Ingredients); diff != "" {
		t.Errorf("ingredients mismatch (- wanted, + got): %s", diff)
	}
	wantSteps := []GetStep{{ID: 20, Ordinal: 1, Instruction: "melt butter"}}
	if diff := cmp.Diff(wantSteps, got.Steps); diff != "" {
		t.Errorf("steps mismatch (- wanted, + got): %s", diff)
	}
}

func TestCreateRecipeConvertToRecipePreservesLists(t *testing.T) {
	c := CreateRecipe{
		Ingredients: []CreateRecipeIngredient{
			{Ingredient: "carrots", Quantity: 1, Units: Grams},
			{Ingredient: "butter", Quantity: 2, Units: Cups},
		},
		Steps: []CreateStep{{Ordinal: 1, Instruction: "melt butter"}},
	}

	got := c.convertToRecipe(user.User{Name: "joe"})

	if len(got.Ingredients) != 2 {
		t.Fatalf("expected 2 ingredients, got %d: %+v", len(got.Ingredients), got.Ingredients)
	}
	if got.Ingredients[0].Ingredient.Name != "carrots" || got.Ingredients[1].Ingredient.Name != "butter" {
		t.Errorf("unexpected ingredients: %+v", got.Ingredients)
	}
	if len(got.Steps) != 1 || got.Steps[0].Instruction != "melt butter" {
		t.Errorf("unexpected steps: %+v", got.Steps)
	}
}

func TestUpdateRecipeConvertToRecipePreservesLists(t *testing.T) {
	u := UpdateRecipe{
		Ingredients: []UpdateRecipeIngredient{
			{ID: int64Ptr(10), Ingredient: "carrots", Quantity: 1, Units: Grams},
			{Ingredient: "butter", Quantity: 2, Units: Cups},
		},
		Steps: []UpdateStep{{ID: int64Ptr(20), Ordinal: 1, Instruction: "melt butter"}},
	}

	got := u.convertToRecipe(1, user.User{Name: "joe"})

	if len(got.Ingredients) != 2 {
		t.Fatalf("expected 2 ingredients, got %d: %+v", len(got.Ingredients), got.Ingredients)
	}
	if got.Ingredients[0].Ingredient.Name != "carrots" || got.Ingredients[1].Ingredient.Name != "butter" {
		t.Errorf("unexpected ingredients: %+v", got.Ingredients)
	}
	if len(got.Steps) != 1 || got.Steps[0].Instruction != "melt butter" {
		t.Errorf("unexpected steps: %+v", got.Steps)
	}
}
