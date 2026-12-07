import { describe, expect, it } from "vitest";
import type { Point, Stroke } from "../../core/contract/types";
import {
  arrowHead,
  decimate,
  extendStroke,
  finishStroke,
  lineWidth,
  startStroke,
  strokePath,
  toPoint,
  undoStroke,
} from "./drawing.model";

const box = { left: 100, top: 50, width: 400, height: 200 };

describe("toPoint", () => {
  it("returns fractions of the visible frame", () => {
    expect(toPoint(300, 150, box)).toEqual({ x: 0.5, y: 0.5 });
    expect(toPoint(100, 50, box)).toEqual({ x: 0, y: 0 });
    expect(toPoint(500, 250, box)).toEqual({ x: 1, y: 1 });
  });

  it("clamps outside the frame", () => {
    expect(toPoint(0, 0, box)).toEqual({ x: 0, y: 0 });
    expect(toPoint(900, 900, box)).toEqual({ x: 1, y: 1 });
  });

  it("is zero for an empty box", () => {
    expect(toPoint(10, 10, { left: 0, top: 0, width: 0, height: 0 })).toEqual({ x: 0, y: 0 });
  });

  it("gives the same relative point at any size", () => {
    const small = toPoint(150, 100, { left: 100, top: 50, width: 200, height: 100 });
    const large = toPoint(200, 150, { left: 100, top: 50, width: 400, height: 200 });
    expect(small).toEqual(large);
  });
});

describe("strokes", () => {
  const origin: Point = { x: 0.1, y: 0.1 };

  it("starts a pen with one point and a shape with two", () => {
    expect(startStroke("pen", origin).points).toHaveLength(1);
    expect(startStroke("rect", origin).points).toHaveLength(2);
    expect(startStroke("arrow", origin).points).toHaveLength(2);
  });

  it("appends to a pen and moves the end of a shape", () => {
    const pen = extendStroke(startStroke("pen", origin), { x: 0.2, y: 0.2 });
    expect(pen.points).toHaveLength(2);
    const rect = extendStroke(extendStroke(startStroke("rect", origin), { x: 0.5, y: 0.5 }), { x: 0.6, y: 0.7 });
    expect(rect.points).toEqual([origin, { x: 0.6, y: 0.7 }]);
  });

  it("drops a shape that is only a click and keeps a dot of pen", () => {
    expect(finishStroke(startStroke("rect", origin), 500)).toBeNull();
    expect(finishStroke(startStroke("arrow", origin), 500)).toBeNull();
    expect(finishStroke(startStroke("pen", origin), 500)?.points).toHaveLength(1);
  });

  it("keeps a shape of the minimum size", () => {
    const stroke = extendStroke(startStroke("rect", origin), { x: 0.12, y: 0.1 });
    expect(finishStroke(stroke, 500)).not.toBeNull();
    const tiny = extendStroke(startStroke("rect", origin), { x: 0.105, y: 0.105 });
    expect(finishStroke(tiny, 500)).toBeNull();
  });

  it("undoes the last stroke only", () => {
    const strokes: Stroke[] = [startStroke("pen", origin), startStroke("rect", origin)];
    expect(undoStroke(strokes)).toEqual([strokes[0]]);
    expect(undoStroke([])).toEqual([]);
  });
});

describe("decimate", () => {
  const line = (count: number): Point[] => Array.from({ length: count }, (_, index) => ({ x: index / count, y: 0 }));

  it("keeps everything at the limit", () => {
    expect(decimate(line(500), 500)).toHaveLength(500);
  });

  it("never passes the limit and keeps both ends", () => {
    const points = line(501);
    const result = decimate(points, 500);
    expect(result).toHaveLength(500);
    expect(result[0]).toEqual(points[0]);
    expect(result[499]).toEqual(points[500]);
    expect(decimate(line(5000), 500)).toHaveLength(500);
  });
});

describe("strokePath", () => {
  it("scales the relative points to the size", () => {
    const rect: Stroke = {
      tool: "rect",
      points: [
        { x: 0.1, y: 0.1 },
        { x: 0.5, y: 0.4 },
      ],
    };
    expect(strokePath(rect, 200, 100)).toBe("M 20 10 L 100 10 L 100 40 L 20 40 Z");
    expect(strokePath(rect, 400, 200)).toBe("M 40 20 L 200 20 L 200 80 L 40 80 Z");
  });

  it("draws a single pen point as a zero length line", () => {
    expect(strokePath({ tool: "pen", points: [{ x: 0.5, y: 0.5 }] }, 100, 100)).toBe("M 50 50 L 50 50");
  });

  it("draws an arrow with its head at the end", () => {
    const arrow: Stroke = {
      tool: "arrow",
      points: [
        { x: 0.1, y: 0.5 },
        { x: 0.9, y: 0.5 },
      ],
    };
    const path = strokePath(arrow, 1000, 500);
    expect(path.startsWith("M 100 250 L 900 250 M ")).toBe(true);
    expect(path.split("L").length).toBe(4);
  });

  it("returns an empty path for an empty stroke", () => {
    expect(strokePath({ tool: "pen", points: [] }, 100, 100)).toBe("");
  });
});

describe("arrowHead", () => {
  it("places both wings behind the tip", () => {
    const [left, right] = arrowHead({ x: 0, y: 0.5 }, { x: 1, y: 0.5 }, 1000, 500);
    expect(left.x).toBeLessThan(1);
    expect(right.x).toBeLessThan(1);
    expect(left.y).not.toBe(right.y);
  });
});

describe("lineWidth", () => {
  it("has a floor and grows with the width", () => {
    expect(lineWidth(100)).toBe(2);
    expect(lineWidth(1000)).toBeGreaterThan(lineWidth(500));
  });
});
