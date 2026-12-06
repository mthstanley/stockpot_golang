//go:build integration

package e2e

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	stockpothttp "github.com/mthstanley/stockpot/internal/adapters/http"
)

type testClient struct {
	t        *testing.T
	server   *httptest.Server
	username string
}

// signUp creates a user and returns a client that sends requests as them.
func signUp(t *testing.T, server *httptest.Server, username, name string) testClient {
	t.Helper()

	body := fmt.Sprintf(`{"username": %q, "password": "secret", "name": %q}`, username, name)
	res, err := server.Client().Post(server.URL+"/user", "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	res.Body.Close()
	if res.StatusCode != 201 {
		t.Fatalf("expected status code 201 creating user, got %d", res.StatusCode)
	}
	return testClient{t: t, server: server, username: username}
}

func (c testClient) do(method, path, body string) (int, string) {
	c.t.Helper()

	var reader io.Reader
	if body != "" {
		reader = strings.NewReader(body)
	}
	req, err := http.NewRequest(method, c.server.URL+path, reader)
	if err != nil {
		c.t.Fatalf("expected no error, got %v", err)
	}
	req.Header.Set("Accept", "application/json")
	if c.username != "" {
		req.SetBasicAuth(c.username, "secret")
	}
	res, err := c.server.Client().Do(req)
	if err != nil {
		c.t.Fatalf("expected no error, got %v", err)
	}
	defer res.Body.Close()
	data, err := io.ReadAll(res.Body)
	if err != nil {
		c.t.Fatalf("expected no error, got %v", err)
	}
	return res.StatusCode, string(data)
}

func (c testClient) createRecipe(title string) {
	c.t.Helper()

	body := fmt.Sprintf(`{
		"title": %q,
		"yield_quantity": 1,
		"yield_units": "grams",
		"ingredients": [],
		"steps": []
	}`, title)
	status, res := c.do("POST", "/recipe", body)
	if status != 201 {
		c.t.Fatalf("expected status code 201 creating recipe, got %d: %s", status, res)
	}
}

func (c testClient) createMealPlan(name string, recipeIDs []int64) int64 {
	c.t.Helper()

	ids, _ := json.Marshal(recipeIDs)
	status, res := c.do("POST", "/mealplan", fmt.Sprintf(`{"name": %q, "recipe_ids": %s}`, name, ids))
	if status != 201 {
		c.t.Fatalf("expected status code 201 creating meal plan, got %d: %s", status, res)
	}
	var body struct {
		Data struct {
			ID int64 `json:"id"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(res), &body); err != nil {
		c.t.Fatalf("expected no error, got %v", err)
	}
	return body.Data.ID
}

type mealPlanSummary struct {
	ID      int64  `json:"id"`
	Name    string `json:"name"`
	Recipes []struct {
		ID int64 `json:"id"`
	} `json:"recipes"`
}

func (p mealPlanSummary) recipeIDs() []int64 {
	ids := []int64{}
	for _, r := range p.Recipes {
		ids = append(ids, r.ID)
	}
	return ids
}

func decodeMealPlan(t *testing.T, res string) mealPlanSummary {
	t.Helper()

	var body struct {
		Data mealPlanSummary `json:"data"`
	}
	if err := json.Unmarshal([]byte(res), &body); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	return body.Data
}

type paginatedMealPlans struct {
	Data []mealPlanSummary         `json:"data"`
	Meta stockpothttp.ResponseMeta `json:"meta"`
}

func (c testClient) listMealPlans(query string) paginatedMealPlans {
	c.t.Helper()

	status, res := c.do("GET", "/mealplan"+query, "")
	if status != 200 {
		c.t.Fatalf("expected status code 200 listing meal plans, got %d: %s", status, res)
	}
	var body paginatedMealPlans
	if err := json.Unmarshal([]byte(res), &body); err != nil {
		c.t.Fatalf("expected no error, got %v", err)
	}
	return body
}

func assertJSON(t *testing.T, expected, actual string) {
	t.Helper()

	diff, err := jsonEq(expected, actual)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if diff != "" {
		t.Errorf("response doesn't match expected %s", diff)
	}
}

func TestMealPlanCRUD(t *testing.T) {
	ctx := context.Background()
	server := setupHTTPServer(ctx, t, serverConfig{disableUserSignup: false})
	joe := signUp(t, server, "test", "joe")
	joe.createRecipe("Buttered Carrots")
	joe.createRecipe("Roast Chicken")
	joe.createRecipe("Green Salad")

	// create
	status, res := joe.do("POST", "/mealplan", `{
		"name": "This week",
		"notes": "shop on sunday",
		"recipe_ids": [2, 1]
	}`)
	if status != 201 {
		t.Fatalf("expected status code 201, got %d: %s", status, res)
	}
	expected := `{"data": {
		"id": 1,
		"name": "This week",
		"notes": "shop on sunday",
		"owner": {"id": 1, "name": "joe"},
		"recipes": [
			{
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
				"ingredients": [],
				"steps": []
			},
			{
				"id": 2,
				"title": "Roast Chicken",
				"description": null,
				"author": {"id": 1, "name": "joe"},
				"prep_time": null,
				"cook_time": null,
				"inactive_time": null,
				"yield_quantity": 1,
				"yield_units": "grams",
				"min_servings": null,
				"max_servings": null,
				"ingredients": [],
				"steps": []
			}
		]
	}}`
	assertJSON(t, expected, res)

	// get
	status, res = joe.do("GET", "/mealplan/1", "")
	if status != 200 {
		t.Fatalf("expected status code 200, got %d: %s", status, res)
	}
	assertJSON(t, expected, res)

	// list
	list := joe.listMealPlans("")
	if len(list.Data) != 1 || list.Data[0].ID != 1 {
		t.Fatalf("expected the one meal plan in the list, got %+v", list.Data)
	}
	if diff := cmp.Diff([]int64{1, 2}, list.Data[0].recipeIDs()); diff != "" {
		t.Errorf("listed recipe ids don't match expected (- wanted, + got): %s", diff)
	}

	// update: rename, clear notes, remove recipe 1 and add recipe 3
	status, res = joe.do("POST", "/mealplan/1", `{"name": "Next week", "notes": null, "recipe_ids": [2, 3]}`)
	if status != 200 {
		t.Fatalf("expected status code 200, got %d: %s", status, res)
	}
	var updated struct {
		Data struct {
			Name  string  `json:"name"`
			Notes *string `json:"notes"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(res), &updated); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if updated.Data.Name != "Next week" || updated.Data.Notes != nil {
		t.Errorf("expected name %q and no notes, got %q and %v", "Next week", updated.Data.Name, updated.Data.Notes)
	}
	if diff := cmp.Diff([]int64{2, 3}, decodeMealPlan(t, res).recipeIDs()); diff != "" {
		t.Errorf("updated recipe ids don't match expected (- wanted, + got): %s", diff)
	}

	// the update persisted
	_, res = joe.do("GET", "/mealplan/1", "")
	if diff := cmp.Diff([]int64{2, 3}, decodeMealPlan(t, res).recipeIDs()); diff != "" {
		t.Errorf("fetched recipe ids don't match expected (- wanted, + got): %s", diff)
	}

	// update: remove every recipe
	status, res = joe.do("POST", "/mealplan/1", `{"name": "Next week", "recipe_ids": []}`)
	if status != 200 {
		t.Fatalf("expected status code 200, got %d: %s", status, res)
	}
	if !strings.Contains(res, `"recipes":[]`) {
		t.Errorf("expected an empty recipes array, got %s", res)
	}

	// delete
	status, res = joe.do("DELETE", "/mealplan/1", "")
	if status != 200 {
		t.Fatalf("expected status code 200, got %d: %s", status, res)
	}
	if decodeMealPlan(t, res).Name != "Next week" {
		t.Errorf("expected the deleted plan in the response, got %s", res)
	}

	status, res = joe.do("GET", "/mealplan/1", "")
	if status != 404 {
		t.Errorf("expected status code 404 after delete, got %d: %s", status, res)
	}
	assertJSON(t, `{"data":null,"errors":[{"error":"Entity not found","details":"meal plan entity with identifier 1 not found"}]}`, res)

	// the recipes themselves are untouched
	status, _ = joe.do("GET", "/recipe/1", "")
	if status != 200 {
		t.Errorf("expected recipe to survive meal plan delete, got status %d", status)
	}
}

func TestMealPlanSearchAndPagination(t *testing.T) {
	ctx := context.Background()
	server := setupHTTPServer(ctx, t, serverConfig{disableUserSignup: false})
	joe := signUp(t, server, "test", "joe")

	for i := 1; i <= 5; i++ {
		joe.createMealPlan(fmt.Sprintf("Week %d", i), []int64{})
	}
	joe.createMealPlan("Holiday dinners", []int64{}) // id 6

	tests := []struct {
		name        string
		query       string
		expectedIDs []int64
		expected    stockpothttp.ResponseMeta
	}{
		// newest first
		{"defaults", "", []int64{6, 5, 4, 3, 2, 1}, stockpothttp.ResponseMeta{Page: 1, Size: 10, Pages: 1, Items: 6}},
		{"first page", "?page=1&size=4", []int64{6, 5, 4, 3}, stockpothttp.ResponseMeta{Page: 1, Size: 4, Pages: 2, Items: 6}},
		{"last partial page", "?page=2&size=4", []int64{2, 1}, stockpothttp.ResponseMeta{Page: 2, Size: 4, Pages: 2, Items: 6}},
		{"past the end", "?page=3&size=4", []int64{}, stockpothttp.ResponseMeta{Page: 3, Size: 4, Pages: 2, Items: 6}},
		{"search is case insensitive", "?search=WEEK", []int64{5, 4, 3, 2, 1}, stockpothttp.ResponseMeta{Page: 1, Size: 10, Pages: 1, Items: 5}},
		{"search matches substrings", "?search=dinner", []int64{6}, stockpothttp.ResponseMeta{Page: 1, Size: 10, Pages: 1, Items: 1}},
		{"search with paging", "?search=week&page=2&size=2", []int64{3, 2}, stockpothttp.ResponseMeta{Page: 2, Size: 2, Pages: 3, Items: 5}},
		{"search with no matches", "?search=breakfast", []int64{}, stockpothttp.ResponseMeta{Page: 1, Size: 10, Pages: 1, Items: 0}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body := joe.listMealPlans(tt.query)

			ids := []int64{}
			for _, p := range body.Data {
				ids = append(ids, p.ID)
			}
			if diff := cmp.Diff(tt.expectedIDs, ids); diff != "" {
				t.Errorf("meal plan ids don't match expected (- wanted, + got): %s", diff)
			}
			if diff := cmp.Diff(tt.expected, body.Meta); diff != "" {
				t.Errorf("meta doesn't match expected (- wanted, + got): %s", diff)
			}
		})
	}

	status, res := joe.do("GET", "/mealplan?size=0", "")
	if status != 400 {
		t.Errorf("expected status code 400 for invalid size, got %d: %s", status, res)
	}
}

func TestMealPlanOtherUser(t *testing.T) {
	ctx := context.Background()
	server := setupHTTPServer(ctx, t, serverConfig{disableUserSignup: false})
	joe := signUp(t, server, "joe", "joe")
	ann := signUp(t, server, "ann", "ann")
	joe.createRecipe("Buttered Carrots")
	planID := joe.createMealPlan("Joe's week", []int64{1})
	ann.createMealPlan("Ann's week", []int64{1})

	notFound := `{"data":null,"errors":[{"error":"Entity not found","details":"meal plan entity with identifier 1 not found"}]}`
	path := fmt.Sprintf("/mealplan/%d", planID)
	for _, tt := range []struct {
		method string
		body   string
	}{
		{"GET", ""},
		{"POST", `{"name": "Ann's now", "recipe_ids": []}`},
		{"DELETE", ""},
	} {
		t.Run(tt.method, func(t *testing.T) {
			status, res := ann.do(tt.method, path, tt.body)
			if status != 404 {
				t.Errorf("expected status code 404, got %d: %s", status, res)
			}
			assertJSON(t, notFound, res)
		})
	}

	// ann's list and count only include her own plan
	list := ann.listMealPlans("")
	if len(list.Data) != 1 || list.Data[0].Name != "Ann's week" {
		t.Errorf("expected only ann's plan in her list, got %+v", list.Data)
	}
	if list.Meta.Items != 1 {
		t.Errorf("expected ann's count to be 1, got %d", list.Meta.Items)
	}

	// joe's plan is unchanged by ann's attempts
	status, res := joe.do("GET", path, "")
	if status != 200 {
		t.Fatalf("expected status code 200, got %d: %s", status, res)
	}
	plan := decodeMealPlan(t, res)
	if plan.Name != "Joe's week" {
		t.Errorf("expected joe's plan to keep its name, got %q", plan.Name)
	}
	if diff := cmp.Diff([]int64{1}, plan.recipeIDs()); diff != "" {
		t.Errorf("recipe ids don't match expected (- wanted, + got): %s", diff)
	}
}

func TestMealPlanRequiresAuth(t *testing.T) {
	ctx := context.Background()
	server := setupHTTPServer(ctx, t, serverConfig{disableUserSignup: false})
	anon := testClient{t: t, server: server}

	for _, tt := range []struct {
		method string
		path   string
	}{
		{"GET", "/mealplan"},
		{"POST", "/mealplan"},
		{"GET", "/mealplan/1"},
		{"POST", "/mealplan/1"},
		{"DELETE", "/mealplan/1"},
	} {
		t.Run(tt.method+" "+tt.path, func(t *testing.T) {
			status, res := anon.do(tt.method, tt.path, "")
			if status != 401 {
				t.Errorf("expected status code 401, got %d: %s", status, res)
			}
		})
	}
}

func TestMealPlanDeletedRecipeIsRemoved(t *testing.T) {
	ctx := context.Background()
	server := setupHTTPServer(ctx, t, serverConfig{disableUserSignup: false})
	joe := signUp(t, server, "test", "joe")
	joe.createRecipe("Buttered Carrots")
	joe.createRecipe("Roast Chicken")
	first := joe.createMealPlan("Week 1", []int64{1, 2})
	second := joe.createMealPlan("Week 2", []int64{1})

	status, res := joe.do("DELETE", "/recipe/1", "")
	if status != 200 {
		t.Fatalf("expected status code 200 deleting recipe, got %d: %s", status, res)
	}

	for planID, expected := range map[int64][]int64{first: {2}, second: {}} {
		status, res := joe.do("GET", fmt.Sprintf("/mealplan/%d", planID), "")
		if status != 200 {
			t.Fatalf("expected status code 200, got %d: %s", status, res)
		}
		if diff := cmp.Diff(expected, decodeMealPlan(t, res).recipeIDs()); diff != "" {
			t.Errorf("plan %d recipe ids don't match expected (- wanted, + got): %s", planID, diff)
		}
	}
}
