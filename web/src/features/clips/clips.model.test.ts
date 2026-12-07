import { describe, expect, it } from "vitest";
import { rangeError, titleError } from "@/features/clips/clips.model.ts";
import { limits } from "@/lib/limits.gen.ts";

const clipLimits = { min_duration_ms: 5000, max_duration_ms: 120_000 };

describe("rangeError", () => {
  it("accepts the edges and rejects outside them", () => {
    expect(rangeError(5000, clipLimits)).toBeUndefined();
    expect(rangeError(120_000, clipLimits)).toBeUndefined();
    expect(rangeError(4999, clipLimits)).toContain("al menos");
    expect(rangeError(120_001, clipLimits)).toContain("hasta");
  });
});

describe("titleError", () => {
  it("uses the contract limits", () => {
    expect(titleError("  ")).toBeDefined();
    expect(titleError("a".repeat(limits.ClipInput.title.maxLength))).toBeUndefined();
    expect(titleError("a".repeat(limits.ClipInput.title.maxLength + 1))).toBeDefined();
  });
});
