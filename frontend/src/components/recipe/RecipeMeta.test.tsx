import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { makeRecipe } from "../../test/fixtures";
import RecipeMeta from "./RecipeMeta";

describe("RecipeMeta", () => {
  it("renders author, times and yield", () => {
    render(<RecipeMeta recipe={makeRecipe()} />);

    expect(screen.getByText("Matt")).toBeInTheDocument();
    expect(screen.getByText("300 seconds")).toBeInTheDocument();
    expect(screen.getByText("600 seconds")).toBeInTheDocument();
    expect(screen.getByText("8 pancakes")).toBeInTheDocument();
  });

  it("renders a servings range", () => {
    render(
      <RecipeMeta recipe={makeRecipe({ minServings: 2, maxServings: 4 })} />,
    );

    expect(screen.getByText("2–4")).toBeInTheDocument();
  });

  it("renders a single servings value when min equals max", () => {
    render(
      <RecipeMeta recipe={makeRecipe({ minServings: 3, maxServings: 3 })} />,
    );

    expect(screen.getByText("3")).toBeInTheDocument();
  });

  it("omits servings when neither bound is set", () => {
    render(
      <RecipeMeta
        recipe={makeRecipe({ minServings: undefined, maxServings: undefined })}
      />,
    );

    expect(screen.queryByText("Servings")).not.toBeInTheDocument();
  });
});
