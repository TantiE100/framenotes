import { describe, expect, it } from "vitest";
import { flashKeys, moveId, neighbourAfterRemoval, nextSelection } from "@/features/editor/editor.model.ts";
import { slide, text, title } from "@/slides/build.ts";

describe("moveId", () => {
  it("moves forward and backward and ignores invalid indexes", () => {
    expect(moveId([1, 2, 3, 4], 0, 2)).toEqual([2, 3, 1, 4]);
    expect(moveId([1, 2, 3, 4], 3, 1)).toEqual([1, 4, 2, 3]);
    expect(moveId([1, 2, 3], 1, 1)).toEqual([1, 2, 3]);
    expect(moveId([1, 2, 3], 0, 9)).toEqual([1, 2, 3]);
  });
});

describe("selection helpers", () => {
  const slides = [
    slide(1, 1, "cover", [title("e1", "A")]),
    slide(2, 2, "cover", [title("e1", "B")]),
    slide(3, 3, "cover", [title("e1", "C")]),
  ];

  it("keeps the current selection while it exists and falls back to the first", () => {
    expect(nextSelection(slides, 2)).toBe(2);
    expect(nextSelection(slides, 99)).toBe(1);
    expect(nextSelection([], 1)).toBeNull();
  });

  it("picks the neighbour of a removed slide", () => {
    expect(neighbourAfterRemoval(slides, 2)).toBe(3);
    expect(neighbourAfterRemoval(slides, 3)).toBe(2);
    expect(neighbourAfterRemoval([slides[0] as never], 1)).toBeNull();
  });
});

describe("flashKeys", () => {
  it("lists changed and new elements, all of them for a new slide", () => {
    const before = slide(1, 1, "title_text", [title("e1", "A"), text("e2", "body", "x")]);
    const after = slide(1, 1, "title_text", [title("e1", "A"), text("e2", "body", "y"), text("e3", "caption", "z")]);
    expect(flashKeys(before, after)).toEqual(["1:e2", "1:e3"]);
    expect(flashKeys(undefined, after)).toEqual(["1:e1", "1:e2", "1:e3"]);
  });
});
