import { Link } from "react-router";
import { Skeleton } from "@/components/Skeleton.tsx";
import { useMeetings } from "@/features/library/library.api.ts";
import { MeetingThumb } from "@/features/library/MeetingThumb.tsx";
import { meetingLink } from "@/features/meeting/source.model.ts";
import { formatDate } from "@/lib/time.model.ts";

const shown = 12;

export function Sources() {
  const meetings = useMeetings();
  const ready = (meetings.data?.pages.flatMap((page) => page.items) ?? []).filter(
    (meeting) => meeting.status === "ready",
  );
  return (
    <aside className="sources" aria-label="Reuniones que se pueden consultar">
      <h2 className="section-title">
        Reuniones que puede consultar <span className="section-count">{ready.length}</span>
      </h2>
      {meetings.isPending ? (
        <div className="sources-list">
          {[0, 1, 2, 3].map((row) => (
            <Skeleton key={row} height={72} />
          ))}
        </div>
      ) : null}
      {meetings.isSuccess && ready.length === 0 ? (
        <p className="sources-empty">Cuando una reunión termine de procesarse, aparece aquí y se puede consultar.</p>
      ) : null}
      {ready.length > 0 ? (
        <ul className="sources-list">
          {ready.slice(0, shown).map((meeting) => (
            <li key={meeting.id}>
              <Link className="source" to={meetingLink(meeting.id)}>
                <MeetingThumb meeting={meeting} />
                <span className="source-body">
                  <span className="source-title">{meeting.title}</span>
                  <span className="source-date">{formatDate(meeting.recorded_at)}</span>
                </span>
              </Link>
            </li>
          ))}
        </ul>
      ) : null}
    </aside>
  );
}
