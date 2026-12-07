import { AlertTriangle, LoaderCircle } from "lucide-react";
import { Thumb } from "@/components/Thumb.tsx";
import { waveBars } from "@/features/library/library.model.ts";
import { type MeetingSource, urls } from "@/features/meeting/source.model.ts";
import { formatClock } from "@/lib/time.model.ts";
import type { MeetingSummary } from "@/lib/types.ts";

export function AudioTile({ seed }: { seed: number }) {
  return (
    <span className="audio-tile" aria-hidden="true">
      {waveBars(seed, 28).map((value, index) => (
        <span key={`${seed}-${index}-${value}`} style={{ height: `${value * 70}%` }} />
      ))}
    </span>
  );
}

export function MeetingThumb({ meeting }: { meeting: MeetingSummary }) {
  const source: MeetingSource = { kind: "owner", id: meeting.id };
  return (
    <Thumb src={meeting.has_video ? urls.poster(source) : undefined} className="meeting-thumb">
      {meeting.has_video ? null : <AudioTile seed={meeting.id} />}
      {meeting.status === "processing" ? (
        <span className="thumb-badge" data-tone="busy">
          <LoaderCircle size={14} className="thumb-spin" aria-hidden="true" />
        </span>
      ) : null}
      {meeting.status === "failed" ? (
        <span className="thumb-badge" data-tone="error">
          <AlertTriangle size={14} aria-hidden="true" />
        </span>
      ) : null}
      <span className="thumb-time">{formatClock(meeting.duration_ms)}</span>
    </Thumb>
  );
}
