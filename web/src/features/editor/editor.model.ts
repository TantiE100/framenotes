import type { ChartType, Element, Layout, Presentation, Slide } from "@/lib/types.ts";

export const layoutLabels: Record<Layout, string> = {
  cover: "Portada",
  section: "Sección",
  title_text: "Título y texto",
  two_columns: "Dos columnas",
  chart: "Gráfico",
  stat: "Cifra",
  table: "Tabla",
  quote: "Cita",
  image: "Imagen",
  closing: "Cierre",
};

export const chartLabels: Record<ChartType, string> = {
  bar: "Barras",
  bar_horizontal: "Barras horizontales",
  line: "Línea",
  area: "Área",
  pie: "Torta",
  scatter: "Dispersión",
};

export function moveId(ids: number[], from: number, to: number): number[] {
  if (from === to || from < 0 || to < 0 || from >= ids.length || to >= ids.length) {
    return ids;
  }
  const next = [...ids];
  const [moved] = next.splice(from, 1);
  if (moved === undefined) {
    return ids;
  }
  next.splice(to, 0, moved);
  return next;
}

export function elementLabel(element: Element): string {
  switch (element.type) {
    case "title":
      return "Título";
    case "text":
      return element.slot === "subtitle" ? "Subtítulo" : element.slot === "caption" ? "Pie" : "Texto";
    case "bullets":
      return "Lista";
    case "chart":
      return "Gráfico";
    case "stat":
      return "Cifra";
    case "table":
      return "Tabla";
    case "quote":
      return "Cita";
    case "image":
      return "Imagen";
    case "icon":
      return "Ícono";
  }
}

export function nextSelection(slides: Slide[], currentId: number | null): number | null {
  if (slides.length === 0) {
    return null;
  }
  return slides.some((slide) => slide.id === currentId) ? currentId : (slides[0]?.id ?? null);
}

export function neighbourAfterRemoval(slides: Slide[], removedId: number): number | null {
  const index = slides.findIndex((slide) => slide.id === removedId);
  const rest = slides.filter((slide) => slide.id !== removedId);
  return rest[Math.min(index, rest.length - 1)]?.id ?? null;
}

export function flashKeys(before: Slide | undefined, after: Slide): string[] {
  const previous = new Map((before?.elements ?? []).map((element) => [element.id, JSON.stringify(element)]));
  return after.elements
    .filter((element) => previous.get(element.id) !== JSON.stringify(element))
    .map((element) => `${after.id}:${element.id}`);
}

export function statusLine(presentation: Presentation): string {
  const count = presentation.slides.length;
  return `${count} ${count === 1 ? "diapositiva" : "diapositivas"}`;
}

export function reviewCount(slide: Slide): number {
  return slide.review.length;
}
