import { describe, expect, it } from "vitest";
import { dateGroup, formatBytes, formatClock, formatDuration, groupByDate, initialsOf } from "@/lib/time.model.ts";

describe("formatClock", () => {
  it("pads minutes and seconds", () => {
    expect(formatClock(0)).toBe("00:00");
    expect(formatClock(65_000)).toBe("01:05");
  });

  it("adds hours only when needed", () => {
    expect(formatClock(3_599_000)).toBe("59:59");
    expect(formatClock(3_661_000)).toBe("1:01:01");
  });

  it("never goes below zero", () => {
    expect(formatClock(-5)).toBe("00:00");
  });
});

describe("formatDuration", () => {
  it("uses seconds under a minute", () => {
    expect(formatDuration(47_000)).toBe("47 s");
  });

  it("uses minutes and hours", () => {
    expect(formatDuration(7 * 60_000)).toBe("7 min");
    expect(formatDuration(3_600_000)).toBe("1 h");
    expect(formatDuration(3_600_000 + 5 * 60_000)).toBe("1 h 05 min");
  });
});

describe("formatBytes", () => {
  it("scales the unit", () => {
    expect(formatBytes(512)).toBe("1 KB");
    expect(formatBytes(5 * 1024 ** 2)).toBe("5 MB");
    expect(formatBytes(2 * 1024 ** 3)).toBe("2 GB");
  });
});

describe("groupByDate", () => {
  const now = new Date("2026-12-07T15:00:00-04:00");
  it("classifies today, this week and earlier", () => {
    expect(dateGroup("2026-12-07T09:00:00-04:00", now)).toBe("today");
    expect(dateGroup("2026-12-04T09:00:00-04:00", now)).toBe("week");
    expect(dateGroup("2026-11-01T09:00:00-04:00", now)).toBe("earlier");
  });

  it("keeps the order inside each group and drops empty groups", () => {
    const items = [
      { id: 1, at: "2026-12-07T09:00:00-04:00" },
      { id: 2, at: "2026-11-01T09:00:00-04:00" },
      { id: 3, at: "2026-12-07T08:00:00-04:00" },
    ];
    const groups = groupByDate(items, (item) => item.at, now);
    expect(groups.map((group) => group.items.map((item) => item.id))).toEqual([[1, 3], [2]]);
  });
});

describe("initialsOf", () => {
  it("takes the first letters of the first two words", () => {
    expect(initialsOf("Lucía Rivas")).toBe("LR");
    expect(initialsOf("Martín")).toBe("M");
  });
});
