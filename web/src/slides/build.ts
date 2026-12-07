import type { Element, Figure, Layout, Slide, Slot } from "@/lib/types.ts";

export const title = (id: string, text: string, slot: Slot = "title"): Element => ({ id, type: "title", slot, text });

export const text = (id: string, slot: Slot, value: string): Element => ({ id, type: "text", slot, text: value });

export const bullets = (id: string, slot: Slot, items: string[], heading: string | null = null): Element => ({
  id,
  type: "bullets",
  slot,
  heading,
  items,
});

export const quote = (id: string, value: string, author: string | null): Element => ({
  id,
  type: "quote",
  slot: "quote",
  text: value,
  author,
});

export const icon = (id: string, name: string, slot: Slot = "icon"): Element => ({ id, type: "icon", slot, name });

export const image = (id: string, slot: Slot, assetId: number, alt: string): Element => ({
  id,
  type: "image",
  slot,
  asset_id: assetId,
  alt,
});

export const stat = (id: string, figure: string, label: string, comparison: string | null = null): Element => ({
  id,
  type: "stat",
  slot: "stat",
  figure,
  label,
  comparison,
});

export const table = (id: string, header: string[], rows: string[][], queried = false): Element => ({
  id,
  type: "table",
  slot: "table",
  query: queried
    ? {
        dataset_id: 7,
        filters: [],
        group_by: [],
        measures: [{ column: "total_bs", aggregate: "sum" }],
        order_by: [],
        limit: null,
      }
    : null,
  header,
  rows,
  status: "ok",
});

type ChartOptions = {
  slot?: Slot;
  unit?: string | null;
  source: string;
  measure: string;
  series?: string | null;
  review?: boolean;
};

export const chart = (
  id: string,
  type: Extract<Element, { type: "chart" }>["chart_type"],
  categories: string[],
  series: Array<{ name: string; values: Array<number | null> }>,
  options: ChartOptions,
): Element => ({
  id,
  type: "chart",
  slot: options.slot ?? "chart",
  chart_type: type,
  query: {
    dataset_id: 7,
    filters: [],
    group_by: [{ column: "region", bucket: null }],
    measures: [{ column: "total_bs", aggregate: "sum" }],
    order_by: [],
    limit: null,
  },
  category: "region",
  series: options.series ?? null,
  unit: options.unit ?? null,
  data: { categories, series, measure_label: options.measure, source_label: options.source },
  status: options.review === true ? "needs_review" : "ok",
});

export const figure = (
  textValue: string,
  value: number | null,
  explanation: string,
  style: "number" | "currency" | "percent" = "number",
): Figure => ({
  text: textValue,
  value,
  explanation,
  formula: null,
  format: { style, decimals: 0, scale: "one", unit: null },
  status: "ok",
});

type SlideOptions = {
  figures?: Record<string, Figure>;
  notes?: string;
  citations?: Slide["citations"];
  review?: Slide["review"];
};

export function slide(
  id: number,
  position: number,
  layout: Layout,
  elements: Element[],
  options: SlideOptions = {},
): Slide {
  return {
    id,
    position,
    layout,
    elements,
    figures: options.figures ?? {},
    notes: options.notes ?? "",
    citations: options.citations ?? [],
    review: options.review ?? [],
  };
}

export function renumber(slides: Slide[]): Slide[] {
  return slides.map((entry, position) => ({ ...entry, position: position + 1 }));
}
