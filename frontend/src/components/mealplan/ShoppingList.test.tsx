import { render, screen, within } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { makeShoppingListItem } from "../../test/fixtures";
import ShoppingList from "./ShoppingList";

const itemFor = (ingredient: string) =>
  screen
    .getAllByRole("listitem")
    .find((li) => li.textContent?.startsWith(`${ingredient}:`))!;

describe("ShoppingList", () => {
  it("joins several amounts of one ingredient with +", () => {
    render(
      <ShoppingList
        items={[
          makeShoppingListItem({
            ingredient: "flour",
            amounts: [
              { quantity: 3, units: "cups" },
              { quantity: 2, units: "tablespoons" },
            ],
          }),
        ]}
      />,
    );

    expect(itemFor("flour")).toHaveTextContent("flour: 3 cups + 2 tablespoons");
  });

  it("shows a to taste amount without a number", () => {
    render(
      <ShoppingList
        items={[
          makeShoppingListItem({
            ingredient: "salt",
            amounts: [
              { quantity: 1, units: "teaspoons" },
              { quantity: 0, units: "to taste" },
            ],
          }),
        ]}
      />,
    );

    expect(itemFor("salt")).toHaveTextContent("salt: 1 teaspoons + to taste");
    expect(itemFor("salt")).not.toHaveTextContent("0 to taste");
  });

  it("rounds floating point noise in summed quantities", () => {
    render(
      <ShoppingList
        items={[
          makeShoppingListItem({
            ingredient: "milk",
            amounts: [{ quantity: 0.1 + 0.2, units: "cups" }],
          }),
        ]}
      />,
    );

    expect(itemFor("milk")).toHaveTextContent("milk: 0.3 cups");
  });

  it("lists the recipes each ingredient comes from", () => {
    render(
      <ShoppingList
        items={[
          makeShoppingListItem({
            ingredient: "flour",
            recipes: ["Bread", "Pancakes"],
          }),
          makeShoppingListItem({ ingredient: "eggs", recipes: ["Pancakes"] }),
        ]}
      />,
    );

    expect(within(itemFor("flour")).getByText("Bread, Pancakes")).toBeVisible();
    expect(within(itemFor("eggs")).getByText("Pancakes")).toBeVisible();
  });

  it("says how to build a list when the plan has no ingredients", () => {
    render(<ShoppingList items={[]} />);

    expect(screen.queryByRole("list")).not.toBeInTheDocument();
    expect(
      screen.getByText("Add recipes to this plan to build a list."),
    ).toBeVisible();
  });
});
