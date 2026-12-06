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
	"github.com/mthstanley/stockpot/internal/core/recipe"
	"github.com/mthstanley/stockpot/internal/core/user"
)

type GetMealPlan struct {
	ID      int64       `json:"id"`
	Name    string      `json:"name"`
	Notes   *string     `json:"notes"`
	Owner   GetUser     `json:"owner"`
	Recipes []GetRecipe `json:"recipes"`
}

func convertToGetMealPlan(p mealplan.MealPlan) GetMealPlan {
	var id int64 = -1
	if p.ID != nil {
		id = *p.ID
	}
	recipes := make([]GetRecipe, 0, len(p.Recipes))
	for _, r := range p.Recipes {
		recipes = append(recipes, convertToGetRecipe(r))
	}
	return GetMealPlan{
		ID:      id,
		Name:    p.Name,
		Notes:   p.Notes,
		Owner:   convertToGetUser(&p.Owner),
		Recipes: recipes,
	}
}

// SaveMealPlan is the request body for both creating a meal plan and
// replacing an existing one.
type SaveMealPlan struct {
	Name      string  `json:"name"`
	Notes     *string `json:"notes"`
	RecipeIDs []int64 `json:"recipe_ids"`
}

func (s SaveMealPlan) convertToMealPlan(id *int64, owner user.User) mealplan.MealPlan {
	recipes := make([]recipe.Recipe, 0, len(s.RecipeIDs))
	for _, rid := range s.RecipeIDs {
		recipes = append(recipes, recipe.Recipe{ID: &rid})
	}
	return mealplan.MealPlan{
		ID:      id,
		Name:    s.Name,
		Notes:   s.Notes,
		Owner:   owner,
		Recipes: recipes,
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
