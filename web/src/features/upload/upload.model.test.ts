import { describe, expect, it } from "vitest";
import { checkFile, extensionOf, titleOf } from "@/features/upload/upload.model.ts";

const rules = {
  max_bytes: 1000,
  max_duration_ms: 3_600_000,
  extensions: ["mp4", "m4a"],
  media_types: ["video/mp4", "audio/mp4"],
};

describe("checkFile", () => {
  it("accepts a file inside the limits", () => {
    expect(checkFile({ name: "Reunión.MP4", size: 1000 }, rules)).toEqual({ ok: true });
  });

  it("rejects an unknown extension and a heavy file, with the limit in the message", () => {
    const format = checkFile({ name: "nota.txt", size: 10 }, rules);
    expect(format.ok).toBe(false);
    const heavy = checkFile({ name: "a.mp4", size: 1001 }, rules);
    expect(heavy.ok === false && heavy.reason).toContain("máximo");
  });
});

describe("names", () => {
  it("splits the extension and uses the rest as the title", () => {
    expect(extensionOf("a.b.WEBM")).toBe("webm");
    expect(extensionOf("sin")).toBe("");
    expect(titleOf("Reunión de equipo.mp4")).toBe("Reunión de equipo");
    expect(titleOf(".oculto")).toBe(".oculto");
  });
});
