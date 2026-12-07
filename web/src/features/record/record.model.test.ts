import { describe, expect, it } from "vitest";
import { levelFromSamples, permissionMessage, pickMimeType, recordingName } from "@/features/record/record.model.ts";

describe("pickMimeType", () => {
  it("takes the first supported type in order of preference", () => {
    expect(pickMimeType((type) => type === "video/webm")).toBe("video/webm");
    expect(pickMimeType(() => false)).toBeUndefined();
    expect(pickMimeType(() => true)).toContain("vp9");
  });
});

describe("recordingName", () => {
  it("uses the kind, the local time and the extension of the container", () => {
    const date = new Date(2026, 11, 7, 9, 5);
    expect(recordingName("screen", date, "video/webm;codecs=vp9,opus")).toBe("Pantalla 2026-12-07 09.05.webm");
    expect(recordingName("camera", date, "video/mp4")).toBe("Cámara 2026-12-07 09.05.mp4");
  });
});

describe("levelFromSamples", () => {
  it("is zero in silence and grows with the signal", () => {
    expect(levelFromSamples(new Uint8Array(64).fill(128))).toBe(0);
    const loud = new Uint8Array(64).map((_, index) => (index % 2 === 0 ? 255 : 0));
    expect(levelFromSamples(loud)).toBe(1);
    expect(levelFromSamples(new Uint8Array(0))).toBe(0);
  });
});

describe("permissionMessage", () => {
  it("explains denied permission differently for screen and camera", () => {
    expect(permissionMessage("NotAllowedError", "screen")).toContain("pantalla");
    expect(permissionMessage("NotAllowedError", "camera")).toContain("cámara");
    expect(permissionMessage("Other", "camera")).toContain("No pudimos");
  });
});
