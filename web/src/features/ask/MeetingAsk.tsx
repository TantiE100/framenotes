import { Conversation } from "@/features/ask/Conversation.tsx";
import { useAsk } from "@/features/ask/useAsk.ts";
import { useMeetingContext } from "@/features/meeting/context.tsx";

export function MeetingAsk() {
  const { source, meeting, seek } = useMeetingContext();
  const id = source.kind === "owner" ? source.id : 0;
  const conversation = useAsk(`/meetings/${id}/ask`);
  return (
    <Conversation
      conversation={conversation}
      suggestions={meeting.owner?.suggested_questions ?? []}
      placeholder="Pregunta algo sobre esta reunión"
      className="meeting-ask"
      onOpen={(citation) => seek(citation.at_ms, { play: true })}
      intro={
        <div className="intro-copy">
          <h3 className="intro-title">Pregunta sobre esta reunión</h3>
          <p className="intro-text">
            Las respuestas salen solo de esta grabación y llevan el momento exacto como fuente.
          </p>
        </div>
      }
    />
  );
}
