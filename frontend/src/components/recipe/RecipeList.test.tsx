import { render, screen } from "@testing-library/react";
import { ReactElement } from "react";
import { MemoryRouter } from "react-router";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { makeRecipe } from "../../test/fixtures";
import { apiClient } from "../../utils/api";
import RecipeList from "./RecipeList";

vi.mock("../../utils/api", () => ({
  apiClient: { getRecipes: vi.fn() },
}));

const getRecipes = vi.mocked(apiClient.getRecipes);

const renderAt = (path: string, list: ReactElement = <RecipeList />) =>
  render(<MemoryRouter initialEntries={[path]}>{list}</MemoryRouter>);

describe("RecipeList", () => {
  beforeEach(() => {
    getRecipes.mockReset();
  });

  it("renders recipes and pagination summary", async () => {
    getRecipes.mockResolvedValue({
      data: [
        makeRecipe({ id: 1, title: "Pancakes" }),
        makeRecipe({ id: 2, title: "Waffles" }),
      ],
      meta: { page: 1, size: 10, pages: 1, items: 2 },
    });

    renderAt("/recipes");

    expect(await screen.findByText("Pancakes")).toBeInTheDocument();
    expect(screen.getByText("Waffles")).toBeInTheDocument();
    expect(screen.getByText("1 - 2")).toBeInTheDocument();
    expect(getRecipes).toHaveBeenCalledWith({
      page: 1,
      size: 10,
      search: null,
    });
  });

  it("passes page, size and search from the query string", async () => {
    getRecipes.mockResolvedValue({
      data: [],
      meta: { page: 2, size: 5, pages: 3, items: 12 },
    });

    renderAt("/recipes?page=2&size=5&search=soup");

    expect(await screen.findByText("6 - 10")).toBeInTheDocument();
    expect(getRecipes).toHaveBeenCalledWith({
      page: 2,
      size: 5,
      search: "soup",
    });
  });

  it("redirects to the last page when the requested page is past the end", async () => {
    getRecipes
      .mockResolvedValueOnce({
        data: [],
        meta: { page: 9, size: 10, pages: 3, items: 25 },
      })
      .mockResolvedValueOnce({
        data: [makeRecipe({ title: "Last page recipe" })],
        meta: { page: 3, size: 10, pages: 3, items: 25 },
      });

    renderAt("/recipes?page=9");

    expect(await screen.findByText("Last page recipe")).toBeInTheDocument();
    expect(getRecipes).toHaveBeenLastCalledWith({
      page: 3,
      size: 10,
      search: null,
    });
  });

  it("loads recipes with a custom fetch function", async () => {
    const fetchRecipes = vi.fn().mockResolvedValue({
      data: [makeRecipe({ title: "Plan recipe" })],
      meta: { page: 1, size: 10, pages: 1, items: 1 },
    });

    renderAt(
      "/mealplans/1?search=soup",
      <RecipeList fetchRecipes={fetchRecipes} />,
    );

    expect(await screen.findByText("Plan recipe")).toBeInTheDocument();
    expect(fetchRecipes).toHaveBeenCalledWith({
      page: 1,
      size: 10,
      search: "soup",
    });
    expect(getRecipes).not.toHaveBeenCalled();
  });

  it("renders actions on each recipe card", async () => {
    getRecipes.mockResolvedValue({
      data: [
        makeRecipe({ id: 1, title: "Pancakes" }),
        makeRecipe({ id: 2, title: "Waffles" }),
      ],
      meta: { page: 1, size: 10, pages: 1, items: 2 },
    });

    renderAt(
      "/recipes",
      <RecipeList
        renderActions={(recipe) => (
          <button type="button">Remove {recipe.title}</button>
        )}
      />,
    );

    expect(
      await screen.findByRole("button", { name: "Remove Pancakes" }),
    ).toBeInTheDocument();
    expect(
      screen.getByRole("button", { name: "Remove Waffles" }),
    ).toBeInTheDocument();
  });

  it("fetches again when the refresh key changes", async () => {
    getRecipes
      .mockResolvedValueOnce({
        data: [makeRecipe({ id: 1, title: "Pancakes" })],
        meta: { page: 1, size: 10, pages: 1, items: 1 },
      })
      .mockResolvedValueOnce({
        data: [
          makeRecipe({ id: 1, title: "Pancakes" }),
          makeRecipe({ id: 2, title: "Waffles" }),
        ],
        meta: { page: 1, size: 10, pages: 1, items: 2 },
      });

    const { rerender } = renderAt("/recipes", <RecipeList refreshKey={0} />);
    expect(await screen.findByText("Pancakes")).toBeInTheDocument();

    rerender(
      <MemoryRouter initialEntries={["/recipes"]}>
        <RecipeList refreshKey={1} />
      </MemoryRouter>,
    );

    expect(await screen.findByText("Waffles")).toBeInTheDocument();
    expect(getRecipes).toHaveBeenCalledTimes(2);
  });
});
