import { render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, describe, expect, it, vi } from "vitest";
import { makeShoppingListItem } from "../../test/fixtures";
import ShoppingList from "./ShoppingList";

const itemFor = (ingredient: string) =>
  screen
    .getAllByRole("listitem")
    .find((li) => li.textContent?.startsWith(`${ingredient}:`))!;

describe("ShoppingList", () => {
  afterEach(() => {
    vi.restoreAllMocks();
  });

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

  it("copies one line per ingredient without the recipes", async () => {
    const user = userEvent.setup();
    render(
      <ShoppingList
        items={[
          makeShoppingListItem({
            ingredient: "flour",
            amounts: [
              { quantity: 3, units: "cups" },
              { quantity: 2, units: "tablespoons" },
            ],
            recipes: ["Bread", "Pancakes"],
          }),
          makeShoppingListItem({
            ingredient: "salt",
            amounts: [{ quantity: 0, units: "to taste" }],
            recipes: ["Pancakes"],
          }),
        ]}
      />,
    );

    await user.click(screen.getByRole("button", { name: "Copy to clipboard" }));

    expect(await navigator.clipboard.readText()).toBe(
      "flour: 3 cups + 2 tablespoons\nsalt: to taste",
    );
    expect(screen.getByRole("status")).toHaveTextContent("Copied!");
  });

  it("says so when the list can't be copied", async () => {
    const user = userEvent.setup();
    vi.spyOn(console, "error").mockImplementation(() => {});
    render(<ShoppingList items={[makeShoppingListItem()]} />);
    vi.spyOn(navigator.clipboard, "writeText").mockRejectedValue(
      new Error("denied"),
    );

    await user.click(screen.getByRole("button", { name: "Copy to clipboard" }));

    expect(screen.getByRole("status")).toHaveTextContent(
      "Couldn't copy the list.",
    );
  });

  it("says how to build a list when the plan has no ingredients", () => {
    render(<ShoppingList items={[]} />);

    expect(
      screen.queryByRole("button", { name: "Copy to clipboard" }),
    ).not.toBeInTheDocument();
    expect(screen.queryByRole("list")).not.toBeInTheDocument();
    expect(
      screen.getByText("Add recipes to this plan to build a list."),
    ).toBeVisible();
  });
});
