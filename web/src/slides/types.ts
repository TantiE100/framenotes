import type { Layout, Slot, Theme } from "@/lib/types.ts";

export const slideWidth = 1920;
export const slideHeight = 1080;
export const minFitRatio = 0.75;

export type Anchor = "top" | "middle" | "bottom";

export type Box = {
  x: number;
  y: number;
  w: number;
  h: number;
  size: number;
  anchor?: Anchor;
  align?: "left" | "center" | "right";
  ink?: string;
  muted?: string;
  statSize?: number;
};

export type Shape = {
  kind: "rect" | "ellipse";
  x: number;
  y: number;
  w: number;
  h: number;
  fill: string;
  opacity?: number;
  radius?: number;
  stroke?: string;
  strokeWidth?: number;
  decor?: boolean;
};

export type ChartStyle = {
  barRadius: number;
  barGap: number;
  gridDash: string;
  gridWidth: number;
  axisLine: boolean;
  labelSize: number;
  lineWidth: number;
  dots: boolean;
  valueLabels: boolean;
  panel: boolean;
  tickLength: number;
};

export type Extra = { key: "number" | "deck" | "mark"; box: Box; text: string };

export type Plan = {
  background: string;
  ink: string;
  muted: string;
  accent: string;
  boxes: Partial<Record<Slot, Box>>;
  shapes: Shape[];
  extras: Extra[];
  chart: ChartStyle;
  free: Box;
  logo: { x: number; y: number; h: number } | null;
  backdrop?: "grid" | "dots";
};

export type PlanContext = {
  index: number;
  total: number;
  deckTitle: string;
  slots: ReadonlySet<Slot>;
};

export type PlanFactory = (layout: Layout, theme: Theme, context: PlanContext) => Plan;

export type SlideEnv = {
  imageUrl: (assetId: number) => string | null;
};
