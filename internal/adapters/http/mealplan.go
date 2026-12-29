package http

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/mthstanley/stockpot/internal/core"
	"github.com/mthstanley/stockpot/internal/core/mealplan"
	"github.com/mthstanley/stockpot/internal/core/user"
)

type GetMealPlan struct {
	ID    int64   `json:"id"`
	Name  string  `json:"name"`
	Notes *string `json:"notes"`
	Owner GetUser `json:"owner"`
}

func convertToGetMealPlan(p mealplan.MealPlan) GetMealPlan {
	var id int64 = -1
	if p.ID != nil {
		id = *p.ID
	}
	return GetMealPlan{
		ID:    id,
		Name:  p.Name,
		Notes: p.Notes,
		Owner: convertToGetUser(&p.Owner),
	}
}

// SaveMealPlan is the request body for both creating a meal plan and
// replacing an existing one.
type SaveMealPlan struct {
	Name  string  `json:"name"`
	Notes *string `json:"notes"`
}

func (s SaveMealPlan) convertToMealPlan(id *int64, owner user.User) mealplan.MealPlan {
	return mealplan.MealPlan{
		ID:    id,
		Name:  s.Name,
		Notes: s.Notes,
		Owner: owner,
	}
}

type MealPlanHandler struct {
	mealPlanService mealplan.Service
}

func NewMealPlanHandler(mealPlanService mealplan.Service) *MealPlanHandler {
	return &MealPlanHandler{mealPlanService}
}

func parseMealPlanID(r *http.Request) (int64, error) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		return 0, &PathValueParseError{Path: "/mealplan/{id}", Err: err}
	}
	return id, nil
}

// getOwnedMealPlan fetches a plan and checks that it belongs to owner. A plan
// that belongs to someone else is reported as not found, so the response
// doesn't reveal that it exists.
func (h MealPlanHandler) getOwnedMealPlan(ctx context.Context, id int64, owner user.User) (*mealplan.MealPlan, error) {
	plan, err := h.mealPlanService.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch meal plan for id %d: %w", id, err)
	}
	if !plan.Owner.Equals(owner) {
		return nil, &core.EntityNotFound{Type: mealplan.EntityType, Ident: strconv.FormatInt(id, 10)}
	}
	return plan, nil
}

func (h MealPlanHandler) HandleGetMealPlans(w http.ResponseWriter, r *http.Request) error {
	authUser, err := extractAuthUser(r)
	if err != nil {
		return fmt.Errorf("auth user is missing for handler requiring auth: %w", err)
	}

	page, size, err := parsePagination(r)
	if err != nil {
		return err
	}
	search := r.URL.Query().Get("search")
	ownerID := *authUser.ID

	count, err := h.mealPlanService.CountByOwner(r.Context(), ownerID, search)
	if err != nil {
		return fmt.Errorf("failed to get meal plan count: %w", err)
	}
	plans, err := h.mealPlanService.GetByOwner(r.Context(), ownerID, page, size, search)
	if err != nil {
		return fmt.Errorf("failed to get meal plans: %w", err)
	}

	getPlans := make([]GetMealPlan, 0, len(plans))
	for _, p := range plans {
		getPlans = append(getPlans, convertToGetMealPlan(p))
	}
	return writeJSON(
		w,
		http.StatusOK,
		APIResponse[[]GetMealPlan]{
			Data: getPlans,
			Meta: newResponseMeta(page, size, count),
		},
	)
}

func (h MealPlanHandler) HandleGetMealPlan(w http.ResponseWriter, r *http.Request) error {
	authUser, err := extractAuthUser(r)
	if err != nil {
		return fmt.Errorf("auth user is missing for handler requiring auth: %w", err)
	}

	id, err := parseMealPlanID(r)
	if err != nil {
		return err
	}

	plan, err := h.getOwnedMealPlan(r.Context(), id, authUser.User)
	if err != nil {
		return err
	}

	return writeJSON(w, http.StatusOK, APIResponse[GetMealPlan]{Data: convertToGetMealPlan(*plan)})
}

func (h MealPlanHandler) HandleCreateMealPlan(w http.ResponseWriter, r *http.Request) error {
	authUser, err := extractAuthUser(r)
	if err != nil {
		return fmt.Errorf("auth user is missing for handler requiring auth: %w", err)
	}

	var body SaveMealPlan
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		return errors.Join(ErrRequestBodyDecode, err)
	}

	created, err := h.mealPlanService.Create(r.Context(), body.convertToMealPlan(nil, authUser.User))
	if err != nil {
		return fmt.Errorf("failed to create meal plan: %w", err)
	}

	return writeJSON(w, http.StatusCreated, APIResponse[GetMealPlan]{Data: convertToGetMealPlan(*created)})
}

func (h MealPlanHandler) HandleUpdateMealPlan(w http.ResponseWriter, r *http.Request) error {
	authUser, err := extractAuthUser(r)
	if err != nil {
		return fmt.Errorf("auth user is missing for handler requiring auth: %w", err)
	}

	id, err := parseMealPlanID(r)
	if err != nil {
		return err
	}

	var body SaveMealPlan
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		return errors.Join(ErrRequestBodyDecode, err)
	}

	if _, err := h.getOwnedMealPlan(r.Context(), id, authUser.User); err != nil {
		return err
	}

	updated, err := h.mealPlanService.Update(r.Context(), body.convertToMealPlan(&id, authUser.User))
	if err != nil {
		return fmt.Errorf("failed to update meal plan: %w", err)
	}

	return writeJSON(w, http.StatusOK, APIResponse[GetMealPlan]{Data: convertToGetMealPlan(*updated)})
}

