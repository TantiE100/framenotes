import { speakerOf, useMeetingContext } from "@/features/meeting/context.tsx";
import { buildLanes } from "@/features/meeting/timeline.model.ts";
import { SpeakerButton } from "@/features/speakers/Speaker.tsx";
import { speakerColor } from "@/lib/speakers.model.ts";
import { formatDuration } from "@/lib/time.model.ts";
import type { Segment } from "@/lib/types.ts";

export function Talk({ segments }: { segments: Segment[] }) {
  const { speakers, meeting } = useMeetingContext();
  const lanes = buildLanes(segments, meeting.speakers);
  const total = lanes.reduce((sum, lane) => sum + lane.talkMs, 0);
  if (lanes.length === 0 || total === 0) {
    return null;
  }
  const ranked = [...lanes].sort((a, b) => b.talkMs - a.talkMs);
  return (
    <section className="talk" aria-label="Quién habló">
      <h2 className="section-title">Quién habló</h2>
      <ul className="talk-list">
        {ranked.map((lane) => {
          const detail = speakerOf(speakers, lane.speaker.id);
          const share = Math.round((lane.talkMs / total) * 100);
          return (
            <li className="talk-row" key={lane.speaker.id}>
              {detail === undefined ? <span>{lane.speaker.label}</span> : <SpeakerButton speaker={detail} />}
              <span className="talk-bar" aria-hidden="true">
                <span style={{ width: `${share}%`, background: speakerColor(lane.speaker.number) }} />
              </span>
              <span className="talk-value time">
                {share} % · {formatDuration(lane.talkMs)}
              </span>
            </li>
          );
        })}
      </ul>
    </section>
  );
}
