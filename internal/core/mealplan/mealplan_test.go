package mealplan

import (
	"errors"
	"testing"

	"github.com/mthstanley/stockpot/internal/core"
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
