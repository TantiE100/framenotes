import { Mic, Monitor } from "lucide-react";
import { Link } from "react-router";
import { SpeakerMark } from "@/components/SpeakerMark.tsx";
import { MeetingThumb } from "@/features/library/MeetingThumb.tsx";
import { speakersLine, stageFractionOf, stageLabels } from "@/features/meeting/meeting.model.ts";
import { meetingLink } from "@/features/meeting/source.model.ts";
import { formatDateTime, formatDuration } from "@/lib/time.model.ts";
import type { MeetingSummary } from "@/lib/types.ts";

export function MeetingRow({ meeting, index }: { meeting: MeetingSummary; index: number }) {
  const processing = meeting.status === "processing";
  const failed = meeting.status === "failed";
  return (
    <li className="meeting-row" style={{ "--index": index } as React.CSSProperties}>
      <Link to={meetingLink(meeting.id)} className="meeting-link" data-status={meeting.status}>
        <MeetingThumb meeting={meeting} />
        <div className="meeting-main">
          <h3 className="meeting-title">{meeting.title}</h3>
          <p className="meeting-meta">
            {meeting.has_video ? <Monitor size={14} aria-hidden="true" /> : <Mic size={14} aria-hidden="true" />}
            <span>{formatDateTime(meeting.recorded_at)}</span>
            <span aria-hidden="true">·</span>
            <span>{formatDuration(meeting.duration_ms)}</span>
          </p>
          {processing ? (
            <div className="meeting-stage">
              <span className="meeting-stage-label">
                {meeting.stage === null ? "Procesando" : stageLabels[meeting.stage]}
              </span>
              <span className="meeting-stage-bar" aria-hidden="true">
                <span style={{ width: `${Math.round(stageFractionOf(meeting.stage) * 100)}%` }} />
              </span>
            </div>
          ) : null}
          {failed ? <p className="meeting-failed">No se pudo procesar. Ábrela para reintentar.</p> : null}
        </div>
        <div className="meeting-people">
          {meeting.speakers.length > 0 ? (
            <>
              <span className="speaker-stack">
                {meeting.speakers.slice(0, 4).map((speaker) => (
                  <SpeakerMark key={speaker.id} number={speaker.number} label={speaker.label} size="sm" />
                ))}
              </span>
              <span className="meeting-speakers">{speakersLine(meeting.speakers)}</span>
            </>
          ) : (
            <span className="meeting-speakers" data-muted>
              {processing ? "Separando voces" : "Sin voces"}
            </span>
          )}
        </div>
      </Link>
    </li>
  );
}
