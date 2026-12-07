import { limits } from "@/lib/limits.gen.ts";
import type { Element, SlideEdit } from "@/lib/types.ts";

export type Cell = { type: "text"; text: string } | { type: "token"; key: string };

export function serialize(cells: Cell[]): string {
  return cells.map((cell) => (cell.type === "text" ? cell.text : `{{${cell.key}}}`)).join("");
}

export function clamp(text: string, max: number): string {
  return text.length > max ? text.slice(0, max) : text;
}

export function maxTextLength(element: Element): number {
  if (element.type === "title") {
    return limits.TitleElement.text.maxLength;
  }
  if (element.type === "quote") {
    return limits.QuoteElement.text.maxLength;
  }
  return limits.TextElement.text.maxLength;
}

export function editsFor(element: Element, draft: Draft): SlideEdit[] {
  switch (element.type) {
    case "title":
    case "text": {
      const text = clamp(draft.text.trim(), maxTextLength(element));
      return text === "" || text === element.text ? [] : [{ op: "set_text", element_id: element.id, text }];
    }
    case "bullets": {
      const items = draft.items
        .map((item) => clamp(item.trim(), limits.BulletsElement.items.itemMaxLength))
        .filter((item) => item !== "")
        .slice(0, limits.BulletsElement.items.maxItems);
      const same =
        items.length === element.items.length && items.every((item, position) => item === element.items[position]);
      return items.length === 0 || same
        ? []
        : [{ op: "set_items", element_id: element.id, heading: element.heading, items }];
    }
    case "quote": {
      const text = clamp(draft.text.trim(), limits.QuoteElement.text.maxLength);
      const author =
        draft.author.trim() === "" ? null : clamp(draft.author.trim(), limits.QuoteElement.author.maxLength);
      if (text === "" || (text === element.text && author === element.author)) {
        return [];
      }
      return [{ op: "set_quote", element_id: element.id, text, author }];
    }
    case "table": {
      const same =
        JSON.stringify(draft.header) === JSON.stringify(element.header) &&
        JSON.stringify(draft.rows) === JSON.stringify(element.rows);
      if (same || draft.header.length === 0 || draft.rows.length === 0) {
        return [];
      }
      return [{ op: "set_table", element_id: element.id, header: draft.header, rows: draft.rows }];
    }
    default:
      return [];
  }
}

export type Draft = {
  text: string;
  author: string;
  items: string[];
  header: string[];
  rows: string[][];
};

export function emptyDraft(): Draft {
  return { text: "", author: "", items: [], header: [], rows: [] };
}
