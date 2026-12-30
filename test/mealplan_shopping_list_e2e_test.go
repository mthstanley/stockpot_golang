//go:build integration

package e2e

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"

	"github.com/google/go-cmp/cmp"
	stockpothttp "github.com/mthstanley/stockpot/internal/adapters/http"
)

func (c testClient) shoppingList(planID int64) (int, string) {
	c.t.Helper()

	return c.do("GET", fmt.Sprintf("/mealplan/%d/shopping-list", planID), "")
}

func TestMealPlanShoppingList(t *testing.T) {
	ctx := context.Background()
	server := setupHTTPServer(ctx, t, serverConfig{disableUserSignup: false})
	joe := signUp(t, server, "joe", "joe")
	planID := joe.createMealPlan("This week")

	// an empty plan has an empty list
	status, res := joe.shoppingList(planID)
	if status != 200 {
		t.Fatalf("expected status code 200, got %d: %s", status, res)
	}
	assertJSON(t, `{"data": []}`, res)

	bread := joe.createRecipeWithIngredients("Bread",
		ingredientJSON("flour", 2, "cups"),
		ingredientJSON("salt", 1, "teaspoons"),
	)
	pancakes := joe.createRecipeWithIngredients("Pancakes",
		ingredientJSON("Flour ", 1, "cups"),
		ingredientJSON("flour", 2, "tablespoons"),
		ingredientJSON("milk", 1, "cups"),
		ingredientJSON("salt", 0, "to taste"),
	)
	// a recipe outside the plan adds nothing
	joe.createRecipeWithIngredients("Cake", ingredientJSON("flour", 5, "cups"))
	joe.addPlanRecipe(planID, pancakes)
	joe.addPlanRecipe(planID, bread)

	status, res = joe.shoppingList(planID)
	if status != 200 {
		t.Fatalf("expected status code 200, got %d: %s", status, res)
	}
	assertJSON(t, `{"data": [
		{
			"ingredient": "flour",
			"amounts": [{"quantity": 3, "units": "cups"}, {"quantity": 2, "units": "tablespoons"}],
			"recipes": ["Bread", "Pancakes"]
		},
		{
			"ingredient": "milk",
			"amounts": [{"quantity": 1, "units": "cups"}],
			"recipes": ["Pancakes"]
		},
		{
			"ingredient": "salt",
			"amounts": [{"quantity": 1, "units": "teaspoons"}, {"quantity": 0, "units": "to taste"}],
			"recipes": ["Bread", "Pancakes"]
		}
	]}`, res)
}

func TestMealPlanShoppingListIncludesEveryRecipe(t *testing.T) {
	ctx := context.Background()
	server := setupHTTPServer(ctx, t, serverConfig{disableUserSignup: false})
	joe := signUp(t, server, "joe", "joe")
	planID := joe.createMealPlan("This week")

	// more recipes than the default page of 10
	const count = 12
	titles := make([]string, 0, count)
	for i := 1; i <= count; i++ {
		title := fmt.Sprintf("Carrots %02d", i)
		titles = append(titles, title)
		joe.addPlanRecipe(planID, joe.createRecipe(title, "carrots"))
	}
	if list := joe.listPlanRecipes(planID, ""); len(list.Data) >= count {
		t.Fatalf("expected the plan to span more than one page, got %d recipes on the first", len(list.Data))
	}

	status, res := joe.shoppingList(planID)
	if status != 200 {
		t.Fatalf("expected status code 200, got %d: %s", status, res)
	}
	var body stockpothttp.APIResponse[[]stockpothttp.GetShoppingListItem]
	if err := json.Unmarshal([]byte(res), &body); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	want := []stockpothttp.GetShoppingListItem{
		{
			Ingredient: "carrots",
			Amounts:    []stockpothttp.GetAmount{{Quantity: count, Units: "grams"}},
			Recipes:    titles,
		},
	}
	if diff := cmp.Diff(want, body.Data); diff != "" {
		t.Errorf("expected every recipe in the list (- wanted, + got): %s", diff)
	}
}

func TestMealPlanShoppingListOtherUser(t *testing.T) {
	ctx := context.Background()
	server := setupHTTPServer(ctx, t, serverConfig{disableUserSignup: false})
	joe := signUp(t, server, "joe", "joe")
	ann := signUp(t, server, "ann", "ann")
	planID := joe.createMealPlan("Joe's week")
	joe.addPlanRecipe(planID, joe.createRecipe("Buttered Carrots", "carrots"))

	status, res := ann.shoppingList(planID)
	if status != 404 {
		t.Errorf("expected status code 404, got %d: %s", status, res)
	}
	assertJSON(t, fmt.Sprintf(`{"data":null,"errors":[{"error":"Entity not found","details":"meal plan entity with identifier %d not found"}]}`, planID), res)
}
