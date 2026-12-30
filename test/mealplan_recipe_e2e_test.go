//go:build integration

package e2e

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	stockpothttp "github.com/mthstanley/stockpot/internal/adapters/http"
)

// createRecipe creates a recipe with a single ingredient and returns its id.
func (c testClient) createRecipe(title, ingredient string) int64 {
	c.t.Helper()

	return c.createRecipeWithIngredients(title, ingredientJSON(ingredient, 1, "grams"))
}

// createRecipeWithIngredients creates a recipe with the given ingredient JSON
// objects and returns its id.
func (c testClient) createRecipeWithIngredients(title string, ingredients ...string) int64 {
	c.t.Helper()

	body := fmt.Sprintf(`{
		"title": %q,
		"yield_quantity": 1,
		"yield_units": "grams",
		"ingredients": [%s],
		"steps": []
	}`, title, strings.Join(ingredients, ","))
	status, res := c.do("POST", "/recipe", body)
	if status != 201 {
		c.t.Fatalf("expected status code 201 creating recipe, got %d: %s", status, res)
	}
	var created struct {
		Data struct {
			ID int64 `json:"id"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(res), &created); err != nil {
		c.t.Fatalf("expected no error, got %v", err)
	}
	return created.Data.ID
}

func ingredientJSON(name string, quantity float64, units string) string {
	return fmt.Sprintf(`{"ingredient": %q, "quantity": %v, "units": %q, "preparation": ""}`, name, quantity, units)
}

func (c testClient) addPlanRecipe(planID, recipeID int64) {
	c.t.Helper()

	status, res := c.do("POST", fmt.Sprintf("/mealplan/%d/recipe", planID), fmt.Sprintf(`{"recipe_id": %d}`, recipeID))
	if status != 200 {
		c.t.Fatalf("expected status code 200 adding recipe %d to plan %d, got %d: %s", recipeID, planID, status, res)
	}
}

func (c testClient) listPlanRecipes(planID int64, query string) paginatedRecipes {
	c.t.Helper()

	status, res := c.do("GET", fmt.Sprintf("/mealplan/%d/recipe%s", planID, query), "")
	if status != 200 {
		c.t.Fatalf("expected status code 200 listing plan recipes, got %d: %s", status, res)
	}
	var body paginatedRecipes
	if err := json.Unmarshal([]byte(res), &body); err != nil {
		c.t.Fatalf("expected no error, got %v", err)
	}
	return body
}

func recipeIDs(body paginatedRecipes) []int64 {
	ids := []int64{}
	for _, r := range body.Data {
		ids = append(ids, r.ID)
	}
	return ids
}

func decodeRecipeID(t *testing.T, res string) int64 {
	t.Helper()

	var body struct {
		Data struct {
			ID int64 `json:"id"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(res), &body); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	return body.Data.ID
}

func TestMealPlanRecipesAddAndRemove(t *testing.T) {
	ctx := context.Background()
	server := setupHTTPServer(ctx, t, serverConfig{disableUserSignup: false})
	joe := signUp(t, server, "joe", "joe")
	carrots := joe.createRecipe("Buttered Carrots", "carrots")
	potatoes := joe.createRecipe("Boiled Potatoes", "potatoes")
	planID := joe.createMealPlan("This week")
	path := fmt.Sprintf("/mealplan/%d/recipe", planID)

	// a new plan has no recipes
	list := joe.listPlanRecipes(planID, "")
	if diff := cmp.Diff([]int64{}, recipeIDs(list)); diff != "" {
		t.Errorf("expected no recipes in a new plan (- wanted, + got): %s", diff)
	}

	// add returns the full recipe
	status, res := joe.do("POST", path, fmt.Sprintf(`{"recipe_id": %d}`, carrots))
	if status != 200 {
		t.Fatalf("expected status code 200, got %d: %s", status, res)
	}
	assertJSON(t, `{"data": {
		"id": 1,
		"title": "Buttered Carrots",
		"description": null,
		"author": {"id": 1, "name": "joe"},
		"prep_time": null,
		"cook_time": null,
		"inactive_time": null,
		"yield_quantity": 1,
		"yield_units": "grams",
		"min_servings": null,
		"max_servings": null,
		"ingredients": [
			{"id": 1, "ingredient": "carrots", "quantity": 1, "units": "grams", "preparation": ""}
		],
		"steps": []
	}}`, res)

	// adding it again changes nothing
	joe.addPlanRecipe(planID, carrots)
	list = joe.listPlanRecipes(planID, "")
	if diff := cmp.Diff([]int64{carrots}, recipeIDs(list)); diff != "" {
		t.Errorf("expected the recipe once after adding it twice (- wanted, + got): %s", diff)
	}
	if list.Meta.Items != 1 {
		t.Errorf("expected a count of 1, got %d", list.Meta.Items)
	}

	joe.addPlanRecipe(planID, potatoes)
	list = joe.listPlanRecipes(planID, "")
	if diff := cmp.Diff([]int64{carrots, potatoes}, recipeIDs(list)); diff != "" {
		t.Errorf("expected both recipes in the order added (- wanted, + got): %s", diff)
	}

	// remove returns the removed recipe
	status, res = joe.do("DELETE", fmt.Sprintf("%s/%d", path, carrots), "")
	if status != 200 {
		t.Fatalf("expected status code 200, got %d: %s", status, res)
	}
	if id := decodeRecipeID(t, res); id != carrots {
		t.Errorf("expected the removed recipe %d in the response, got %d", carrots, id)
	}
	list = joe.listPlanRecipes(planID, "")
	if diff := cmp.Diff([]int64{potatoes}, recipeIDs(list)); diff != "" {
		t.Errorf("expected only the remaining recipe (- wanted, + got): %s", diff)
	}

	// removing a recipe that isn't in the plan is not found
	status, res = joe.do("DELETE", fmt.Sprintf("%s/%d", path, carrots), "")
	if status != 404 {
		t.Errorf("expected status code 404, got %d: %s", status, res)
	}
	assertJSON(t, fmt.Sprintf(`{"data":null,"errors":[{"error":"Entity not found","details":"meal plan recipe entity with identifier %d not found"}]}`, carrots), res)

	// the recipe itself still exists
	if status, res := joe.do("GET", fmt.Sprintf("/recipe/%d", carrots), ""); status != 200 {
		t.Errorf("expected removing from a plan to keep the recipe, got %d: %s", status, res)
	}
}

func TestMealPlanRecipesBadRequests(t *testing.T) {
	ctx := context.Background()
	server := setupHTTPServer(ctx, t, serverConfig{disableUserSignup: false})
	joe := signUp(t, server, "joe", "joe")
	planID := joe.createMealPlan("This week")
	path := fmt.Sprintf("/mealplan/%d/recipe", planID)

	tests := []struct {
		name     string
		method   string
		path     string
		body     string
		status   int
		expected string
	}{
		{
			"add missing recipe", "POST", path, `{"recipe_id": 999}`, 404,
			`{"data":null,"errors":[{"error":"Entity not found","details":"recipe entity with identifier 999 not found"}]}`,
		},
		{
			"add with invalid body", "POST", path, `{"recipe_id": "one"}`, 400,
			`{"data":null,"errors":[{"error":"Invalid JSON body field type","details":"Field 'recipe_id' expects type int64, but received string"}]}`,
		},
		{
			"remove with invalid recipe id", "DELETE", path + "/abc", "", 400,
			`{"data":null,"errors":[{"error":"Invalid path parameter","details":"failed to parse path value for path /mealplan/{id}/recipe/{recipe_id}: strconv.ParseInt: parsing \"abc\": invalid syntax"}]}`,
		},
		{
			"list for missing plan", "GET", "/mealplan/999/recipe", "", 404,
			`{"data":null,"errors":[{"error":"Entity not found","details":"meal plan entity with identifier 999 not found"}]}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			status, res := joe.do(tt.method, tt.path, tt.body)
			if status != tt.status {
				t.Errorf("expected status code %d, got %d: %s", tt.status, status, res)
			}
			assertJSON(t, tt.expected, res)
		})
	}
}

func TestMealPlanRecipesSearchAndPagination(t *testing.T) {
	ctx := context.Background()
	server := setupHTTPServer(ctx, t, serverConfig{disableUserSignup: false})
	joe := signUp(t, server, "joe", "joe")

	r1 := joe.createRecipe("Buttered Carrots", "carrots")
	r2 := joe.createRecipe("Boiled Potatoes", "potatoes")
	r3 := joe.createRecipe("Roast Chicken", "chicken")
	r4 := joe.createRecipe("Carrot Soup", "carrots")
	r5 := joe.createRecipe("Mashed Potatoes", "potatoes")
	r6 := joe.createRecipe("Carrot Cake", "carrots")

	planID := joe.createMealPlan("This week")
	// added out of id order, so the listing follows the order added
	for _, id := range []int64{r5, r1, r3, r2, r4} {
		joe.addPlanRecipe(planID, id)
	}
	// r6 is only in another plan, so it never shows up in this one
	otherPlanID := joe.createMealPlan("Next week")
	joe.addPlanRecipe(otherPlanID, r6)

	tests := []struct {
		name        string
		query       string
		expectedIDs []int64
		expected    stockpothttp.ResponseMeta
	}{
		{"defaults", "", []int64{r5, r1, r3, r2, r4}, stockpothttp.ResponseMeta{Page: 1, Size: 10, Pages: 1, Items: 5}},
		{"first page", "?page=1&size=2", []int64{r5, r1}, stockpothttp.ResponseMeta{Page: 1, Size: 2, Pages: 3, Items: 5}},
		{"middle page", "?page=2&size=2", []int64{r3, r2}, stockpothttp.ResponseMeta{Page: 2, Size: 2, Pages: 3, Items: 5}},
		{"last partial page", "?page=3&size=2", []int64{r4}, stockpothttp.ResponseMeta{Page: 3, Size: 2, Pages: 3, Items: 5}},
		{"past the end", "?page=4&size=2", []int64{}, stockpothttp.ResponseMeta{Page: 4, Size: 2, Pages: 3, Items: 5}},
		{"search", "?search=carrot", []int64{r1, r4}, stockpothttp.ResponseMeta{Page: 1, Size: 10, Pages: 1, Items: 2}},
		{"search paged", "?search=potatoes&size=1&page=2", []int64{r2}, stockpothttp.ResponseMeta{Page: 2, Size: 1, Pages: 2, Items: 2}},
		{"search with no match", "?search=fish", []int64{}, stockpothttp.ResponseMeta{Page: 1, Size: 10, Pages: 1, Items: 0}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body := joe.listPlanRecipes(planID, tt.query)
			ids := recipeIDs(body)
			if diff := cmp.Diff(tt.expectedIDs, ids); diff != "" {
				t.Errorf("recipe ids don't match expected (- wanted, + got): %s", diff)
			}
			if diff := cmp.Diff(tt.expected, body.Meta); diff != "" {
				t.Errorf("meta doesn't match expected (- wanted, + got): %s", diff)
			}
		})
	}

	// the invalid pagination checks match the recipe list
	status, res := joe.do("GET", fmt.Sprintf("/mealplan/%d/recipe?size=101", planID), "")
	if status != 400 {
		t.Errorf("expected status code 400 for an oversized page, got %d: %s", status, res)
	}
}

func TestMealPlanRecipesOtherUser(t *testing.T) {
	ctx := context.Background()
	server := setupHTTPServer(ctx, t, serverConfig{disableUserSignup: false})
	joe := signUp(t, server, "joe", "joe")
	ann := signUp(t, server, "ann", "ann")
	carrots := joe.createRecipe("Buttered Carrots", "carrots")
	planID := joe.createMealPlan("Joe's week")
	joe.addPlanRecipe(planID, carrots)
	annRecipe := ann.createRecipe("Ann's Soup", "leeks")

	notFound := fmt.Sprintf(`{"data":null,"errors":[{"error":"Entity not found","details":"meal plan entity with identifier %d not found"}]}`, planID)
	path := fmt.Sprintf("/mealplan/%d/recipe", planID)
	for _, tt := range []struct {
		name   string
		method string
		path   string
		body   string
	}{
		{"list", "GET", path, ""},
		{"add", "POST", path, fmt.Sprintf(`{"recipe_id": %d}`, annRecipe)},
		{"remove", "DELETE", fmt.Sprintf("%s/%d", path, carrots), ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			status, res := ann.do(tt.method, tt.path, tt.body)
			if status != 404 {
				t.Errorf("expected status code 404, got %d: %s", status, res)
			}
			assertJSON(t, notFound, res)
		})
	}

	// joe's plan is unchanged by ann's attempts
	list := joe.listPlanRecipes(planID, "")
	if diff := cmp.Diff([]int64{carrots}, recipeIDs(list)); diff != "" {
		t.Errorf("expected joe's plan to keep its recipes (- wanted, + got): %s", diff)
	}
}

func TestMealPlanRecipesDeletedRecipe(t *testing.T) {
	ctx := context.Background()
	server := setupHTTPServer(ctx, t, serverConfig{disableUserSignup: false})
	joe := signUp(t, server, "joe", "joe")
	carrots := joe.createRecipe("Buttered Carrots", "carrots")
	potatoes := joe.createRecipe("Boiled Potatoes", "potatoes")
	thisWeek := joe.createMealPlan("This week")
	nextWeek := joe.createMealPlan("Next week")
	for _, planID := range []int64{thisWeek, nextWeek} {
		joe.addPlanRecipe(planID, carrots)
		joe.addPlanRecipe(planID, potatoes)
	}

	if status, res := joe.do("DELETE", fmt.Sprintf("/recipe/%d", carrots), ""); status != 200 {
		t.Fatalf("expected status code 200 deleting recipe, got %d: %s", status, res)
	}

	for _, planID := range []int64{thisWeek, nextWeek} {
		list := joe.listPlanRecipes(planID, "")
		if diff := cmp.Diff([]int64{potatoes}, recipeIDs(list)); diff != "" {
			t.Errorf("expected the deleted recipe gone from plan %d (- wanted, + got): %s", planID, diff)
		}
		if list.Meta.Items != 1 {
			t.Errorf("expected plan %d's count to be 1, got %d", planID, list.Meta.Items)
		}
	}

	// deleting a plan leaves its recipes in place
	if status, res := joe.do("DELETE", fmt.Sprintf("/mealplan/%d", thisWeek), ""); status != 200 {
		t.Fatalf("expected status code 200 deleting plan, got %d: %s", status, res)
	}
	if status, res := joe.do("GET", fmt.Sprintf("/recipe/%d", potatoes), ""); status != 200 {
		t.Errorf("expected the recipe to outlive the plan, got %d: %s", status, res)
	}
	list := joe.listPlanRecipes(nextWeek, "")
	if diff := cmp.Diff([]int64{potatoes}, recipeIDs(list)); diff != "" {
		t.Errorf("expected the other plan to keep its recipe (- wanted, + got): %s", diff)
	}
}
