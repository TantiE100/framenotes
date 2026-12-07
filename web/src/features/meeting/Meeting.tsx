import { ArrowLeft } from "lucide-react";
import { Link, useParams } from "react-router";
import { EditableTitle, MeetingActions } from "@/features/meeting/Head.tsx";
import { MeetingView } from "@/features/meeting/MeetingView.tsx";
import { MeetingMeta } from "@/features/meeting/Meta.tsx";

export function Meeting() {
  const { id } = useParams();
  const meetingId = Number(id);
  if (!Number.isInteger(meetingId) || meetingId < 1) {
    return <MeetingView source={{ kind: "owner", id: 0 }} head={() => null} />;
  }
  return (
    <MeetingView
      source={{ kind: "owner", id: meetingId }}
      head={(meeting) =>
        meeting.owner === null ? null : (
          <header className="meeting-head">
            <Link to="/" className="back-link">
              <ArrowLeft size={14} aria-hidden="true" />
              Biblioteca
            </Link>
            <div className="meeting-head-row">
              <EditableTitle meeting={meeting.owner} />
              <MeetingActions meeting={meeting.owner} />
            </div>
            <MeetingMeta meeting={meeting} />
          </header>
        )
      }
    />
  );
}
