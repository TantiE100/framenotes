import type { Figure } from "@/lib/types.ts";

export type Piece = { type: "text"; text: string } | { type: "figure"; key: string };

const marker = /\{\{(f[0-9]{1,3})\}\}/g;

export function splitFigures(text: string): Piece[] {
  const pieces: Piece[] = [];
  let last = 0;
  for (const match of text.matchAll(marker)) {
    const at = match.index ?? 0;
    if (at > last) {
      pieces.push({ type: "text", text: text.slice(last, at) });
    }
    pieces.push({ type: "figure", key: match[1] ?? "" });
    last = at + match[0].length;
  }
  if (last < text.length) {
    pieces.push({ type: "text", text: text.slice(last) });
  }
  return pieces;
}

export function resolveText(text: string, figures: Record<string, Figure>): string {
  return splitFigures(text)
    .map((piece) => (piece.type === "text" ? piece.text : (figures[piece.key]?.text ?? "—")))
    .join("");
}

export function keysIn(text: string): string[] {
  return splitFigures(text).flatMap((piece) => (piece.type === "figure" ? [piece.key] : []));
}
