import { Check, RefreshCw } from "lucide-react";
import { AiMark } from "@/components/AiMark.tsx";
import { Button } from "@/components/Button.tsx";
import { Skeleton } from "@/components/Skeleton.tsx";
import { Empty, Failure } from "@/components/States.tsx";
import { Thumb } from "@/components/Thumb.tsx";
import { TimeChip } from "@/components/TimeChip.tsx";
import { notify } from "@/components/Toaster.tsx";
import { useMeetingContext } from "@/features/meeting/context.tsx";
import type { ViewNotes } from "@/features/meeting/meeting.api.ts";
import { useRegenerate, useRetry } from "@/features/meeting/meeting.api.ts";
import { Processing } from "@/features/meeting/Processing.tsx";
import { urls } from "@/features/meeting/source.model.ts";
import { usePlayerSelect } from "@/features/meeting/usePlayer.tsx";
import { currentChapterId, isOwnerTask } from "@/features/notes/notes.model.ts";
import { SpeakerById } from "@/features/speakers/Speaker.tsx";
import { TaskItem } from "@/features/tasks/TaskItem.tsx";
import { messageOf } from "@/lib/errors.ts";
import { formatDue } from "@/lib/time.model.ts";
import type { SharedTask } from "@/lib/types.ts";

type Props = { notes: ViewNotes | undefined; loading: boolean; error: unknown; onRetryLoad: () => void };

function GuestTask({ task, onSeek }: { task: SharedTask; onSeek: (ms: number) => void }) {
  return (
    <li className="task" data-done={task.done || undefined}>
      <span className="check" data-checked={task.done || undefined} aria-hidden="true">
        {task.done ? <Check size={14} strokeWidth={2.5} /> : null}
      </span>
      <div className="task-body">
        <p className="task-text">{task.text}</p>
        <p className="task-meta">
          {task.owner === null ? null : <span className="task-owner">{task.owner.label}</span>}
          {task.due_on !== null || task.due_text !== null ? (
            <span className="task-due">
              {task.due_text ?? ""}
              {task.due_on === null ? "" : ` · ${formatDue(task.due_on)}`}
            </span>
          ) : null}
          <TimeChip ms={task.at_ms} onSeek={onSeek} />
        </p>
      </div>
    </li>
  );
}

function Section({ title, children, ai = true }: { title: string; children: React.ReactNode; ai?: boolean }) {
  return (
    <section className="notes-section" aria-label={title}>
      <h2 className="notes-heading">
        {title}
        {ai ? <AiMark /> : null}
      </h2>
      {children}
    </section>
  );
}

