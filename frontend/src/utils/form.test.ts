import { describe, expect, it } from "vitest";
import { setEmptyOrStr, stripEmpty } from "./form";

describe("setEmptyOrStr", () => {
  it("returns null for an empty string", () => {
    expect(setEmptyOrStr("")).toBeNull();
  });

  it("returns non-empty strings unchanged", () => {
    expect(setEmptyOrStr("hello")).toBe("hello");
  });
});

describe("stripEmpty", () => {
  it("removes null, undefined and NaN values", () => {
    expect(stripEmpty({ a: 1, b: null, c: undefined, d: NaN, e: "x" })).toEqual(
      { a: 1, e: "x" },
    );
  });

  it("strips nested objects and null array entries", () => {
    expect(
      stripEmpty({
        nested: { keep: 0, drop: null },
        list: [{ keep: "", drop: undefined }, null],
      }),
    ).toEqual({
      nested: { keep: 0 },
      list: [{ keep: "" }],
    });
  });
});
