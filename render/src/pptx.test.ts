import JSZip from "jszip";
import { describe, expect, it } from "vitest";
import { buildPptx, pictureKey } from "./pptx.ts";
import type { Deck, Font, MeasuredSlide } from "./types.ts";

const font: Font = {
  size: 40,
  family: '"Gelasio Variable", serif',
  color: "rgb(15, 23, 42)",
  bold: true,
  italic: false,
  align: "left",
  lineHeight: 48,
  uppercase: false,
};

const deck: Deck = {
  title: "Resultados 2026",
  author: "Ana Ejemplo",
  theme: {
    fonts: { heading: { web: "Gelasio", office: "Georgia" }, body: { web: "Arimo", office: "Arial" } },
    colors: {},
  },
  slides: [{ notes: "Notas de la primera" }, { notes: "Notas de la segunda" }],
  images: {},
};

const png = "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNkYPhfDwAChwGA60e6kgAAAABJRU5ErkJggg==";

const rect = { x: 100, y: 100, w: 800, h: 200 };

const measured: MeasuredSlide[] = [
  {
    background: "rgb(255, 255, 255)",
    overflow: [],
    items: [
      { kind: "shape", shape: "rect", rect, fill: "rgb(232, 93, 4)", opacity: 1, stroke: null, strokeWidth: 0 },
      { kind: "text", slot: "title", id: "e1", rect, parts: [{ part: "title", text: "Titulo editable", rect, font }] },
    ],
  },
  {
    background: "rgb(15, 23, 42)",
    overflow: [],
    items: [
      { kind: "picture", slot: "chart", rect },
      {
        kind: "bullets",
        slot: "body",
        id: "e2",
        rect,
        heading: null,
        items: [
          { part: "item", text: "Primera vineta", rect, font },
          { part: "item", text: "Segunda vineta", rect: { ...rect, y: 160 }, font },
        ],
        font,
        gap: 12,
      },
      {
        kind: "table",
        slot: "table",
        id: "e3",
        rect,
        header: [
          { part: "th", text: "Region", rect, font },
          { part: "th", text: "Total", rect, font: { ...font, align: "right" } },
        ],
        rows: [
          [
            { part: "td", text: "Norte", rect, font },
            { part: "td", text: "1 225 418", rect, font: { ...font, align: "right" } },
          ],
        ],
        rowHeights: [60, 60],
        colWidths: [400, 400],
        border: "rgb(226, 232, 240)",
        headerFill: null,
        headerColor: "rgb(15, 23, 42)",
      },
    ],
  },
];

async function slidesOf(buffer: Buffer) {
  const zip = await JSZip.loadAsync(buffer);
  const names = Object.keys(zip.files);
  const text = async (name: string) => (await zip.file(name)?.async("string")) ?? "";
  return { names, text };
}

describe("buildPptx", () => {
  it("builds one slide per measured slide with editable text, notes and metadata", async () => {
    const pictures = new Map([[pictureKey(1, 0), png]]);
    const { names, text } = await slidesOf(await buildPptx(deck, measured, pictures));
    expect(names.filter((name) => /^ppt\/slides\/slide\d+\.xml$/.test(name))).toHaveLength(2);
    expect(await text("ppt/slides/slide1.xml")).toContain("Titulo editable");
    const second = await text("ppt/slides/slide2.xml");
    expect(second).toContain("Primera vineta");
    expect(second).toContain("Segunda vineta");
    expect(second).toContain("<a:tbl>");
    expect(second).toContain("1 225 418");
    expect(second).toContain("<p:pic>");
    expect(names.some((name) => name.startsWith("ppt/media/"))).toBe(true);
    expect(await text("ppt/notesSlides/notesSlide1.xml")).toContain("Notas de la primera");
    expect(await text("ppt/notesSlides/notesSlide2.xml")).toContain("Notas de la segunda");
    const core = await text("docProps/core.xml");
    expect(core).toContain("Resultados 2026");
    expect(core).toContain("Ana Ejemplo");
  });

  it("names the office fonts of the theme", async () => {
    const { text } = await slidesOf(await buildPptx(deck, measured, new Map()));
    expect(await text("ppt/slides/slide1.xml")).toContain('typeface="Georgia"');
    expect(await text("ppt/slides/slide2.xml")).toContain('typeface="Georgia"');
  });
});
