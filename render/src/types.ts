export type Rect = { x: number; y: number; w: number; h: number };

export type Font = {
  size: number;
  family: string;
  color: string;
  bold: boolean;
  italic: boolean;
  align: string;
  lineHeight: number;
  uppercase: boolean;
};

export type Part = { part: string; text: string; rect: Rect; font: Font };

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
      font: Font;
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

export type Theme = {
  fonts: { heading: { web: string; office: string }; body: { web: string; office: string } };
  colors: Record<string, string>;
};

export type DeckSlide = { notes: string };

export type Deck = {
  title: string;
  author: string;
  theme: Theme;
  slides: DeckSlide[];
  images: Record<string, string>;
};

export function isDeck(value: unknown): value is Deck {
  if (typeof value !== "object" || value === null) {
    return false;
  }
  const deck = value as Record<string, unknown>;
  return (
    typeof deck.title === "string" &&
    typeof deck.author === "string" &&
    typeof deck.theme === "object" &&
    deck.theme !== null &&
    Array.isArray(deck.slides) &&
    deck.slides.length > 0 &&
    typeof deck.images === "object" &&
    deck.images !== null
  );
}
