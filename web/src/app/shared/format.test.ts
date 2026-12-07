import { describe, expect, it } from "vitest";
import { formatBytes, formatDateTime, formatDuration } from "./format";

describe("formatBytes", () => {
  it("uses the right unit at the edges", () => {
    expect(formatBytes(0)).toBe("0 B");
    expect(formatBytes(1023)).toBe("1023 B");
    expect(formatBytes(1024)).toBe("1,0 KB");
    expect(formatBytes(1073741824)).toBe("1,0 GB");
    expect(formatBytes(150 * 1024 * 1024)).toBe("150 MB");
  });
});

describe("formatDuration", () => {
  it("pads the seconds", () => {
    expect(formatDuration(600000)).toBe("10:00");
    expect(formatDuration(65000)).toBe("1:05");
    expect(formatDuration(0)).toBe("0:00");
  });
});

describe("formatDateTime", () => {
  it("shows the time in La Paz", () => {
    expect(formatDateTime("2026-12-07T16:00:00Z")).toContain("12:00");
  });
});
