import { describe, expect, it } from "vitest";
import type { FrameRate } from "../../core/contract/types";
import {
  clampFrame,
  formatClock,
  formatTimecode,
  frameAtMs,
  frameAtSeconds,
  frameOfRatio,
  ratioOfFrame,
  secondsOfFrame,
  totalFrames,
} from "./time.model";

const fps30: FrameRate = { num: 30, den: 1 };
const fps24: FrameRate = { num: 24, den: 1 };
const ntsc: FrameRate = { num: 30000, den: 1001 };

describe("formatTimecode", () => {
  it("starts at zero", () => {
    expect(formatTimecode(0, fps30)).toBe("00:00:00");
  });

  it("rolls the frame into the next second at the frame rate", () => {
    expect(formatTimecode(29, fps30)).toBe("00:00:29");
    expect(formatTimecode(30, fps30)).toBe("00:01:00");
    expect(formatTimecode(24, fps24)).toBe("00:01:00");
  });

  it("shows 01:23:12 for the 83rd second and 12th frame", () => {
    expect(formatTimecode(83 * 30 + 12, fps30)).toBe("01:23:12");
    expect(formatTimecode(83 * 24 + 12, fps24)).toBe("01:23:12");
  });

  it("uses the nominal rate for fractional rates", () => {
    expect(formatTimecode(30, ntsc)).toBe("00:01:00");
    expect(formatTimecode(59, ntsc)).toBe("00:01:29");
  });
});

describe("frame and seconds", () => {
  it("round trips every frame at any rate", () => {
    for (const rate of [fps24, fps30, ntsc, { num: 25, den: 1 }]) {
      for (let frame = 0; frame < 500; frame += 1) {
        expect(frameAtSeconds(secondsOfFrame(frame, rate), rate)).toBe(frame);
      }
    }
  });

  it("maps milliseconds to the frame that is on screen", () => {
    expect(frameAtMs(0, fps30)).toBe(0);
    expect(frameAtMs(1500, fps30)).toBe(45);
    expect(frameAtMs(33, fps30)).toBe(0);
    expect(frameAtMs(34, fps30)).toBe(1);
  });

  it("never goes below zero", () => {
    expect(frameAtSeconds(-3, fps30)).toBe(0);
  });
});

describe("totalFrames and clamp", () => {
  it("counts the frames of a duration", () => {
    expect(totalFrames(12000, fps30)).toBe(360);
    expect(totalFrames(1, fps30)).toBe(1);
    expect(totalFrames(0, fps30)).toBe(1);
  });

  it("clamps at both ends", () => {
    expect(clampFrame(-1, 360)).toBe(0);
    expect(clampFrame(0, 360)).toBe(0);
    expect(clampFrame(359, 360)).toBe(359);
    expect(clampFrame(360, 360)).toBe(359);
  });
});

describe("ratio", () => {
  it("maps the first and last frame to the edges", () => {
    expect(ratioOfFrame(0, 360)).toBe(0);
    expect(ratioOfFrame(359, 360)).toBe(1);
    expect(ratioOfFrame(5, 1)).toBe(0);
  });

  it("inverts the mapping", () => {
    for (const frame of [0, 1, 100, 358, 359]) {
      expect(frameOfRatio(ratioOfFrame(frame, 360), 360)).toBe(frame);
    }
  });

  it("clamps ratios outside 0 to 1", () => {
    expect(frameOfRatio(-0.5, 360)).toBe(0);
    expect(frameOfRatio(1.5, 360)).toBe(359);
  });
});

describe("formatClock", () => {
  it("shows minutes and seconds", () => {
    expect(formatClock(0)).toBe("00:00");
    expect(formatClock(83999)).toBe("01:23");
    expect(formatClock(600000)).toBe("10:00");
  });
});
