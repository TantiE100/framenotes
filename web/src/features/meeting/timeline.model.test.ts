import { describe, expect, it } from "vitest";
import { parseSeekParam } from "@/features/meeting/player.model.ts";
import { buildLanes, chapterAt, percent, sceneAt, timeFromFraction } from "@/features/meeting/timeline.model.ts";
import type { Chapter, Segment, SpeakerChip } from "@/lib/types.ts";

const speakers = [
  { id: 1, number: 1, label: "Lucía" },
  { id: 2, number: 2, label: "Hablante 2" },
] as SpeakerChip[];

const segment = (id: number, speaker: number, start: number, end: number) =>
  ({ id, speaker_id: speaker, start_ms: start, end_ms: end }) as Segment;

describe("buildLanes", () => {
  it("merges close segments of one speaker and sums talk time", () => {
    const lanes = buildLanes(
      [segment(1, 1, 0, 2000), segment(2, 1, 2500, 4000), segment(3, 2, 4200, 6000), segment(4, 1, 20_000, 21_000)],
      speakers,
    );
    expect(lanes).toHaveLength(2);
    expect(lanes[0]?.spans).toEqual([
      { start: 0, end: 4000 },
      { start: 20_000, end: 21_000 },
    ]);
    expect(lanes[0]?.talkMs).toBe(4500);
  });

  it("leaves out a speaker with no segments", () => {
    expect(buildLanes([segment(1, 1, 0, 1000)], speakers)).toHaveLength(1);
  });
});

describe("positions", () => {
  it("clamps percentages and fractions", () => {
    expect(percent(500, 1000)).toBe(50);
    expect(percent(5000, 1000)).toBe(100);
    expect(percent(5, 0)).toBe(0);
    expect(timeFromFraction(1.4, 1000)).toBe(1000);
    expect(timeFromFraction(-1, 1000)).toBe(0);
  });

  it("finds the current chapter and scene", () => {
    const chapters = [
      { id: 1, start_ms: 0 },
      { id: 2, start_ms: 5000 },
    ] as Chapter[];
    expect(chapterAt(chapters, 4999)?.id).toBe(1);
    expect(chapterAt(chapters, 5000)?.id).toBe(2);
    expect(chapterAt([], 5000)).toBeNull();
    expect(sceneAt([{ start_ms: 0 }, { start_ms: 100 }], 99)?.start_ms).toBe(0);
  });

  it("reads the t parameter only when it is whole milliseconds", () => {
    expect(parseSeekParam("1500")).toBe(1500);
    expect(parseSeekParam("-3")).toBeNull();
    expect(parseSeekParam("1.5")).toBeNull();
    expect(parseSeekParam(null)).toBeNull();
  });
});
