import type { Point, Stroke, Tool } from "../../core/contract/types";

export const MIN_SHAPE_SIZE = 0.01;

const ARROW_ANGLE = Math.PI / 6;
const HEAD_RATIO = 0.045;
const MIN_HEAD_PX = 10;
const MIN_WIDTH_PX = 2;
const WIDTH_RATIO = 0.006;

export interface Box {
  readonly left: number;
  readonly top: number;
  readonly width: number;
  readonly height: number;
}

export function clamp01(value: number): number {
  return Math.min(1, Math.max(0, value));
}

export function toPoint(clientX: number, clientY: number, box: Box): Point {
  if (box.width <= 0 || box.height <= 0) {
    return { x: 0, y: 0 };
  }
  return { x: clamp01((clientX - box.left) / box.width), y: clamp01((clientY - box.top) / box.height) };
}

export function startStroke(tool: Tool, point: Point): Stroke {
  return tool === "pen" ? { tool, points: [point] } : { tool, points: [point, point] };
}

export function decimate(points: readonly Point[], max: number): Point[] {
  if (points.length <= max) {
    return [...points];
  }
  const kept: Point[] = [];
  const step = (points.length - 1) / (max - 1);
  for (let index = 0; index < max; index += 1) {
    const point = points[Math.round(index * step)];
    if (point !== undefined) {
      kept.push(point);
    }
  }
  return kept;
}

export function extendStroke(stroke: Stroke, point: Point): Stroke {
  if (stroke.tool === "pen") {
    return { tool: "pen", points: [...stroke.points, point] };
  }
  const first = stroke.points[0] ?? point;
  return { tool: stroke.tool, points: [first, point] };
}

export function finishStroke(stroke: Stroke, maxPoints: number): Stroke | null {
  if (stroke.tool === "pen") {
    return { tool: "pen", points: decimate(stroke.points, maxPoints) };
  }
  const [from, to] = stroke.points;
  if (from === undefined || to === undefined) {
    return null;
  }
  const size = Math.max(Math.abs(to.x - from.x), Math.abs(to.y - from.y));
  return size < MIN_SHAPE_SIZE ? null : stroke;
}

export function undoStroke(strokes: readonly Stroke[]): Stroke[] {
  return strokes.slice(0, -1);
}

export function lineWidth(width: number): number {
  return Math.max(MIN_WIDTH_PX, width * WIDTH_RATIO);
}

function px(point: Point, width: number, height: number): string {
  return `${round(point.x * width)} ${round(point.y * height)}`;
}

function round(value: number): number {
  return Math.round(value * 100) / 100;
}

export function arrowHead(from: Point, to: Point, width: number, height: number): [Point, Point] {
  const dx = (to.x - from.x) * width;
  const dy = (to.y - from.y) * height;
  const angle = Math.atan2(dy, dx);
  const size = Math.max(MIN_HEAD_PX, Math.min(width, height) * HEAD_RATIO);
  const wing = (sign: number): Point => ({
    x: to.x - (size * Math.cos(angle + sign * ARROW_ANGLE)) / width,
    y: to.y - (size * Math.sin(angle + sign * ARROW_ANGLE)) / height,
  });
  return [wing(-1), wing(1)];
}

export function strokePath(stroke: Stroke, width: number, height: number): string {
  const [first, second] = stroke.points;
  if (first === undefined) {
    return "";
  }
  if (stroke.tool === "pen") {
    const rest = stroke.points.length === 1 ? [first] : stroke.points.slice(1);
    return `M ${px(first, width, height)} ${rest.map((point) => `L ${px(point, width, height)}`).join(" ")}`;
  }
  if (second === undefined) {
    return "";
  }
  if (stroke.tool === "rect") {
    const corners: Point[] = [first, { x: second.x, y: first.y }, second, { x: first.x, y: second.y }];
    return `M ${corners.map((corner) => px(corner, width, height)).join(" L ")} Z`;
  }
  const [left, right] = arrowHead(first, second, width, height);
  return [
    `M ${px(first, width, height)} L ${px(second, width, height)}`,
    `M ${px(left, width, height)} L ${px(second, width, height)} L ${px(right, width, height)}`,
  ].join(" ");
}
