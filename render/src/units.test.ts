import { describe, expect, it } from "vitest";
import { alpha, firstFamily, hex, inches, points, transparent } from "./units.ts";

describe("units", () => {
  it("converts the 1920 px slide to a 13.333 in slide", () => {
    expect(inches(1920)).toBeCloseTo(13.333, 3);
    expect(points(1920)).toBeCloseTo(13.333 * 72, 3);
    expect(points(2)).toBeCloseTo(0.9999, 3);
  });

  it("reads css colors", () => {
    expect(hex("rgb(255, 128, 0)")).toBe("FF8000");
    expect(hex("rgba(15, 23, 42, 0.5)")).toBe("0F172A");
    expect(hex("#abc")).toBe("AABBCC");
    expect(hex("#e85d04")).toBe("E85D04");
  });

  it("reads transparency", () => {
    expect(alpha("rgba(0, 0, 0, 0.25)")).toBe(0.25);
    expect(alpha("rgb(0, 0, 0)")).toBe(1);
    expect(transparent("rgba(0, 0, 0, 0)")).toBe(true);
    expect(transparent("transparent")).toBe(true);
    expect(transparent("rgb(0, 0, 0)")).toBe(false);
  });

  it("takes the first family of a stack", () => {
    expect(firstFamily('"Gelasio", Georgia, serif')).toBe("Gelasio");
    expect(firstFamily("Inter")).toBe("Inter");
  });
});
