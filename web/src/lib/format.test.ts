import { describe, expect, it } from "vitest";
import { formatBytes, formatClock, formatRelative, plural } from "@/lib/format.ts";

describe("formatBytes", () => {
  it("uses the unit that fits", () => {
    expect(formatBytes(900)).toBe("900 B");
    expect(formatBytes(482_000)).toBe("471 KB");
    expect(formatBytes(2_621_440)).toBe("2,5 MB");
  });
});

describe("formatRelative", () => {
  const now = new Date("2026-12-07T15:00:00Z").getTime();
  it("says minutes, today and yesterday", () => {
    expect(formatRelative("2026-12-07T14:50:00Z", now)).toBe("Hace 10 min");
    expect(formatRelative("2026-12-07T12:00:00Z", now)).toBe("Hoy, 08:00");
    expect(formatRelative("2026-12-06T20:00:00Z", now)).toBe("Ayer, 16:00");
  });
});

describe("plural and clock", () => {
  it("pluralises and pads", () => {
    expect(plural(1, "diapositiva", "diapositivas")).toBe("1 diapositiva");
    expect(plural(12, "diapositiva", "diapositivas")).toBe("12 diapositivas");
    expect(formatClock(75)).toBe("01:15");
  });
});
