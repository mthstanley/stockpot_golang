import { render, screen } from "@testing-library/react";
import { MemoryRouter } from "react-router";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { makeRecipe } from "../../test/fixtures";
import { apiClient } from "../../utils/api";
import RecipeList from "./RecipeList";

vi.mock("../../utils/api", () => ({
  apiClient: { getRecipes: vi.fn() },
}));

const getRecipes = vi.mocked(apiClient.getRecipes);

const renderAt = (path: string) =>
  render(
    <MemoryRouter initialEntries={[path]}>
      <RecipeList />
    </MemoryRouter>,
  );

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
});
