import type { Chapter, Segment, SpeakerChip } from "@/lib/types.ts";

export type Span = { start: number; end: number };

export type Lane = { speaker: SpeakerChip; spans: Span[]; talkMs: number };

const mergeGapMs = 1500;

export function buildLanes(segments: Segment[], speakers: SpeakerChip[]): Lane[] {
  const lanes = new Map<number, Lane>();
  for (const speaker of speakers) {
    lanes.set(speaker.id, { speaker, spans: [], talkMs: 0 });
  }
  for (const segment of segments) {
    const lane = lanes.get(segment.speaker_id);
    if (lane === undefined) {
      continue;
    }
    lane.talkMs += segment.end_ms - segment.start_ms;
    const last = lane.spans.at(-1);
    if (last !== undefined && segment.start_ms - last.end <= mergeGapMs) {
      last.end = Math.max(last.end, segment.end_ms);
    } else {
      lane.spans.push({ start: segment.start_ms, end: segment.end_ms });
    }
  }
  return [...lanes.values()]
    .filter((lane) => lane.spans.length > 0)
    .sort((a, b) => a.speaker.number - b.speaker.number);
}

export function chapterAt(chapters: Chapter[], ms: number): Chapter | null {
  let current: Chapter | null = null;
  for (const chapter of chapters) {
    if (chapter.start_ms <= ms && (current === null || chapter.start_ms >= current.start_ms)) {
      current = chapter;
    }
  }
  return current;
}

export function percent(ms: number, durationMs: number): number {
  if (durationMs <= 0) {
    return 0;
  }
  return Math.min(100, Math.max(0, (ms / durationMs) * 100));
}

export function timeFromFraction(fraction: number, durationMs: number): number {
  return Math.round(Math.min(1, Math.max(0, fraction)) * durationMs);
}

export function sceneAt<T extends { start_ms: number }>(scenes: T[], ms: number): T | null {
  let found: T | null = null;
  for (const scene of scenes) {
    if (scene.start_ms <= ms) {
      found = scene;
    }
  }
  return found;
}
