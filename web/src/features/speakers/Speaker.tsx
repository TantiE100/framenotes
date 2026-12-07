import { Popover, PopoverContent, PopoverTrigger } from "@ui-sdk/react/popover";
import { Check, UserPlus, X } from "lucide-react";
import { type FormEvent, useState } from "react";
import { Button } from "@/components/Button.tsx";
import { TextField } from "@/components/Field.tsx";
import { SpeakerMark, speakerStyle } from "@/components/SpeakerMark.tsx";
import { TimeChip } from "@/components/TimeChip.tsx";
import { notify } from "@/components/Toaster.tsx";
import { speakerOf, useMeetingContext } from "@/features/meeting/context.tsx";
import { useSpeakerActions, useUpdateSegment } from "@/features/meeting/meeting.api.ts";
import { ApiError, messageOf } from "@/lib/errors.ts";
import { limits } from "@/lib/limits.gen.ts";
import type { SpeakerDetail } from "@/lib/types.ts";

type Props = {
  speaker: SpeakerDetail;
  segmentId?: number;
  variant?: "full" | "mark" | "name";
};

const nameLimit = limits.SpeakerInput.name;

function Content({
  speaker,
  segmentId,
  close,
}: {
  speaker: SpeakerDetail;
  segmentId: number | undefined;
  close: () => void;
}) {
  const { source, speakers, can, seek } = useMeetingContext();
  const meetingId = source.kind === "owner" ? source.id : 0;
  const actions = useSpeakerActions(meetingId);
  const update = useUpdateSegment(meetingId);
  const [name, setName] = useState(speaker.name ?? "");
  const [error, setError] = useState<string | undefined>();

  const fail = (cause: unknown) => {
    if (cause instanceof ApiError && cause.field === "name") {
      setError(cause.message);
    } else {
      notify.error("No pudimos guardar el cambio", messageOf(cause));
    }
  };

  const save = async (event: FormEvent) => {
    event.preventDefault();
    const value = name.trim();
    if (value.length < nameLimit.minLength) {
      setError("Escribe un nombre.");
      return;
    }
    if (value.length > nameLimit.maxLength) {
      setError(`El nombre puede tener hasta ${nameLimit.maxLength} caracteres.`);
      return;
    }
    try {
      await actions.rename.mutateAsync({ speakerId: speaker.id, name: value });
      close();
    } catch (cause) {
      fail(cause);
    }
  };

  const others = speakers.filter((entry) => entry.id !== speaker.id);
  const canEdit = can?.edit_transcript === true;

  return (
    <div className="speaker-pop">
      <header className="speaker-pop-head">
        <SpeakerMark number={speaker.number} label={speaker.label} size="lg" />
        <div>
          <p className="speaker-pop-title">{speaker.label}</p>
          <p className="speaker-pop-sub">
            {speaker.segment_count} {speaker.segment_count === 1 ? "intervención" : "intervenciones"}
          </p>
        </div>
      </header>
      <form className="speaker-pop-form" onSubmit={save} noValidate>
        <TextField
          label="Nombre"
          value={name}
          onValueChange={(value) => {
            setName(value);
            setError(undefined);
          }}
          placeholder={`Hablante ${speaker.number}`}
          error={error}
          autoComplete="off"
        />
        <div className="speaker-pop-actions">
          {speaker.name !== null ? (
            <Button
              size="sm"
              variant="ghost"
              onClick={async () => {
                try {
                  await actions.rename.mutateAsync({ speakerId: speaker.id, name: null });
                  close();
                } catch (cause) {
                  fail(cause);
                }
              }}
            >
              Quitar nombre
            </Button>
          ) : null}
          <Button type="submit" variant="primary" size="sm" disabled={actions.rename.isPending}>
            Guardar
          </Button>
        </div>
      </form>
      {speaker.suggestions.length > 0 ? (
        <section className="speaker-suggestions" aria-label="Sugerencias de la IA">
          <h3 className="eyebrow">Sugerido por la IA</h3>
          {speaker.suggestions.map((suggestion) => (
            <div className="suggestion" key={suggestion.id}>
              <div className="suggestion-text">
                <p className="suggestion-name">«{suggestion.name}»</p>
                <p className="suggestion-source">
                  Se presentó en <TimeChip ms={suggestion.at_ms} onSeek={(ms) => seek(ms, { play: true })} />
                </p>
              </div>
              <Button
                size="sm"
                variant="primary"
                aria-label={`Aceptar el nombre ${suggestion.name}`}
                onClick={async () => {
                  try {
                    await actions.accept.mutateAsync({ speakerId: speaker.id, suggestionId: suggestion.id });
                    close();
                  } catch (cause) {
                    fail(cause);
                  }
                }}
              >
                <Check size={14} aria-hidden="true" />
                Aceptar
              </Button>
              <Button
                size="sm"
                variant="ghost"
                aria-label={`Descartar el nombre ${suggestion.name}`}
                onClick={() =>
                  actions.dismiss.mutate({ speakerId: speaker.id, suggestionId: suggestion.id }, { onError: fail })
                }
              >
                <X size={14} aria-hidden="true" />
                Descartar
              </Button>
            </div>
          ))}
        </section>
      ) : null}
      {segmentId !== undefined && canEdit ? (
        <section className="speaker-assign" aria-label="Asignar este fragmento">
          <h3 className="eyebrow">Este fragmento lo dijo</h3>
          <ul className="assign-list">
            {others.map((entry) => (
              <li key={entry.id}>
                <button
                  type="button"
                  className="assign"
                  onClick={() =>
                    update.mutate(
                      { segmentId, speakerId: entry.id },
                      {
                        onSuccess: close,
                        onError: (cause) => notify.error("No pudimos reasignar el fragmento", messageOf(cause)),
                      },
                    )
                  }
                >
                  <SpeakerMark number={entry.number} label={entry.label} size="sm" />
                  <span>{entry.label}</span>
                </button>
              </li>
            ))}
            <li>
              <button
                type="button"
                className="assign"
                disabled={actions.create.isPending}
                onClick={async () => {
                  try {
                    const created = await actions.create.mutateAsync();
                    await update.mutateAsync({ segmentId, speakerId: created.id });
                    close();
                  } catch (cause) {
                    fail(cause);
                  }
                }}
              >
                <UserPlus size={16} aria-hidden="true" />
                <span>Otra persona</span>
              </button>
            </li>
          </ul>
        </section>
      ) : null}
    </div>
  );
}

