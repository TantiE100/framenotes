import { Minus, Plus } from "lucide-react";
import { useMemo, useState } from "react";
import { Button } from "@/components/Button.tsx";
import { TextField } from "@/components/Field.tsx";
import { Modal } from "@/components/Modal.tsx";
import { notify } from "@/components/Toaster.tsx";
import { useCreateClip } from "@/features/clips/clips.api.ts";
import { rangeError, titleError, titleMax } from "@/features/clips/clips.model.ts";
import {
  moveWord,
  type Position,
  rangeText,
  rangeTimes,
  suggestedTitle,
  toBound,
} from "@/features/transcript/transcript.model.ts";
import { useLimits } from "@/features/upload/upload.api.ts";
import { ApiError, messageOf } from "@/lib/errors.ts";
import { formatClock, formatDuration } from "@/lib/time.model.ts";
import type { Segment } from "@/lib/types.ts";

type Props = {
  meetingId: number;
  segments: Segment[];
  initial: { start: Position; end: Position } | null;
  onClose: () => void;
  onCreated: () => void;
};

function Stepper({
  label,
  value,
  onLess,
  onMore,
}: {
  label: string;
  value: string;
  onLess: () => void;
  onMore: () => void;
}) {
  return (
    <div className="stepper">
      <span className="stepper-label">{label}</span>
      <Button variant="secondary" size="icon" aria-label={`${label}: una palabra antes`} onClick={onLess}>
        <Minus size={16} />
      </Button>
      <span className="stepper-value time">{value}</span>
      <Button variant="secondary" size="icon" aria-label={`${label}: una palabra después`} onClick={onMore}>
        <Plus size={16} />
      </Button>
    </div>
  );
}

function Form({
  meetingId,
  segments,
  initial,
  onClose,
  onCreated,
}: Omit<Props, "initial"> & { initial: { start: Position; end: Position } }) {
  const limits = useLimits();
  const create = useCreateClip(meetingId);
  const [start, setStart] = useState(initial.start);
  const [end, setEnd] = useState(initial.end);
  const [title, setTitle] = useState(() => suggestedTitle(rangeText(segments, initial.start, initial.end), 60));
  const [serverError, setServerError] = useState<{ field: string | undefined; message: string } | undefined>();
  const [touched, setTouched] = useState(false);

  const times = rangeTimes(segments, start, end);
  const duration = times === null ? 0 : times.endMs - times.startMs;
  const lengthProblem =
    limits.data === undefined || times === null ? undefined : rangeError(duration, limits.data.clip);
  const titleProblem = touched ? titleError(title) : undefined;
  const text = useMemo(() => rangeText(segments, start, end), [segments, start, end]);

  const shiftStart = (delta: 1 | -1) => {
    const next = moveWord(segments, start, delta);
    const ordered = next.segment < end.segment || (next.segment === end.segment && next.word <= end.word);
    if (ordered) setStart(next);
  };
  const shiftEnd = (delta: 1 | -1) => {
    const next = moveWord(segments, end, delta);
    const ordered = next.segment > start.segment || (next.segment === start.segment && next.word >= start.word);
    if (ordered) setEnd(next);
  };

  const submit = () => {
    setTouched(true);
    const startBound = toBound(segments, start);
    const endBound = toBound(segments, end);
    if (titleError(title) !== undefined || lengthProblem !== undefined || startBound === null || endBound === null) {
      return;
    }
    create.mutate(
      { title: title.trim(), start: startBound, end: endBound },
      {
        onSuccess: () => {
          notify.success("Estamos generando el clip");
          onCreated();
        },
        onError: (cause) => {
          if (cause instanceof ApiError && cause.field !== undefined) {
            setServerError({ field: cause.field, message: cause.message });
          } else {
            setServerError({ field: undefined, message: messageOf(cause) });
          }
        },
      },
    );
  };

  return (
    <form
      className="clip-form"
      noValidate
      onSubmit={(event) => {
        event.preventDefault();
        submit();
      }}
    >
      <TextField
        label="Título"
        value={title}
        maxLength={titleMax}
        onValueChange={(value) => {
          setTitle(value);
          setServerError(undefined);
        }}
        onBlur={() => setTouched(true)}
        error={titleProblem ?? (serverError?.field === "title" ? serverError.message : undefined)}
        autoFocus
        autoComplete="off"
      />
      <div className="clip-range">
        <Stepper
          label="Empieza"
          value={formatClock(times?.startMs ?? 0)}
          onLess={() => shiftStart(-1)}
          onMore={() => shiftStart(1)}
        />
        <Stepper
          label="Termina"
          value={formatClock(times?.endMs ?? 0)}
          onLess={() => shiftEnd(-1)}
          onMore={() => shiftEnd(1)}
        />
        <p className="clip-length" data-invalid={lengthProblem !== undefined || undefined}>
          Dura {formatDuration(duration)}
        </p>
      </div>
      {lengthProblem === undefined ? null : (
        <p className="field-error" role="alert">
          {lengthProblem}
        </p>
      )}
      <blockquote className="clip-text">{text}</blockquote>
      {serverError !== undefined && serverError.field !== "title" ? (
        <p className="field-error" role="alert">
          {serverError.message}
        </p>
      ) : null}
      <div className="modal-actions">
        <Button variant="ghost" onClick={onClose}>
          Cancelar
        </Button>
        <Button type="submit" variant="primary" disabled={create.isPending || limits.data === undefined}>
          Crear clip
        </Button>
      </div>
    </form>
  );
}

export function ClipCreate({ meetingId, segments, initial, onClose, onCreated }: Props) {
  return (
    <Modal
      open={initial !== null}
      onOpenChange={(open) => {
        if (!open) onClose();
      }}
      title="Crear clip"
      description="Ajusta el inicio y el final palabra por palabra."
    >
      {initial === null ? null : (
        <Form meetingId={meetingId} segments={segments} initial={initial} onClose={onClose} onCreated={onCreated} />
      )}
    </Modal>
  );
}
