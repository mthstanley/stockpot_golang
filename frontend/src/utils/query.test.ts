import { act, renderHook } from "@testing-library/react";
import { createElement, ReactNode } from "react";
import { MemoryRouter, useLocation } from "react-router";
import { describe, expect, it } from "vitest";
import { getQueryInt, useSearchQuery } from "./query";

const renderAt = (path: string) =>
  renderHook(() => ({ query: useSearchQuery(), location: useLocation() }), {
    wrapper: ({ children }: { children: ReactNode }) =>
      createElement(MemoryRouter, { initialEntries: [path] }, children),
  });

describe("getQueryInt", () => {
  it("parses the value or falls back to the default", () => {
    const params = new URLSearchParams("page=3&size=abc");

    expect(getQueryInt(params, "page", 1)).toBe(3);
    expect(getQueryInt(params, "size", 10)).toBe(10);
    expect(getQueryInt(params, "missing", 5)).toBe(5);
  });
});

describe("useSearchQuery", () => {
  it("reads the search param, defaulting to an empty string", () => {
    expect(renderAt("/plans?search=soup").result.current.query[0]).toBe("soup");
    expect(renderAt("/plans").result.current.query[0]).toBe("");
  });

  it("sets the search, resets the page and keeps other params", () => {
    const { result } = renderAt("/plans?page=3&size=5");

    act(() => result.current.query[1]("soup"));

    const params = new URLSearchParams(result.current.location.search);
    expect(params.get("search")).toBe("soup");
    expect(params.get("page")).toBeNull();
    expect(params.get("size")).toBe("5");
    expect(result.current.query[0]).toBe("soup");
  });

  it("removes the search param when cleared", () => {
    const { result } = renderAt("/plans?search=soup&page=2");

    act(() => result.current.query[1](""));

    expect(result.current.location.search).toBe("");
    expect(result.current.query[0]).toBe("");
  });
});
