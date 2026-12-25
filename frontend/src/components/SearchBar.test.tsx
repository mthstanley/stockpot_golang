import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import SearchBar from "./SearchBar";

const searchBox = () => screen.getByRole("searchbox", { name: "Search" });

describe("SearchBar", () => {
  it("submits the trimmed query", async () => {
    const onSearch = vi.fn();
    render(<SearchBar label="Search" onSearch={onSearch} />);

    await userEvent.type(searchBox(), "  soup  {Enter}");

    expect(onSearch).toHaveBeenCalledWith("soup");
  });

  it("submits an empty query when cleared", async () => {
    const onSearch = vi.fn();
    render(<SearchBar label="Search" value="soup" onSearch={onSearch} />);

    await userEvent.clear(searchBox());
    await userEvent.type(searchBox(), "{Enter}");

    expect(onSearch).toHaveBeenCalledWith("");
  });

  it("resets the box when the value changes", async () => {
    const { rerender } = render(
      <SearchBar label="Search" value="soup" onSearch={vi.fn()} />,
    );
    await userEvent.type(searchBox(), " and salad");

    rerender(<SearchBar label="Search" value="stew" onSearch={vi.fn()} />);

    expect(searchBox()).toHaveValue("stew");
  });

  it("uses the label as the placeholder by default", () => {
    render(<SearchBar label="Search" onSearch={vi.fn()} />);

    expect(searchBox()).toHaveAttribute("placeholder", "Search");
  });
});
