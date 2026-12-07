import { describe, expect, it } from "vitest";
import { fitSize, statSizeFor } from "@/slides/fit.ts";

describe("fitSize", () => {
  it("keeps the design size when the text fits", () => {
    expect(fitSize(60, () => false)).toEqual({ size: 60, overflow: false });
  });

  it("shrinks to the largest size that fits inside the range", () => {
    const result = fitSize(100, (size) => size > 84);
    expect(result.overflow).toBe(false);
    expect(result.size).toBeGreaterThanOrEqual(83);
    expect(result.size).toBeLessThanOrEqual(84);
  });

  it("never goes below the range and reports the overflow", () => {
    expect(fitSize(100, () => true)).toEqual({ size: 75, overflow: true });
  });

  it("accepts the edge of the range as a fit", () => {
    expect(fitSize(100, (size) => size > 75)).toEqual({ size: 75, overflow: false });
  });
});

describe("statSizeFor", () => {
  it("lowers the size for long figures and keeps it for short ones", () => {
    expect(statSizeFor("13 %", 1640, 280)).toBe(280);
    expect(statSizeFor("Bs 4 615 036 000", 1000, 280)).toBeLessThan(280);
  });
});
