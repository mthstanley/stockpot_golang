import { describe, expect, it } from "vitest";
import { camelKeys, snakeKeys } from "./case";

describe("camelKeys", () => {
  it("converts nested object and array keys to camelCase", () => {
    expect(
      camelKeys({
        prep_time: 60,
        author: { display_name: "Matt" },
        ingredients: [{ ingredient_name: "salt" }],
      }),
    ).toEqual({
      prepTime: 60,
      author: { displayName: "Matt" },
      ingredients: [{ ingredientName: "salt" }],
    });
  });

  it("leaves primitives untouched", () => {
    expect(camelKeys("some_value")).toBe("some_value");
    expect(camelKeys(null)).toBeNull();
  });
});

describe("snakeKeys", () => {
  it("converts nested object and array keys to snake_case", () => {
    expect(
      snakeKeys({
        yieldQuantity: 2,
        steps: [{ stepOrdinal: 1 }],
      }),
    ).toEqual({
      yield_quantity: 2,
      steps: [{ step_ordinal: 1 }],
    });
  });

  it("round-trips with camelKeys", () => {
    const obj = { minServings: 2, maxServings: 4 };
    expect(camelKeys(snakeKeys(obj))).toEqual(obj);
  });
});
