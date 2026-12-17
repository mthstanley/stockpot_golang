import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { MemoryRouter, Route, Routes, useParams } from "react-router";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { makeMealPlan } from "../../test/fixtures";
import { apiClient, GetMealPlanResponse } from "../../utils/api";
import MealPlanForm from "./MealPlanForm";

vi.mock("../../utils/api", () => ({
  apiClient: { createMealPlan: vi.fn(), updateMealPlan: vi.fn() },
}));

const createMealPlan = vi.mocked(apiClient.createMealPlan);
const updateMealPlan = vi.mocked(apiClient.updateMealPlan);

// Stands in for the detail page so tests can see where the form navigated.
const PlanPageStub = () => {
  const { id } = useParams();
  return <p>plan {id} page</p>;
};

const renderForm = (mealPlan?: GetMealPlanResponse) =>
  render(
    <MemoryRouter initialEntries={["/form"]}>
      <Routes>
        <Route path="/form" element={<MealPlanForm mealPlan={mealPlan} />} />
        <Route path="/mealplans/:id" element={<PlanPageStub />} />
      </Routes>
    </MemoryRouter>,
  );

describe("MealPlanForm", () => {
  beforeEach(() => {
    createMealPlan.mockReset();
    updateMealPlan.mockReset();
  });

  describe("creating", () => {
    it("creates the plan and goes to its page", async () => {
      const user = userEvent.setup();
      createMealPlan.mockResolvedValue(makeMealPlan({ id: 7 }));
      renderForm();

      expect(
        screen.getByRole("heading", { name: "New meal plan" }),
      ).toBeInTheDocument();
      await user.type(screen.getByLabelText("Name"), "Week 1");
      await user.type(screen.getByLabelText(/Notes/), "Prep on Sunday");
      await user.click(
        screen.getByRole("button", { name: "Create meal plan" }),
      );

      expect(createMealPlan).toHaveBeenCalledWith({
        name: "Week 1",
        notes: "Prep on Sunday",
      });
      expect(await screen.findByText("plan 7 page")).toBeInTheDocument();
    });

    it("leaves blank notes out of the request", async () => {
      const user = userEvent.setup();
      createMealPlan.mockResolvedValue(makeMealPlan({ id: 7 }));
      renderForm();

      await user.type(screen.getByLabelText("Name"), "Week 1");
      await user.click(
        screen.getByRole("button", { name: "Create meal plan" }),
      );

      expect(createMealPlan).toHaveBeenCalledWith({ name: "Week 1" });
    });

    it("does not submit without a name", async () => {
      const user = userEvent.setup();
      renderForm();

      await user.type(screen.getByLabelText(/Notes/), "Prep on Sunday");
      await user.click(
        screen.getByRole("button", { name: "Create meal plan" }),
      );

      expect(createMealPlan).not.toHaveBeenCalled();
    });

    it("disables the submit button while saving", async () => {
      const user = userEvent.setup();
      createMealPlan.mockReturnValue(new Promise(() => {}));
      renderForm();

      await user.type(screen.getByLabelText("Name"), "Week 1");
      const submit = screen.getByRole("button", { name: "Create meal plan" });
      await user.click(submit);

      await waitFor(() => expect(submit).toBeDisabled());
    });

    it("cancels back to the meal plans list", () => {
      renderForm();

      expect(screen.getByRole("link", { name: "Cancel" })).toHaveAttribute(
        "href",
        "/mealplans",
      );
    });
  });

  describe("editing", () => {
    const existing = makeMealPlan({
      id: 7,
      name: "Week 1",
      notes: "Prep on Sunday",
    });

    it("starts with the plan's current values", () => {
      renderForm(existing);

      expect(
        screen.getByRole("heading", { name: "Edit meal plan" }),
      ).toBeInTheDocument();
      expect(screen.getByLabelText("Name")).toHaveValue("Week 1");
      expect(screen.getByLabelText(/Notes/)).toHaveValue("Prep on Sunday");
    });

    it("updates instead of creating and goes to the plan's page", async () => {
      const user = userEvent.setup();
      updateMealPlan.mockResolvedValue(makeMealPlan({ id: 7 }));
      renderForm(existing);

      await user.clear(screen.getByLabelText("Name"));
      await user.type(screen.getByLabelText("Name"), "Week 2");
      await user.click(screen.getByRole("button", { name: "Save changes" }));

      expect(updateMealPlan).toHaveBeenCalledWith(7, {
        name: "Week 2",
        notes: "Prep on Sunday",
      });
      expect(createMealPlan).not.toHaveBeenCalled();
      expect(await screen.findByText("plan 7 page")).toBeInTheDocument();
    });

    it("sends no notes when they are cleared", async () => {
      const user = userEvent.setup();
      updateMealPlan.mockResolvedValue(makeMealPlan({ id: 7 }));
      renderForm(existing);

      await user.clear(screen.getByLabelText(/Notes/));
      await user.click(screen.getByRole("button", { name: "Save changes" }));

      expect(updateMealPlan).toHaveBeenCalledWith(7, { name: "Week 1" });
    });

    it("shows an empty notes box when the API returns null notes", () => {
      // The API sends `notes: null` for a plan without notes.
      renderForm({
        ...existing,
        notes: null,
      } as unknown as GetMealPlanResponse);

      expect(screen.getByLabelText(/Notes/)).toHaveValue("");
    });

    it("cancels back to the plan's page", () => {
      renderForm(existing);

      expect(screen.getByRole("link", { name: "Cancel" })).toHaveAttribute(
        "href",
        "/mealplans/7",
      );
    });
  });
});
