import { useParams } from "react-router";
import { Wordmark } from "@/components/Logo.tsx";
import { MeetingView } from "@/features/meeting/MeetingView.tsx";
import { MeetingMeta } from "@/features/meeting/Meta.tsx";

export function SharedMeeting() {
  const { token = "" } = useParams();
  return (
    <div className="guest">
      <header className="guest-bar">
        <a href="/" className="guest-brand" aria-label="Framenotes">
          <Wordmark />
        </a>
        <span className="guest-note">Vista de lectura</span>
      </header>
      <MeetingView
        guest
        source={{ kind: "shared", token }}
        head={(meeting) => (
          <header className="meeting-head">
            <div className="meeting-head-row">
              <h1 className="watch-title">{meeting.title}</h1>
            </div>
            <MeetingMeta meeting={meeting} />
          </header>
        )}
      />
    </div>
  );
}
