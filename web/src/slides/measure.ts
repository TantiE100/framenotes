export type Rect = { x: number; y: number; w: number; h: number };

export type TextFont = {
  size: number;
  family: string;
  color: string;
  bold: boolean;
  italic: boolean;
  align: string;
  lineHeight: number;
  uppercase: boolean;
};

export type Part = { part: string; text: string; rect: Rect; font: TextFont };

export type Measured =
  | {
      kind: "shape";
      shape: string;
      rect: Rect;
      fill: string;
      opacity: number;
      stroke: string | null;
      strokeWidth: number;
    }
  | { kind: "picture"; slot: string; rect: Rect }
  | { kind: "image"; slot: string; rect: Rect; src: string }
  | { kind: "text"; slot: string; id: string; rect: Rect; parts: Part[] }
  | {
      kind: "bullets";
      slot: string;
      id: string;
      rect: Rect;
      heading: Part | null;
      items: Part[];
      font: TextFont;
      gap: number;
    }
  | {
      kind: "table";
      slot: string;
      id: string;
      rect: Rect;
      header: Part[];
      rows: Part[][];
      rowHeights: number[];
      colWidths: number[];
      border: string;
      headerFill: string | null;
      headerColor: string;
    };

export type MeasuredSlide = { background: string; items: Measured[]; overflow: string[] };

const px = (value: string) => Number.parseFloat(value);

function rectOf(node: Element, origin: DOMRect): Rect {
  const rect = node.getBoundingClientRect();
  return { x: rect.left - origin.left, y: rect.top - origin.top, w: rect.width, h: rect.height };
}

function fontOf(node: Element): TextFont {
  const style = getComputedStyle(node);
  return {
    size: px(style.fontSize),
    family: style.fontFamily,
    color: style.color,
    bold: Number(style.fontWeight) >= 600,
    italic: style.fontStyle === "italic",
    align: style.textAlign,
    lineHeight: Number.isNaN(px(style.lineHeight)) ? px(style.fontSize) * 1.2 : px(style.lineHeight),
    uppercase: style.textTransform === "uppercase",
  };
}

function partOf(node: Element, origin: DOMRect): Part {
  return {
    part: (node as HTMLElement).dataset["part"] ?? "",
    text: node.textContent ?? "",
    rect: rectOf(node, origin),
    font: fontOf(node),
  };
}

export function measureSlide(slide: HTMLElement, overflow: string[]): MeasuredSlide {
  const origin = slide.getBoundingClientRect();
  const items: Measured[] = [];
  for (const node of slide.querySelectorAll<HTMLElement>(":scope > .el")) {
    const kind = node.dataset["kind"] ?? "";
    const slot = node.dataset["slot"] ?? "";
    const id = node.dataset["id"] ?? "";
    const rect = rectOf(node, origin);
    if (kind === "shape") {
      const style = getComputedStyle(node);
      const bordered = px(style.borderTopWidth) > 0;
      items.push({
        kind: "shape",
        shape: node.dataset["shape"] ?? "rect",
        rect,
        fill: bordered && style.backgroundColor === "rgba(0, 0, 0, 0)" ? "transparent" : style.backgroundColor,
        opacity: Number(style.opacity),
        stroke: bordered ? style.borderTopColor : null,
        strokeWidth: px(style.borderTopWidth),
      });
    } else if (kind === "decor" || kind === "icon" || kind === "chart") {
      items.push({ kind: "picture", slot, rect });
    } else if (kind === "image") {
      const image = node.querySelector("img");
      items.push({ kind: "image", slot, rect, src: image?.getAttribute("src") ?? "" });
    } else if (kind === "bullets") {
      const heading = node.querySelector("[data-part=heading]");
      const list = [...node.querySelectorAll("li")];
      const second = list[1];
      const first = list[0];
      const gap =
        first !== undefined && second !== undefined
          ? second.getBoundingClientRect().top - first.getBoundingClientRect().bottom
          : 0;
      items.push({
        kind: "bullets",
        slot,
        id,
        rect,
        heading: heading === null ? null : partOf(heading, origin),
        items: list.map((item) => partOf(item, origin)),
        font: fontOf(list[0] ?? node),
        gap,
      });
    } else if (kind === "table") {
      const rows = [...node.querySelectorAll("tr")];
      const head = rows[0];
      const headCell = head?.querySelector("th");
      const headStyle = headCell === null || headCell === undefined ? null : getComputedStyle(headCell);
      items.push({
        kind: "table",
        slot,
        id,
        rect,
        header: [...(head?.children ?? [])].map((cell) => partOf(cell, origin)),
        rows: rows.slice(1).map((row) => [...row.children].map((cell) => partOf(cell, origin))),
        rowHeights: rows.map((row) => row.getBoundingClientRect().height),
        colWidths: [...(head?.children ?? [])].map((cell) => cell.getBoundingClientRect().width),
        border: getComputedStyle(node.querySelector("td") ?? node).borderBottomColor,
        headerFill:
          headStyle !== null && headStyle.backgroundColor !== "rgba(0, 0, 0, 0)" ? headStyle.backgroundColor : null,
        headerColor: headStyle?.color ?? "rgb(0, 0, 0)",
      });
    } else {
      const parts = [...node.querySelectorAll("[data-part]")].map((part) => partOf(part, origin));
      items.push({ kind: "text", slot, id, rect, parts });
    }
  }
  return { background: getComputedStyle(slide).backgroundColor, items, overflow };
}
