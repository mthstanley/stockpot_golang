import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { MemoryRouter } from "react-router";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { apiClient } from "../../utils/api";
import MealPlansPage from "./MealPlansPage";

vi.mock("../../utils/api", () => ({
  apiClient: { getMealPlans: vi.fn() },
}));

const getMealPlans = vi.mocked(apiClient.getMealPlans);

const renderAt = (path: string) =>
  render(
    <MemoryRouter initialEntries={[path]}>
      <MealPlansPage />
    </MemoryRouter>,
  );

const searchBox = () =>
  screen.getByRole("searchbox", { name: "Search meal plans" });

describe("MealPlansPage search", () => {
  beforeEach(() => {
    getMealPlans.mockReset();
    getMealPlans.mockResolvedValue({
      data: [],
      meta: { page: 1, size: 10, pages: 0, items: 0 },
    });
  });

  it("searches from the first page and keeps the page size", async () => {
    const user = userEvent.setup();
    renderAt("/mealplans?page=3&size=5");

    await user.type(searchBox(), "soup{Enter}");

    await waitFor(() =>
      expect(getMealPlans).toHaveBeenLastCalledWith({
        page: 1,
        size: 5,
        search: "soup",
      }),
    );
  });

  it("trims whitespace from the search", async () => {
    const user = userEvent.setup();
    renderAt("/mealplans");

    await user.type(searchBox(), "  soup  {Enter}");

    await waitFor(() =>
      expect(getMealPlans).toHaveBeenLastCalledWith({
        page: 1,
        size: 10,
        search: "soup",
      }),
    );
  });

  it("removes the filter when the search is cleared", async () => {
    const user = userEvent.setup();
    renderAt("/mealplans?search=soup");

    await user.clear(searchBox());
    await user.type(searchBox(), "{Enter}");

    await waitFor(() =>
      expect(getMealPlans).toHaveBeenLastCalledWith({
        page: 1,
        size: 10,
        search: null,
      }),
    );
  });

  it("shows the search from the URL in the box", () => {
    renderAt("/mealplans?search=soup");

    expect(searchBox()).toHaveValue("soup");
  });
});