export function SpeakerButton({ speaker, segmentId, variant = "full" }: Props) {
  const { can } = useMeetingContext();
  const [open, setOpen] = useState(false);
  const label = (
    <>
      {variant === "name" ? null : <SpeakerMark number={speaker.number} label={speaker.label} size="sm" />}
      {variant === "mark" ? null : (
        <span className="speaker-name" style={speakerStyle(speaker.number)}>
          {speaker.label}
        </span>
      )}
    </>
  );
  if (can === null) {
    return (
      <span className="speaker-button" data-static>
        {label}
      </span>
    );
  }
  return (
    <Popover open={open} onOpenChange={setOpen}>
      <PopoverTrigger className="speaker-button" aria-label={`Hablante ${speaker.label}: ver y cambiar el nombre`}>
        {label}
      </PopoverTrigger>
      <PopoverContent side="bottom" align="start" sideOffset={8} className="speaker-popover">
        <Content speaker={speaker} segmentId={segmentId} close={() => setOpen(false)} />
      </PopoverContent>
    </Popover>
  );
}

export function SpeakerById({
  id,
  segmentId,
  variant,
}: {
  id: number;
  segmentId?: number;
  variant?: Props["variant"];
}) {
  const { speakers } = useMeetingContext();
  const speaker = speakerOf(speakers, id);
  if (speaker === undefined) {
    return null;
  }
  return (
    <SpeakerButton
      speaker={speaker}
      {...(segmentId === undefined ? {} : { segmentId })}
      {...(variant === undefined ? {} : { variant })}
    />
  );
}
