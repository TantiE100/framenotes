import { formatDuration } from "@/lib/time.model.ts";
import type { MeetingSummary, SearchHit } from "@/lib/types.ts";

export function libraryLead(items: MeetingSummary[]): string {
  if (items.length === 0) {
    return "Tus reuniones aparecerán aquí.";
  }
  const total = items.reduce((sum, item) => sum + item.duration_ms, 0);
  const noun = items.length === 1 ? "reunión" : "reuniones";
  return `${items.length} ${noun} · ${formatDuration(total)} de grabación`;
}

export type HitGroup = { meetingId: number; title: string; recordedAt: string; hits: SearchHit[] };

export function groupHits(hits: SearchHit[]): HitGroup[] {
  const groups = new Map<number, HitGroup>();
  for (const hit of hits) {
    const group = groups.get(hit.meeting.id) ?? {
      meetingId: hit.meeting.id,
      title: hit.meeting.title,
      recordedAt: hit.meeting.recorded_at,
      hits: [],
    };
    group.hits.push(hit);
    groups.set(hit.meeting.id, group);
  }
  return [...groups.values()];
}

export function waveBars(seed: number, count: number): number[] {
  return Array.from({ length: count }, (_, index) => {
    const value = Math.abs(Math.sin(index * 0.9 + seed) * Math.cos(index * 0.37 + seed * 1.7));
    return Math.round((0.18 + value * 0.82) * 100) / 100;
  });
}
