import { ArrowUp, X } from "lucide-react";
import { useEffect, useRef, useState } from "react";
import { Button } from "@/components/Button.tsx";
import { Skeleton } from "@/components/Skeleton.tsx";
import { Failure } from "@/components/States.tsx";
import { notify } from "@/components/Toaster.tsx";
import { useMessages, useRunActions } from "@/features/agent/agent.api.ts";
import { RunCard } from "@/features/agent/RunCard.tsx";
import { useSlideActions } from "@/features/editor/editor.api.ts";
import { elementLabel } from "@/features/editor/editor.model.ts";
import { messageOf } from "@/lib/errors.ts";
import { limits } from "@/lib/limits.gen.ts";
import type { Presentation, Run, Selection } from "@/lib/types.ts";

type Props = {
  presentation: Presentation;
  live: Run | null;
  selection: Selection | null;
  onClearSelection: () => void;
  onRun: (run: Run) => void;
  onOpenSlide: (slideId: number) => void;
  draft: string;
  onDraft: (text: string) => void;
};

export function Conversation({
  presentation,
  live,
  selection,
  onClearSelection,
  onRun,
  onOpenSlide,
  draft,
  onDraft,
}: Props) {
  const messages = useMessages(presentation.id);
  const actions = useRunActions(presentation.id, onRun);
  const slideActions = useSlideActions(presentation.id);
  const end = useRef<HTMLDivElement | null>(null);
  const [sending, setSending] = useState(false);
  const canStart = presentation.can.start_run && (live === null || live.status !== "running");
  const items = messages.data ?? [];
  const progress = (live?.text.length ?? 0) + (live?.steps.length ?? 0) + items.length;

  useEffect(() => {
    if (progress >= 0) {
      end.current?.scrollIntoView({ block: "end", behavior: "smooth" });
    }
  }, [progress]);

  const selected = selection === null ? null : presentation.slides.find((slide) => slide.id === selection.slide_id);
  const selectedElement = selected?.elements.find((element) => element.id === selection?.element_id);

  const send = (text: string) => {
    const message = text.trim();
    if (message === "" || !canStart) {
      return;
    }
    setSending(true);
    actions.start.mutate(
      { message, selection, uploads: [] },
      {
        onSuccess: () => onDraft(""),
        onError: (error) => notify.error("No se pudo enviar", messageOf(error)),
        onSettled: () => setSending(false),
      },
    );
  };

  const cardFor = (run: Run, isLive: boolean) => (
    <RunCard
      run={run}
      presentation={presentation}
      live={isLive}
      busy={actions.confirm.isPending || actions.retry.isPending || slideActions.revert.isPending}
      onCancel={() =>
        actions.cancel.mutate(run.id, { onError: (error) => notify.error("No se pudo detener", messageOf(error)) })
      }
      onRetry={() =>
        actions.retry.mutate(run.id, { onError: (error) => notify.error("No se pudo reintentar", messageOf(error)) })
      }
      onConfirm={() =>
        actions.confirm.mutate(run.id, { onError: (error) => notify.error("No se pudo confirmar", messageOf(error)) })
      }
      onUndo={() =>
        run.revision_id !== null &&
        slideActions.revert.mutate(
          { revisionId: run.revision_id, revision: presentation.revision },
          { onError: (error) => notify.error("No se pudo deshacer", messageOf(error)) },
        )
      }
      onOffer={(offerId, accept) =>
        (accept ? actions.acceptOffer : actions.dismissOffer).mutate(offerId, {
          onError: (error) => notify.error("No se pudo guardar", messageOf(error)),
        })
      }
      onSuggestion={send}
      onOpenSlide={onOpenSlide}
    />
  );

  const liveInMessages = live !== null && items.some((message) => message.run?.id === live.id);
  const active = presentation.active_run;
  const waitingRun = live === null && active !== null && active.status === "awaiting_confirmation" ? active : null;

  return (
    <div className="chat">
      <div className="chat-scroll scroll-thin">
        {messages.isPending ? (
          <div className="chat-skeleton">
            <Skeleton height={44} radius={10} />
            <Skeleton height={96} radius={10} />
          </div>
        ) : messages.isError ? (
          <Failure error={messages.error} onRetry={() => messages.refetch()} compact />
        ) : items.length === 0 && live === null ? (
          <div className="chat-empty">
            <p className="chat-empty-title">Pídele cambios al agente</p>
            <p>Cambia textos, reordena, convierte una lista en tabla o agrega diapositivas con tus datos.</p>
            <div className="suggestions">
              {["Agrega una diapositiva con los riesgos", "Hazla más corta", "Cambia el tono a más formal"].map(
                (suggestion) => (
                  <button key={suggestion} type="button" className="chip" onClick={() => onDraft(suggestion)}>
                    {suggestion}
                  </button>
                ),
              )}
            </div>
          </div>
        ) : (
          <ol className="messages">
            {items.map((message) => (
              <li key={message.id} className="message" data-role={message.role}>
                {message.role === "user" ? (
                  <div className="bubble">
                    {message.selection === null ? null : (
                      <span className="bubble-ref">
                        Diapositiva{" "}
                        {presentation.slides.find((slide) => slide.id === message.selection?.slide_id)?.position ?? "·"}
                      </span>
                    )}
                    {message.text}
                  </div>
                ) : message.run === null ? (
                  <p className="run-text">{message.text}</p>
                ) : message.run.id === live?.id ? (
                  cardFor(live, true)
                ) : message.run.id === waitingRun?.id ? (
                  cardFor(waitingRun, false)
                ) : (
                  cardFor(message.run, false)
                )}
              </li>
            ))}
            {live !== null && !liveInMessages ? (
              <li className="message" data-role="assistant">
                {cardFor(live, true)}
              </li>
            ) : null}
          </ol>
        )}
        <div ref={end} />
      </div>
      <form
        className="chat-form"
        onSubmit={(event) => {
          event.preventDefault();
          send(draft);
        }}
      >
        {selection === null || selected === null || selected === undefined ? null : (
          <div className="selection-chip">
            <span>
              Diapositiva {selected.position}
              {selectedElement === undefined ? "" : ` · ${elementLabel(selectedElement)}`}
            </span>
            <button type="button" aria-label="Quitar selección" onClick={onClearSelection}>
              <X size={12} />
            </button>
          </div>
        )}
        <label className="sr-only" htmlFor="chat-input">
          Mensaje para el agente
        </label>
        <textarea
          id="chat-input"
          className="chat-input"
          rows={2}
          maxLength={limits.RunInput.message.maxLength}
          placeholder={canStart ? "Pide un cambio…" : "El agente está trabajando…"}
          disabled={!canStart}
          value={draft}
          onChange={(event) => onDraft(event.target.value)}
          onKeyDown={(event) => {
            if (event.key === "Enter" && !event.shiftKey) {
              event.preventDefault();
              send(draft);
            }
          }}
        />
        <Button
          type="submit"
          variant="primary"
          size="icon"
          aria-label="Enviar"
          disabled={!canStart || draft.trim() === ""}
          data-pending={sending || undefined}
        >
          <ArrowUp size={16} />
        </Button>
      </form>
    </div>
  );
}
