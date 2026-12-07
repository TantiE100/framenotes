import { formatClock } from "@/lib/time.model.ts";
import type { ClipBound, Segment } from "@/lib/types.ts";

export type FlatWord = { segment: number; word: number; start: number; end: number };

export function flattenWords(segments: Segment[]): FlatWord[] {
  const flat: FlatWord[] = [];
  segments.forEach((segment, segmentIndex) => {
    segment.words.forEach((word, wordIndex) => {
      flat.push({ segment: segmentIndex, word: wordIndex, start: word.start_ms, end: word.end_ms });
    });
  });
  return flat;
}

export function currentWord(words: FlatWord[], ms: number): number {
  let low = 0;
  let high = words.length - 1;
  let found = -1;
  while (low <= high) {
    const middle = (low + high) >> 1;
    const word = words[middle];
    if (word !== undefined && word.start <= ms) {
      found = middle;
      low = middle + 1;
    } else {
      high = middle - 1;
    }
  }
  return found;
}

export function currentSegment(segments: Segment[], ms: number): number {
  let found = -1;
  for (let index = 0; index < segments.length; index += 1) {
    const segment = segments[index];
    if (segment !== undefined && segment.start_ms <= ms) {
      found = index;
    } else {
      break;
    }
  }
  return found;
}

export function fold(text: string): string {
  return Array.from(text)
    .map((char) => {
      const base = char.normalize("NFD").charAt(0).toLowerCase();
      return base.length === char.length ? base : char.toLowerCase();
    })
    .join("");
}

export type Match = { segment: number; start: number; end: number };

export function findMatches(segments: Segment[], query: string): Match[] {
  const needle = fold(query.trim());
  if (needle.length === 0) {
    return [];
  }
  const matches: Match[] = [];
  segments.forEach((segment, index) => {
    const haystack = fold(segment.text);
    let from = 0;
    for (;;) {
      const at = haystack.indexOf(needle, from);
      if (at === -1) {
        break;
      }
      matches.push({ segment: index, start: at, end: at + needle.length });
      from = at + needle.length;
    }
  });
  return matches;
}

export function wordOffsets(segment: Segment): Array<{ start: number; end: number }> {
  const offsets: Array<{ start: number; end: number }> = [];
  let cursor = 0;
  for (const word of segment.words) {
    const at = segment.text.indexOf(word.text, cursor);
    const start = at === -1 ? cursor : at;
    offsets.push({ start, end: start + word.text.length });
    cursor = start + word.text.length;
  }
  return offsets;
}

export function hitWords(segment: Segment, matches: Match[]): Set<number> {
  const hits = new Set<number>();
  const offsets = wordOffsets(segment);
  for (const match of matches) {
    offsets.forEach((offset, index) => {
      if (offset.start < match.end && offset.end > match.start) {
        hits.add(index);
      }
    });
  }
  return hits;
}

export type Position = { segment: number; word: number };

export function orderPositions(a: Position, b: Position): [Position, Position] {
  const first = a.segment < b.segment || (a.segment === b.segment && a.word <= b.word);
  return first ? [a, b] : [b, a];
}

export function toBound(segments: Segment[], position: Position): ClipBound | null {
  const segment = segments[position.segment];
  return segment === undefined ? null : { segment_id: segment.id, word: position.word };
}

export function positionOfBound(segments: Segment[], bound: ClipBound): Position | null {
  const segment = segments.findIndex((entry) => entry.id === bound.segment_id);
  return segment === -1 ? null : { segment, word: bound.word };
}

export function moveWord(segments: Segment[], position: Position, delta: 1 | -1): Position {
  const segment = segments[position.segment];
  if (segment === undefined) {
    return position;
  }
  const next = position.word + delta;
  if (next >= 0 && next < segment.words.length) {
    return { segment: position.segment, word: next };
  }
  const neighbour = segments[position.segment + delta];
  if (neighbour === undefined || neighbour.words.length === 0) {
    return position;
  }
  return { segment: position.segment + delta, word: delta === 1 ? 0 : neighbour.words.length - 1 };
}

export function rangeTimes(
  segments: Segment[],
  start: Position,
  end: Position,
): { startMs: number; endMs: number } | null {
  const from = segments[start.segment]?.words[start.word];
  const to = segments[end.segment]?.words[end.word];
  if (from === undefined || to === undefined) {
    return null;
  }
  return { startMs: from.start_ms, endMs: to.end_ms };
}

export function rangeText(segments: Segment[], start: Position, end: Position): string {
  const parts: string[] = [];
  for (let index = start.segment; index <= end.segment; index += 1) {
    const segment = segments[index];
    if (segment === undefined) {
      continue;
    }
    const first = index === start.segment ? start.word : 0;
    const last = index === end.segment ? end.word : segment.words.length - 1;
    parts.push(
      segment.words
        .slice(first, last + 1)
        .map((word) => word.text)
        .join(" "),
    );
  }
  return parts.join(" ");
}

export function copyWithTime(
  segments: Segment[],
  start: Position,
  end: Position,
  speakerLabel: (speakerId: number) => string,
): string {
  const lines: string[] = [];
  for (let index = start.segment; index <= end.segment; index += 1) {
    const segment = segments[index];
    if (segment === undefined) {
      continue;
    }
    const first = index === start.segment ? start.word : 0;
    const last = index === end.segment ? end.word : segment.words.length - 1;
    const words = segment.words.slice(first, last + 1);
    const at = words[0]?.start_ms ?? segment.start_ms;
    lines.push(`[${formatClock(at)}] ${speakerLabel(segment.speaker_id)}: ${words.map((word) => word.text).join(" ")}`);
  }
  return lines.join("\n");
}

export function suggestedTitle(text: string, maxLength: number): string {
  const clean = text.replace(/\s+/g, " ").trim();
  if (clean.length <= maxLength) {
    return clean;
  }
  const cut = clean.slice(0, maxLength - 1);
  const space = cut.lastIndexOf(" ");
  return `${(space > maxLength / 2 ? cut.slice(0, space) : cut).trim()}…`;
}
