import { describe, expect, it } from "vitest";
import type { TranscriptSegment } from "../../core/contract/types";
import { activeIndex, fold, highlight, searchSegments } from "./search.model";

const segments: TranscriptSegment[] = [
  { start_ms: 0, end_ms: 2000, text: "Bienvenidos a Café Andino" },
  { start_ms: 2000, end_ms: 5000, text: "Nuestro CAFÉ viene de la montaña" },
  { start_ms: 5000, end_ms: 8000, text: "Gracias por acompañarnos" },
];

describe("fold", () => {
  it("removes accents and case without changing the length", () => {
    expect(fold("CAFÉ montaña")).toBe("cafe montana");
    expect(fold("Árbol").length).toBe("Árbol".length);
  });

  it("keeps characters it cannot fold one to one", () => {
    expect(fold("İ").length).toBe(1);
  });
});

describe("highlight", () => {
  it("marks every match ignoring case and accents", () => {
    expect(highlight("Café y cafe", "CAFÉ")).toEqual([
      { text: "Café", match: true },
      { text: " y ", match: false },
      { text: "cafe", match: true },
    ]);
  });

  it("returns the whole text when the query is empty or blank", () => {
    expect(highlight("hola", "")).toEqual([{ text: "hola", match: false }]);
    expect(highlight("hola", "   ")).toEqual([{ text: "hola", match: false }]);
  });

  it("matches a query written without accents inside accented text", () => {
    expect(highlight("acompañarnos", "acompanar")[0]).toEqual({ text: "acompañar", match: true });
  });
});

describe("searchSegments", () => {
  it("filters to the segments that match", () => {
    const hits = searchSegments(segments, "cafe");
    expect(hits.map((hit) => hit.index)).toEqual([0, 1]);
  });

  it("returns nothing when nothing matches", () => {
    expect(searchSegments(segments, "zzz")).toEqual([]);
  });

  it("returns nothing for a blank query so the caller shows everything", () => {
    expect(searchSegments(segments, " ")).toEqual([]);
  });
});

describe("activeIndex", () => {
  it("finds the segment that holds the time", () => {
    expect(activeIndex(segments, 0)).toBe(0);
    expect(activeIndex(segments, 1999)).toBe(0);
    expect(activeIndex(segments, 2000)).toBe(1);
    expect(activeIndex(segments, 7999)).toBe(2);
  });

  it("is -1 outside every segment", () => {
    expect(activeIndex(segments, 8000)).toBe(-1);
    expect(activeIndex([], 100)).toBe(-1);
  });
});
