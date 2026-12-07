import PptxGenJS from "pptxgenjs";
import type { Deck, Font, Measured, MeasuredSlide, Part } from "./types.ts";
import { alpha, firstFamily, hex, inches, points, transparent } from "./units.ts";

export type Pictures = Map<string, string>;

export function pictureKey(slide: number, item: number): string {
  return `${slide}:${item}`;
}

function officeFace(deck: Deck, stack: string): string {
  const family = firstFamily(stack).replace(/ Variable$/, "");
  const { heading, body } = deck.theme.fonts;
  if (family === heading.web) {
    return heading.office;
  }
  if (family === body.web) {
    return body.office;
  }
  return family;
}

function align(value: string): "left" | "right" | "center" {
  if (value === "right" || value === "end") {
    return "right";
  }
  return value === "center" ? "center" : "left";
}

function frame(rect: { x: number; y: number; w: number; h: number }) {
  return { x: inches(rect.x), y: inches(rect.y), w: inches(rect.w), h: inches(rect.h) };
}

function textOptions(deck: Deck, font: Font) {
  return {
    fontFace: officeFace(deck, font.family),
    fontSize: points(font.size),
    color: hex(font.color),
    bold: font.bold,
    italic: font.italic,
    align: align(font.align),
    valign: "top" as const,
    margin: 0,
    lineSpacing: points(font.lineHeight),
    fit: "none" as const,
  };
}

function shown(part: Part): string {
  return part.font.uppercase ? part.text.toUpperCase() : part.text;
}

function addItem(pptx: PptxGenJS, slide: PptxGenJS.Slide, deck: Deck, item: Measured, picture: string | undefined) {
  switch (item.kind) {
    case "shape": {
      const type = item.shape === "ellipse" ? pptx.ShapeType.ellipse : pptx.ShapeType.rect;
      const fill = transparent(item.fill)
        ? undefined
        : { color: hex(item.fill), transparency: Math.round((1 - alpha(item.fill) * item.opacity) * 100) };
      const line =
        item.stroke === null ? { type: "none" as const } : { color: hex(item.stroke), width: points(item.strokeWidth) };
      slide.addShape(type, { ...frame(item.rect), ...(fill === undefined ? {} : { fill }), line });
      return;
    }
    case "picture": {
      if (picture !== undefined) {
        slide.addImage({ data: `data:image/png;base64,${picture}`, ...frame(item.rect), altText: item.slot });
      }
      return;
    }
    case "image": {
      if (item.src !== "") {
        slide.addImage({
          data: item.src,
          ...frame(item.rect),
          sizing: { type: "cover", ...{ w: inches(item.rect.w), h: inches(item.rect.h) } },
        });
      }
      return;
    }
    case "text": {
      for (const part of item.parts) {
        slide.addText(shown(part), { ...frame(part.rect), ...textOptions(deck, part.font) });
      }
      return;
    }
    case "bullets": {
      if (item.heading !== null) {
        slide.addText(shown(item.heading), { ...frame(item.heading.rect), ...textOptions(deck, item.heading.font) });
      }
      if (item.items.length === 0) {
        return;
      }
      const top = Math.min(...item.items.map((entry) => entry.rect.y));
      const bottom = Math.max(...item.items.map((entry) => entry.rect.y + entry.rect.h));
      const left = Math.min(...item.items.map((entry) => entry.rect.x));
      const right = Math.max(...item.items.map((entry) => entry.rect.x + entry.rect.w));
      const runs = item.items.map((entry) => ({
        text: entry.text,
        options: {
          bullet: { indent: points(item.font.size * 1.2) },
          breakLine: true,
          paraSpaceAfter: points(item.gap),
        },
      }));
      slide.addText(runs, {
        ...frame({ x: left, y: top, w: right - left, h: bottom - top }),
        ...textOptions(deck, item.font),
      });
      return;
    }
    case "table": {
      const head = item.header.map((cell) => ({
        text: shown(cell),
        options: {
          bold: true,
          align: align(cell.font.align),
          color: hex(item.headerColor),
          ...(item.headerFill === null ? {} : { fill: { color: hex(item.headerFill) } }),
        },
      }));
      const rows = item.rows.map((row) =>
        row.map((cell) => ({ text: cell.text, options: { align: align(cell.font.align) } })),
      );
      const first = item.header[0] ?? item.rows[0]?.[0];
      if (first === undefined) {
        return;
      }
      const border: [PptxGenJS.BorderProps, PptxGenJS.BorderProps, PptxGenJS.BorderProps, PptxGenJS.BorderProps] = [
        { type: "none" as const },
        { type: "none" as const },
        { pt: 0.75, color: hex(item.border) },
        { type: "none" as const },
      ];
      const body = [head, ...rows].map((row) => row.map((cell) => ({ ...cell, options: { ...cell.options, border } })));
      slide.addTable(body, {
        ...frame(item.rect),
        h: inches(item.rowHeights.reduce((sum, value) => sum + value, 0)),
        rowH: item.rowHeights.map(inches),
        colW: item.colWidths.map(inches),
        fontFace: officeFace(deck, first.font.family),
        fontSize: points(first.font.size),
        color: hex(first.font.color),
        valign: "middle",
        margin: [points(10), points(8), points(10), points(8)],
      });
    }
  }
}

export async function buildPptx(deck: Deck, measured: MeasuredSlide[], pictures: Pictures): Promise<Buffer> {
  const pptx = new PptxGenJS();
  pptx.layout = "LAYOUT_WIDE";
  pptx.title = deck.title;
  pptx.author = deck.author;
  pptx.company = "Framenotes";
  pptx.theme = { headFontFace: deck.theme.fonts.heading.office, bodyFontFace: deck.theme.fonts.body.office };
  measured.forEach((entry, position) => {
    const slide = pptx.addSlide();
    slide.background = { color: hex(entry.background) };
    for (const [index, item] of entry.items.entries()) {
      addItem(pptx, slide, deck, item, pictures.get(pictureKey(position, index)));
    }
    slide.addNotes(deck.slides[position]?.notes ?? "");
  });
  const output = await pptx.write({ outputType: "nodebuffer" });
  return output as Buffer;
}
