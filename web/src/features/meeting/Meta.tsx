import type { ViewMeeting } from "@/features/meeting/meeting.api.ts";
import { SpeakerById } from "@/features/speakers/Speaker.tsx";
import { formatDateTime, formatDuration } from "@/lib/time.model.ts";
import type { Source } from "@/lib/types.ts";

const sourceLabels: Record<Source, string> = {
  upload: "Archivo subido",
  screen: "Grabación de pantalla",
  camera: "Grabación de cámara",
};

export function MeetingMeta({ meeting }: { meeting: ViewMeeting }) {
  return (
    <div className="watch-meta">
      <p className="meta-line">
        <span>{formatDateTime(meeting.recorded_at)}</span>
        <span aria-hidden="true">·</span>
        <span>{formatDuration(meeting.duration_ms)}</span>
        {meeting.owner === null ? null : (
          <>
            <span aria-hidden="true">·</span>
            <span>{sourceLabels[meeting.owner.source]}</span>
          </>
        )}
      </p>
      {meeting.speakers.length > 0 ? (
        <ul className="meta-speakers" aria-label="Hablantes">
          {meeting.speakers.map((speaker) => (
            <li key={speaker.id}>
              <SpeakerById id={speaker.id} />
            </li>
          ))}
        </ul>
      ) : null}
    </div>
  );
}
