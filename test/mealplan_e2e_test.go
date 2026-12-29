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

func (c testClient) createMealPlan(name string) int64 {
	c.t.Helper()

	status, res := c.do("POST", "/mealplan", fmt.Sprintf(`{"name": %q}`, name))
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
	ID   int64  `json:"id"`
	Name string `json:"name"`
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

	// create
	status, res := joe.do("POST", "/mealplan", `{
		"name": "This week",
		"notes": "shop on sunday"
	}`)
	if status != 201 {
		t.Fatalf("expected status code 201, got %d: %s", status, res)
	}
	expected := `{"data": {
		"id": 1,
		"name": "This week",
		"notes": "shop on sunday",
		"owner": {"id": 1, "name": "joe"}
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

	// update: rename and clear notes
	status, res = joe.do("POST", "/mealplan/1", `{"name": "Next week", "notes": null}`)
	if status != 200 {
		t.Fatalf("expected status code 200, got %d: %s", status, res)
	}
	updated := `{"data": {
		"id": 1,
		"name": "Next week",
		"notes": null,
		"owner": {"id": 1, "name": "joe"}
	}}`
	assertJSON(t, updated, res)

	// the update persisted
	_, res = joe.do("GET", "/mealplan/1", "")
	assertJSON(t, updated, res)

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
}

func TestMealPlanSearchAndPagination(t *testing.T) {
	ctx := context.Background()
	server := setupHTTPServer(ctx, t, serverConfig{disableUserSignup: false})
	joe := signUp(t, server, "test", "joe")

	for i := 1; i <= 5; i++ {
		joe.createMealPlan(fmt.Sprintf("Week %d", i))
	}
	joe.createMealPlan("Holiday dinners") // id 6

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
	planID := joe.createMealPlan("Joe's week")
	ann.createMealPlan("Ann's week")

	notFound := `{"data":null,"errors":[{"error":"Entity not found","details":"meal plan entity with identifier 1 not found"}]}`
	path := fmt.Sprintf("/mealplan/%d", planID)
	for _, tt := range []struct {
		method string
		body   string
	}{
		{"GET", ""},
		{"POST", `{"name": "Ann's now"}`},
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
}

func TestMealPlanNameRequired(t *testing.T) {
	ctx := context.Background()
	server := setupHTTPServer(ctx, t, serverConfig{disableUserSignup: false})
	joe := signUp(t, server, "test", "joe")
	planID := joe.createMealPlan("This week")
	path := fmt.Sprintf("/mealplan/%d", planID)

	invalid := `{"data":null,"errors":[{"error":"Invalid entity","details":"invalid meal plan: name must not be empty"}]}`
	for _, tt := range []struct {
		name   string
		method string
		path   string
		body   string
	}{
		{"create without name", "POST", "/mealplan", `{"notes": "shop on sunday"}`},
		{"create with empty name", "POST", "/mealplan", `{"name": ""}`},
		{"create with blank name", "POST", "/mealplan", `{"name": "   "}`},
		{"update with empty name", "POST", path, `{"name": ""}`},
		{"update with blank name", "POST", path, `{"name": " \t "}`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			status, res := joe.do(tt.method, tt.path, tt.body)
			if status != 400 {
				t.Errorf("expected status code 400, got %d: %s", status, res)
			}
			assertJSON(t, invalid, res)
		})
	}

	// nothing was created and the plan kept its name
	list := joe.listMealPlans("")
	if len(list.Data) != 1 || list.Data[0].Name != "This week" {
		t.Errorf("expected only the original plan, unchanged, got %+v", list.Data)
	}
}

func TestMealPlanNameUniquePerOwner(t *testing.T) {
	ctx := context.Background()
	server := setupHTTPServer(ctx, t, serverConfig{disableUserSignup: false})
	joe := signUp(t, server, "joe", "joe")
	ann := signUp(t, server, "ann", "ann")
	joe.createMealPlan("This week")
	nextWeek := joe.createMealPlan("Next week")

	conflict := `{"data":null,"errors":[{"error":"Entity conflict","details":"meal plan with name \"This week\" already exists"}]}`

	// joe can't create a second plan with the same name
	status, res := joe.do("POST", "/mealplan", `{"name": "This week"}`)
	if status != 409 {
		t.Errorf("expected status code 409, got %d: %s", status, res)
	}
	assertJSON(t, conflict, res)

	// or rename another plan to it
	path := fmt.Sprintf("/mealplan/%d", nextWeek)
	status, res = joe.do("POST", path, `{"name": "This week"}`)
	if status != 409 {
		t.Errorf("expected status code 409, got %d: %s", status, res)
	}
	assertJSON(t, conflict, res)

	// saving a plan under its own name is fine
	status, res = joe.do("POST", path, `{"name": "Next week", "notes": "busy"}`)
	if status != 200 {
		t.Errorf("expected status code 200, got %d: %s", status, res)
	}

	// another user can use the same name
	ann.createMealPlan("This week")

	list := joe.listMealPlans("")
	if list.Meta.Items != 2 {
		t.Errorf("expected joe to still have 2 plans, got %d", list.Meta.Items)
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
		{"GET", "/mealplan/1/shopping-list"},
	} {
		t.Run(tt.method+" "+tt.path, func(t *testing.T) {
			status, res := anon.do(tt.method, tt.path, "")
			if status != 401 {
				t.Errorf("expected status code 401, got %d: %s", status, res)
			}
		})
	}
}
