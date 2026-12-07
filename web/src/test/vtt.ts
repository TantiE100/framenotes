import type { Segment } from "@/lib/types.ts";

function stamp(ms: number): string {
  const total = Math.floor(ms);
  const pad = (value: number, size = 2) => String(value).padStart(size, "0");
  const hours = Math.floor(total / 3_600_000);
  const minutes = Math.floor((total % 3_600_000) / 60_000);
  const seconds = Math.floor((total % 60_000) / 1000);
  return `${pad(hours)}:${pad(minutes)}:${pad(seconds)}.${pad(total % 1000, 3)}`;
}

export function vttOf(segments: Segment[]): string {
  const cues = segments.map((segment) => `${stamp(segment.start_ms)} --> ${stamp(segment.end_ms)}\n${segment.text}`);
  return `WEBVTT\n\n${cues.join("\n\n")}\n`;
}
