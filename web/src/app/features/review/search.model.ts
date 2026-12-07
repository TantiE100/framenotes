import type { TranscriptSegment } from "../../core/contract/types";

export interface Part {
  readonly text: string;
  readonly match: boolean;
}

export interface Hit {
  readonly index: number;
  readonly segment: TranscriptSegment;
  readonly parts: Part[];
}

const MARKS = /\p{M}/gu;

function foldChar(char: string): string {
  const folded = char.normalize("NFD").replace(MARKS, "").toLowerCase();
  return folded.length === 1 ? folded : char.toLowerCase().length === 1 ? char.toLowerCase() : char;
}

export function fold(text: string): string {
  let result = "";
  for (const char of text) {
    result += char.length === 1 ? foldChar(char) : char;
  }
  return result;
}

export function highlight(text: string, query: string): Part[] {
  const needle = fold(query.trim());
  if (needle === "") {
    return [{ text, match: false }];
  }
  const haystack = fold(text);
  const parts: Part[] = [];
  let from = 0;
  let at = haystack.indexOf(needle, from);
  while (at !== -1) {
    if (at > from) {
      parts.push({ text: text.slice(from, at), match: false });
    }
    parts.push({ text: text.slice(at, at + needle.length), match: true });
    from = at + needle.length;
    at = haystack.indexOf(needle, from);
  }
  if (from < text.length) {
    parts.push({ text: text.slice(from), match: false });
  }
  return parts;
}

export function searchSegments(segments: readonly TranscriptSegment[], query: string): Hit[] {
  const hits: Hit[] = [];
  segments.forEach((segment, index) => {
    const parts = highlight(segment.text, query);
    if (parts.some((part) => part.match)) {
      hits.push({ index, segment, parts });
    }
  });
  return hits;
}

export function activeIndex(segments: readonly TranscriptSegment[], ms: number): number {
  return segments.findIndex((segment) => ms >= segment.start_ms && ms < segment.end_ms);
}
