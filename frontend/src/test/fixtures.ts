import { GetRecipeResponse } from "../utils/api";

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
