import {
  GetMealPlanResponse,
  GetRecipeResponse,
  ShoppingListItemResponse,
} from "../utils/api";

export const makeRecipe = (
  overrides: Partial<GetRecipeResponse> = {},
): GetRecipeResponse => ({
  id: 1,
  title: "Pancakes",
  description: "Fluffy pancakes",
  author: { id: 1, name: "Matt" },
  prepTime: 300,
  cookTime: 600,
  inactiveTime: 0,
  yieldQuantity: 8,
  yieldUnits: "pancakes",
  minServings: 2,
  maxServings: 4,
  ingredients: [],
  steps: [],
  ...overrides,
});

export const makeMealPlan = (
  overrides: Partial<GetMealPlanResponse> = {},
): GetMealPlanResponse => ({
  id: 1,
  name: "Week 1",
  notes: "Prep on Sunday",
  owner: { id: 1, name: "Matt" },
  ...overrides,
});

export const makeShoppingListItem = (
  overrides: Partial<ShoppingListItemResponse> = {},
): ShoppingListItemResponse => ({
  ingredient: "flour",
  amounts: [{ quantity: 2, units: "cups" }],
  recipes: ["Pancakes"],
  ...overrides,
});
