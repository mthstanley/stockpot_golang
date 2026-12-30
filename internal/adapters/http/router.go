package http

import (
	"net/http"

	"github.com/mthstanley/stockpot/internal/core/auth"
	"github.com/mthstanley/stockpot/internal/core/mealplan"
	"github.com/mthstanley/stockpot/internal/core/recipe"
	user "github.com/mthstanley/stockpot/internal/core/user"
	"github.com/rs/cors"
)

type HandlerFuncWithError = func(w http.ResponseWriter, r *http.Request) error

func NewRouter(userService user.Service, authService auth.Service, recipeService recipe.Service, mealPlanService mealplan.Service, apiDomain string, disableUserSignup bool) *http.Handler {
	userHandler := NewUserHandler(userService, authService)
	validateAuth := ValidateAuth(authService)
	recipeHandler := NewRecipeHandler(recipeService)
	mealPlanHandler := NewMealPlanHandler(mealPlanService)

	mux := http.NewServeMux()

	mux.Handle("GET /user/{id}", HandleErrors(userHandler.HandleGetUser))
	if !disableUserSignup {
		mux.Handle("POST /user", HandleErrors(userHandler.HandleCreateUser))
	}
	mux.Handle("GET /user/auth", validateAuth(HandleErrors(userHandler.HandleGetAuthUser)))
	mux.Handle("POST /user/token", validateAuth(HandleErrors(userHandler.HandleGetToken)))

	mux.Handle("GET /recipe", HandleErrors(recipeHandler.HandleGetRecipes))
	mux.Handle("GET /recipe/unit", HandleErrors(recipeHandler.HandleGetUnits))
	mux.Handle("POST /recipe", validateAuth(HandleErrors(recipeHandler.HandleCreateRecipe)))
	mux.Handle("GET /recipe/{id}", HandleErrors(recipeHandler.HandleGetRecipe))
	mux.Handle("POST /recipe/{id}", validateAuth(HandleErrors(recipeHandler.HandleUpdateRecipe)))
	mux.Handle("DELETE /recipe/{id}", validateAuth(HandleErrors(recipeHandler.HandleDeleteRecipe)))

	mux.Handle("GET /mealplan", validateAuth(HandleErrors(mealPlanHandler.HandleGetMealPlans)))
	mux.Handle("POST /mealplan", validateAuth(HandleErrors(mealPlanHandler.HandleCreateMealPlan)))
	mux.Handle("GET /mealplan/{id}", validateAuth(HandleErrors(mealPlanHandler.HandleGetMealPlan)))
	mux.Handle("POST /mealplan/{id}", validateAuth(HandleErrors(mealPlanHandler.HandleUpdateMealPlan)))
	mux.Handle("DELETE /mealplan/{id}", validateAuth(HandleErrors(mealPlanHandler.HandleDeleteMealPlan)))
	mux.Handle("GET /mealplan/{id}/recipe", validateAuth(HandleErrors(mealPlanHandler.HandleGetMealPlanRecipes)))
	mux.Handle("POST /mealplan/{id}/recipe", validateAuth(HandleErrors(mealPlanHandler.HandleAddMealPlanRecipe)))
	mux.Handle("DELETE /mealplan/{id}/recipe/{recipe_id}", validateAuth(HandleErrors(mealPlanHandler.HandleRemoveMealPlanRecipe)))
	mux.Handle("GET /mealplan/{id}/shopping-list", validateAuth(HandleErrors(mealPlanHandler.HandleGetMealPlanShoppingList)))

	c := cors.New(cors.Options{
		AllowedOrigins:   []string{apiDomain},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Authorization", "Content-Type"},
		AllowCredentials: true,
		Debug:            false,
	})
	router := c.Handler(mux)

	return &router
}
