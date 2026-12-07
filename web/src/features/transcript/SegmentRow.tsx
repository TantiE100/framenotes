import { Pencil } from "lucide-react";
import { memo, useEffect, useRef, useState } from "react";
import { Button } from "@/components/Button.tsx";
import { TimeChip } from "@/components/TimeChip.tsx";
import { notify } from "@/components/Toaster.tsx";
import { useMeetingContext } from "@/features/meeting/context.tsx";
import { useUpdateSegment } from "@/features/meeting/meeting.api.ts";
import { SpeakerButton } from "@/features/speakers/Speaker.tsx";
import { ApiError, messageOf } from "@/lib/errors.ts";
import { limits } from "@/lib/limits.gen.ts";
import type { Segment, SpeakerDetail } from "@/lib/types.ts";

type Props = {
  segment: Segment;
  index: number;
  speaker: SpeakerDetail | undefined;
  editable: boolean;
  hits: Set<number> | undefined;
  currentHit: number | undefined;
  editing: boolean;
  onSeek: (ms: number) => void;
  onEdit: (segmentId: number | null) => void;
};

const textLimit = limits.SegmentInput.text;

function Editor({ segment, close }: { segment: Segment; close: () => void }) {
  const { source } = useMeetingContext();
  const update = useUpdateSegment(source.kind === "owner" ? source.id : 0);
  const [text, setText] = useState(segment.text);
  const [error, setError] = useState<string | undefined>();
  const area = useRef<HTMLTextAreaElement>(null);

  useEffect(() => {
    area.current?.focus();
    area.current?.setSelectionRange(segment.text.length, segment.text.length);
  }, [segment.text]);

  const save = () => {
    const value = text.trim();
    if (value.length < textLimit.minLength) {
      setError("El texto no puede quedar vacío.");
      return;
    }
    if (value.length > textLimit.maxLength) {
      setError(`El texto puede tener hasta ${textLimit.maxLength} caracteres.`);
      return;
    }
    if (value === segment.text) {
      close();
      return;
    }
    update.mutate(
      { segmentId: segment.id, text: value },
      {
        onSuccess: close,
        onError: (cause) => {
          if (cause instanceof ApiError && cause.field === "text") {
            setError(cause.message);
          } else {
            notify.error("No pudimos guardar la corrección", messageOf(cause));
          }
        },
      },
    );
  };

  return (
    <div className="segment-editor">
      <textarea
        ref={area}
        className="input segment-input"
        value={text}
        aria-label="Texto del fragmento"
        aria-invalid={error !== undefined || undefined}
        rows={Math.max(3, Math.ceil(text.length / 60))}
        onChange={(event) => {
          setText(event.target.value);
          setError(undefined);
        }}
        onKeyDown={(event) => {
          if (event.key === "Escape") {
            event.preventDefault();
            close();
          } else if (event.key === "Enter" && (event.metaKey || event.ctrlKey)) {
            event.preventDefault();
            save();
          }
        }}
      />
      {error === undefined ? null : (
        <p className="field-error" role="alert">
          {error}
        </p>
      )}
      <div className="segment-editor-actions">
        <Button size="sm" variant="ghost" onClick={close}>
          Cancelar
        </Button>
        <Button size="sm" variant="primary" disabled={update.isPending} onClick={save}>
          Guardar
        </Button>
      </div>
    </div>
  );
}

function SegmentRowView({ segment, index, speaker, editable, hits, currentHit, editing, onSeek, onEdit }: Props) {
  return (
    <article
      className="segment"
      data-seg={index}
      data-id={segment.id}
      data-editable={editable || undefined}
      data-editing={editing || undefined}
    >
      <header className="segment-head">
        {speaker === undefined ? null : <SpeakerButton speaker={speaker} segmentId={segment.id} />}
        <TimeChip ms={segment.start_ms} onSeek={onSeek} />
        {segment.edited ? <span className="segment-edited">Corregido</span> : null}
        {editable && !editing ? (
          <Button
            variant="ghost"
            size="icon"
            className="segment-edit"
            aria-label={`Corregir el texto del minuto ${Math.floor(segment.start_ms / 60000)}`}
            onClick={() => onEdit(segment.id)}
          >
            <Pencil size={14} />
          </Button>
        ) : null}
      </header>
      {editing ? (
        <Editor segment={segment} close={() => onEdit(null)} />
      ) : (
        <p className="segment-text">
          {segment.words.map((word, wordIndex) => (
            <span key={`${wordIndex}-${word.start_ms}`}>
              <span
                className="w"
                data-s={index}
                data-w={wordIndex}
                data-hit={hits?.has(wordIndex) ? (currentHit === wordIndex ? "current" : "match") : undefined}
              >
                {word.text}
              </span>{" "}
            </span>
          ))}
        </p>
      )}
    </article>
  );
}

export const SegmentRow = memo(SegmentRowView);