func (h MealPlanHandler) HandleDeleteMealPlan(w http.ResponseWriter, r *http.Request) error {
	authUser, err := extractAuthUser(r)
	if err != nil {
		return fmt.Errorf("auth user is missing for handler requiring auth: %w", err)
	}

	id, err := parseMealPlanID(r)
	if err != nil {
		return err
	}

	if _, err := h.getOwnedMealPlan(r.Context(), id, authUser.User); err != nil {
		return err
	}

	deleted, err := h.mealPlanService.DeleteByID(r.Context(), id)
	if err != nil {
		return fmt.Errorf("failed to delete meal plan: %w", err)
	}

	return writeJSON(w, http.StatusOK, APIResponse[GetMealPlan]{Data: convertToGetMealPlan(*deleted)})
}

// AddMealPlanRecipe is the request body for adding a recipe to a meal plan.
type AddMealPlanRecipe struct {
	RecipeID int64 `json:"recipe_id"`
}

func parseMealPlanRecipeID(r *http.Request) (int64, error) {
	id, err := strconv.ParseInt(r.PathValue("recipe_id"), 10, 64)
	if err != nil {
		return 0, &PathValueParseError{Path: "/mealplan/{id}/recipe/{recipe_id}", Err: err}
	}
	return id, nil
}

// ownedMealPlanID parses the plan id from the path and checks that the plan
// belongs to the authenticated user.
func (h MealPlanHandler) ownedMealPlanID(r *http.Request) (int64, error) {
	authUser, err := extractAuthUser(r)
	if err != nil {
		return 0, fmt.Errorf("auth user is missing for handler requiring auth: %w", err)
	}

	id, err := parseMealPlanID(r)
	if err != nil {
		return 0, err
	}

	if _, err := h.getOwnedMealPlan(r.Context(), id, authUser.User); err != nil {
		return 0, err
	}
	return id, nil
}

func (h MealPlanHandler) HandleGetMealPlanRecipes(w http.ResponseWriter, r *http.Request) error {
	planID, err := h.ownedMealPlanID(r)
	if err != nil {
		return err
	}

	page, size, err := parsePagination(r)
	if err != nil {
		return err
	}
	search := r.URL.Query().Get("search")

	count, err := h.mealPlanService.CountRecipes(r.Context(), planID, search)
	if err != nil {
		return fmt.Errorf("failed to get meal plan recipe count: %w", err)
	}
	recipes, err := h.mealPlanService.GetRecipes(r.Context(), planID, page, size, search)
	if err != nil {
		return fmt.Errorf("failed to get meal plan recipes: %w", err)
	}

	getRecipes := make([]GetRecipe, 0, len(recipes))
	for _, rec := range recipes {
		getRecipes = append(getRecipes, convertToGetRecipe(rec))
	}
	return writeJSON(
		w,
		http.StatusOK,
		APIResponse[[]GetRecipe]{
			Data: getRecipes,
			Meta: newResponseMeta(page, size, count),
		},
	)
}

func (h MealPlanHandler) HandleAddMealPlanRecipe(w http.ResponseWriter, r *http.Request) error {
	planID, err := h.ownedMealPlanID(r)
	if err != nil {
		return err
	}

	var body AddMealPlanRecipe
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		return errors.Join(ErrRequestBodyDecode, err)
	}

	added, err := h.mealPlanService.AddRecipe(r.Context(), planID, body.RecipeID)
	if err != nil {
		return fmt.Errorf("failed to add recipe to meal plan: %w", err)
	}

	return writeJSON(w, http.StatusOK, APIResponse[GetRecipe]{Data: convertToGetRecipe(*added)})
}

func (h MealPlanHandler) HandleRemoveMealPlanRecipe(w http.ResponseWriter, r *http.Request) error {
	planID, err := h.ownedMealPlanID(r)
	if err != nil {
		return err
	}

	recipeID, err := parseMealPlanRecipeID(r)
	if err != nil {
		return err
	}

	removed, err := h.mealPlanService.RemoveRecipe(r.Context(), planID, recipeID)
	if err != nil {
		return fmt.Errorf("failed to remove recipe from meal plan: %w", err)
	}

	return writeJSON(w, http.StatusOK, APIResponse[GetRecipe]{Data: convertToGetRecipe(*removed)})
}

type GetAmount struct {
	Quantity float64 `json:"quantity"`
	Units    string  `json:"units"`
}

type GetShoppingListItem struct {
	Ingredient string      `json:"ingredient"`
	Amounts    []GetAmount `json:"amounts"`
	Recipes    []string    `json:"recipes"`
}

func convertToGetShoppingListItem(item mealplan.ShoppingListItem) GetShoppingListItem {
	amounts := make([]GetAmount, 0, len(item.Amounts))
	for _, a := range item.Amounts {
		amounts = append(amounts, GetAmount{Quantity: a.Quantity, Units: a.Units})
	}
	return GetShoppingListItem{
		Ingredient: item.Ingredient,
		Amounts:    amounts,
		Recipes:    item.Recipes,
	}
}

func (h MealPlanHandler) HandleGetMealPlanShoppingList(w http.ResponseWriter, r *http.Request) error {
	planID, err := h.ownedMealPlanID(r)
	if err != nil {
		return err
	}

	list, err := h.mealPlanService.ShoppingList(r.Context(), planID)
	if err != nil {
		return fmt.Errorf("failed to get meal plan shopping list: %w", err)
	}

	items := make([]GetShoppingListItem, 0, len(list))
	for _, item := range list {
		items = append(items, convertToGetShoppingListItem(item))
	}
	return writeJSON(w, http.StatusOK, APIResponse[[]GetShoppingListItem]{Data: items})
}
