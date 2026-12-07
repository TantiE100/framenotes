import { describe, expect, it } from "vitest";
import {
  currentSegment,
  currentWord,
  findMatches,
  flattenWords,
  fold,
  hitWords,
  moveWord,
  rangeText,
  rangeTimes,
  suggestedTitle,
  toBound,
} from "@/features/transcript/transcript.model.ts";
import type { Segment } from "@/lib/types.ts";

function segment(id: number, start: number, text: string): Segment {
  const words = text
    .split(" ")
    .map((word, index) => ({ text: word, start_ms: start + index * 400, end_ms: start + index * 400 + 350 }));
  return {
    id,
    speaker_id: 1,
    start_ms: start,
    end_ms: start + words.length * 400,
    text,
    words,
    edited: false,
  } as Segment;
}

const segments = [segment(1, 0, "Hola a todos"), segment(2, 5000, "Hablemos del presupuesto de 2027")];

describe("currentWord", () => {
  const words = flattenWords(segments);

  it("finds the word being said by binary search", () => {
    expect(currentWord(words, 0)).toBe(0);
    expect(currentWord(words, 900)).toBe(2);
    expect(currentWord(words, 5000)).toBe(3);
    expect(currentWord(words, 999_999)).toBe(words.length - 1);
  });

  it("returns -1 before the first word and for empty lists", () => {
    expect(currentWord(words, -1)).toBe(-1);
    expect(currentWord([], 100)).toBe(-1);
  });
});

describe("currentSegment", () => {
  it("returns the last segment that already started", () => {
    expect(currentSegment(segments, 100)).toBe(0);
    expect(currentSegment(segments, 5000)).toBe(1);
    expect(currentSegment(segments, -5)).toBe(-1);
  });
});

describe("search", () => {
  it("ignores case and accents", () => {
    expect(fold("Presupuesto Año")).toBe("presupuesto ano");
    expect(findMatches(segments, "PRESUPUESTO")).toEqual([{ segment: 1, start: 13, end: 24 }]);
    expect(findMatches(segments, "  ")).toEqual([]);
  });

  it("marks the words that overlap a match", () => {
    const matches = findMatches(segments, "del presu");
    const hits = hitWords(segments[1] as Segment, matches);
    expect([...hits].sort()).toEqual([1, 2]);
  });
});

describe("clip ranges", () => {
  it("moves a word across segment edges and stops at the ends", () => {
    expect(moveWord(segments, { segment: 0, word: 2 }, 1)).toEqual({ segment: 1, word: 0 });
    expect(moveWord(segments, { segment: 1, word: 0 }, -1)).toEqual({ segment: 0, word: 2 });
    expect(moveWord(segments, { segment: 0, word: 0 }, -1)).toEqual({ segment: 0, word: 0 });
  });

  it("gives times and text for a range", () => {
    expect(rangeTimes(segments, { segment: 0, word: 1 }, { segment: 1, word: 1 })).toEqual({
      startMs: 400,
      endMs: 5750,
    });
    expect(rangeText(segments, { segment: 0, word: 1 }, { segment: 1, word: 1 })).toBe("a todos Hablemos del");
  });

  it("builds the bound the API expects", () => {
    expect(toBound(segments, { segment: 1, word: 3 })).toEqual({ segment_id: 2, word: 3 });
    expect(toBound(segments, { segment: 9, word: 0 })).toBeNull();
  });

  it("cuts a suggested title at a word", () => {
    expect(suggestedTitle("Hablemos del presupuesto de 2027 con calma", 20)).toBe("Hablemos del…");
    expect(suggestedTitle("Corto", 20)).toBe("Corto");
  });
});