export function Notes({ notes, loading, error, onRetryLoad }: Props) {
  const { source, meeting, can, seek } = useMeetingContext();
  const owner = meeting.owner;
  const meetingId = source.kind === "owner" ? source.id : 0;
  const regenerate = useRegenerate(meetingId);
  const retry = useRetry(meetingId);
  const chapters = notes?.chapters ?? [];
  const activeChapter = usePlayerSelect((ms) => currentChapterId(chapters, ms));
  const play = (ms: number) => seek(ms, { play: true });

  if (meeting.has_speech === false) {
    return (
      <Empty
        title="No se detectó voz en esta grabación"
        text="Sin voz no hay transcripción ni notas. El video y las escenas, si las hay, siguen disponibles."
      />
    );
  }
  if (owner !== null && owner.status === "failed" && owner.failure !== null) {
    return (
      <div className="notes">
        <Failure
          title={`Falló en la etapa «${owner.failure.stage}»`}
          error={new Error(owner.failure.message)}
          {...(owner.can.retry
            ? {
                onRetry: () =>
                  retry.mutate(undefined, {
                    onError: (cause) => notify.error("No pudimos reintentar", messageOf(cause)),
                  }),
              }
            : {})}
        />
        {notes !== undefined && notes.summary !== null ? null : (
          <p className="notes-note">
            La transcripción sigue disponible si ya estaba lista. Puedes reintentar desde la etapa que falló o borrar la
            reunión.
          </p>
        )}
      </div>
    );
  }
  if (owner !== null && owner.status === "processing" && notes?.generated_at == null) {
    return <Processing meeting={owner} />;
  }
  if (loading) {
    return (
      <div className="notes" role="status" aria-label="Cargando las notas">
        <Skeleton width={96} height={14} />
        {[100, 96, 88, 60].map((width) => (
          <Skeleton key={width} width={`${width}%`} height={18} />
        ))}
        <Skeleton height={72} />
        <Skeleton height={72} />
      </div>
    );
  }
  if (error !== null && error !== undefined) {
    return <Failure error={error} onRetry={onRetryLoad} title="No pudimos cargar las notas" />;
  }
  if (notes === undefined || notes.generated_at === null) {
    return (
      <Empty
        title="Las notas todavía no existen"
        text="Cuando la IA termine de redactarlas, el resumen, los capítulos, las decisiones y las tareas aparecen aquí."
        {...(can?.regenerate_notes
          ? {
              action: (
                <Button
                  variant="primary"
                  disabled={regenerate.isPending}
                  onClick={() =>
                    regenerate.mutate(undefined, {
                      onError: (cause) => notify.error("No pudimos redactar las notas", messageOf(cause)),
                    })
                  }
                >
                  <RefreshCw size={16} aria-hidden="true" />
                  Redactar las notas
                </Button>
              ),
            }
          : {})}
      />
    );
  }

  return (
    <div className="notes">
      {meeting.owner?.notes_stale && can?.regenerate_notes ? (
        <div className="stale" role="status">
          <p>Corregiste la transcripción después de redactar estas notas. Pueden estar desactualizadas.</p>
          <Button
            size="sm"
            disabled={regenerate.isPending}
            onClick={() =>
              regenerate.mutate(undefined, {
                onSuccess: () => notify.info("Redactando las notas de nuevo"),
                onError: (cause) => notify.error("No pudimos regenerar las notas", messageOf(cause)),
              })
            }
          >
            <RefreshCw size={14} aria-hidden="true" />
            Regenerar
          </Button>
        </div>
      ) : null}

      <Section title="Resumen">
        <p className="summary">{notes.summary}</p>
      </Section>

      <Section title="Capítulos">
        {chapters.length === 0 ? (
          <p className="notes-none">No se marcaron capítulos.</p>
        ) : (
          <ol className="chapters stagger">
            {chapters.map((chapter, index) => (
              <li key={chapter.id} style={{ "--index": index } as React.CSSProperties}>
                <button
                  type="button"
                  className="chapter"
                  data-active={chapter.id === activeChapter || undefined}
                  onClick={() => play(chapter.start_ms)}
                >
                  {meeting.has_video && chapter.scene_id !== null ? (
                    <Thumb src={urls.sceneThumbnail(source, chapter.scene_id)} className="chapter-thumb" />
                  ) : null}
                  <span className="chapter-body">
                    <span className="chapter-head">
                      <TimeChip ms={chapter.start_ms} />
                      <span className="chapter-title">{chapter.title}</span>
                    </span>
                    <span className="chapter-summary">{chapter.summary}</span>
                  </span>
                </button>
              </li>
            ))}
          </ol>
        )}
      </Section>

      <Section title="Decisiones">
        {notes.decisions.length === 0 ? (
          <p className="notes-none">No hubo decisiones en esta reunión.</p>
        ) : (
          <ul className="decisions">
            {notes.decisions.map((decision) => (
              <li className="decision" key={decision.id}>
                <span className="decision-mark" aria-hidden="true" />
                <p className="decision-text">{decision.text}</p>
                <TimeChip ms={decision.at_ms} onSeek={play} />
              </li>
            ))}
          </ul>
        )}
      </Section>

      <Section title="Tareas">
        {notes.tasks.length === 0 ? (
          <p className="notes-none">No hubo tareas en esta reunión.</p>
        ) : (
          <ul className="task-list">
            {notes.tasks.map((task, index) =>
              isOwnerTask(task) ? (
                <TaskItem
                  key={task.id}
                  task={task}
                  index={index}
                  showMeeting={false}
                  onSeek={play}
                  {...(task.owner?.speaker_id == null
                    ? {}
                    : { speakerSlot: <SpeakerById id={task.owner.speaker_id} variant="full" /> })}
                />
              ) : (
                <GuestTask key={task.id} task={task} onSeek={play} />
              ),
            )}
          </ul>
        )}
      </Section>
    </div>
  );
}
