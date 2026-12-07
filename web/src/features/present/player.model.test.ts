import { describe, expect, it } from "vitest";
import {
  clampIndex,
  direction,
  stepForKey,
  stepForSwipe,
  stepForTap,
  stepIndex,
} from "@/features/present/player.model.ts";

describe("navigation", () => {
  it("never leaves the range", () => {
    expect(stepIndex(0, 5, "previous")).toBe(0);
    expect(stepIndex(4, 5, "next")).toBe(4);
    expect(stepIndex(2, 5, "last")).toBe(4);
    expect(stepIndex(2, 5, "first")).toBe(0);
    expect(clampIndex(3, 1)).toBe(0);
  });

  it("maps keys, swipes and taps", () => {
    expect(stepForKey("ArrowRight")).toBe("next");
    expect(stepForKey(" ")).toBe("next");
    expect(stepForKey("ArrowLeft")).toBe("previous");
    expect(stepForKey("x")).toBeNull();
    expect(stepForSwipe(-80, 10)).toBe("next");
    expect(stepForSwipe(80, 10)).toBe("previous");
    expect(stepForSwipe(-30, 0)).toBeNull();
    expect(stepForSwipe(-60, 90)).toBeNull();
    expect(stepForTap(10, 400)).toBe("previous");
    expect(stepForTap(300, 400)).toBe("next");
    expect(direction(1, 3)).toBe("forward");
    expect(direction(3, 1)).toBe("backward");
  });
});
