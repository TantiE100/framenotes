import { mix } from "@/slides/color.ts";
import type { Box, ChartStyle, Plan, Shape } from "@/slides/types.ts";

export function box(x: number, y: number, w: number, h: number, size: number, extra: Partial<Box> = {}): Box {
  return { x, y, w, h, size, ...extra };
}

export function rect(x: number, y: number, w: number, h: number, fill: string, extra: Partial<Shape> = {}): Shape {
  return { kind: "rect", x, y, w, h, fill, ...extra };
}

export function ellipse(x: number, y: number, w: number, h: number, fill: string, extra: Partial<Shape> = {}): Shape {
  return { kind: "ellipse", x, y, w, h, fill, ...extra };
}

export function pad(value: number): string {
  return String(value).padStart(2, "0");
}

export function tint(color: string, amount: number): string {
  return mix("#FFFFFF", color, amount);
}

export const baseChart: ChartStyle = {
  barRadius: 0,
  barGap: 0.3,
  gridDash: "",
  gridWidth: 2,
  axisLine: true,
  labelSize: 24,
  lineWidth: 6,
  dots: true,
  valueLabels: false,
  panel: false,
  tickLength: 0,
};

export function emptyPlan(overrides: Partial<Plan> & Pick<Plan, "background" | "ink" | "muted" | "accent">): Plan {
  return {
    boxes: {},
    shapes: [],
    extras: [],
    chart: baseChart,
    free: box(120, 880, 1680, 90, 26),
    logo: null,
    ...overrides,
  };
}
