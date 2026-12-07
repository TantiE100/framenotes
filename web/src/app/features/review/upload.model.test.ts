import { describe, expect, it } from "vitest";
import type { UploadLimits } from "../../core/contract/types";
import { describeLimits, extensionOf, progressPercent, validateFile } from "./upload.model";

const limits: UploadLimits = { max_bytes: 1073741824, max_duration_ms: 600000, formats: ["mp4", "mov"] };

describe("extensionOf", () => {
  it("lowercases and takes the last extension", () => {
    expect(extensionOf("Spot.FINAL.MP4")).toBe("mp4");
    expect(extensionOf("sin-extension")).toBe("");
  });
});

describe("validateFile", () => {
  it("accepts a listed format under the size limit", () => {
    expect(validateFile({ name: "spot.mp4", size: 1000 }, limits)).toBeNull();
    expect(validateFile({ name: "spot.MOV", size: 1000 }, limits)).toBeNull();
  });

  it("accepts a file exactly at the limit and rejects one byte over", () => {
    expect(validateFile({ name: "a.mp4", size: limits.max_bytes }, limits)).toBeNull();
    expect(validateFile({ name: "a.mp4", size: limits.max_bytes + 1 }, limits)).toContain("máximo es 1,0 GB");
  });

  it("rejects other formats with the list of formats", () => {
    expect(validateFile({ name: "a.avi", size: 10 }, limits)).toBe("Solo se admiten archivos MP4 o MOV.");
    expect(validateFile({ name: "a", size: 10 }, limits)).toContain("MP4 o MOV");
  });

  it("rejects an empty file", () => {
    expect(validateFile({ name: "a.mp4", size: 0 }, limits)).toBe("El archivo está vacío.");
  });
});

describe("describeLimits", () => {
  it("states formats, duration and size", () => {
    expect(describeLimits(limits)).toBe("MP4 o MOV, hasta 10 min y 1,0 GB");
  });
});

describe("progressPercent", () => {
  it("floors and clamps", () => {
    expect(progressPercent(0, 100)).toBe(0);
    expect(progressPercent(999, 1000)).toBe(99);
    expect(progressPercent(1000, 1000)).toBe(100);
    expect(progressPercent(5, 0)).toBe(0);
  });
});
