import { Check, CircleAlert, Loader2, RotateCcw, Square, Undo2 } from "lucide-react";
import { Button } from "@/components/Button.tsx";
import type { Presentation, Run } from "@/lib/types.ts";

const toolLabels: Record<Run["steps"][number]["tool"], string> = {
  read_source: "Leer fuente",
  search_sources: "Buscar en fuentes",
  query_data: "Consultar datos",
  calculate: "Calcular",
  set_outline: "Esquema",
  create_slide: "Crear diapositiva",
  update_slide: "Cambiar diapositiva",
  set_layout: "Cambiar diseño",
  move_slide: "Mover diapositiva",
  delete_slides: "Eliminar diapositivas",
  apply_template: "Aplicar plantilla",
  propose_preference: "Preferencia",
  ask_confirmation: "Confirmación",
  suggest_next: "Siguientes pasos",
};

type Props = {
  run: Run;
  presentation: Presentation;
  live: boolean;
  busy: boolean;
  onCancel: () => void;
  onRetry: () => void;
  onConfirm: () => void;
  onUndo: () => void;
  onOffer: (offerId: number, accept: boolean) => void;
  onSuggestion: (text: string) => void;
  onOpenSlide: (slideId: number) => void;
};

export function RunCard({
  run,
  presentation,
  live,
  busy,
  onCancel,
  onRetry,
  onConfirm,
  onUndo,
  onOffer,
  onSuggestion,
  onOpenSlide,
}: Props) {
  const created = new Set(run.slide_ids);
  const position = (slideId: number) => presentation.slides.find((slide) => slide.id === slideId)?.position;
  const touched = run.slide_ids
    .map(position)
    .filter((value): value is number => value !== undefined)
    .sort((a, b) => a - b);
  return (
    <div className="run" data-status={run.status}>
      {run.text === "" ? null : <p className="run-text">{run.text}</p>}
      {run.outline === null || !live ? null : (
        <ol className="outline" aria-label="Esquema propuesto">
          {run.outline.slides.map((entry) => {
            const done = presentation.slides.some(
              (slide) => slide.position === entry.position && created.has(slide.id),
            );
            return (
              <li key={entry.position} data-done={done || undefined}>
                <span className="outline-mark">{done ? <Check size={11} /> : entry.position}</span>
                {entry.title}
              </li>
            );
          })}
        </ol>
      )}
      {run.steps.length === 0 ? null : (
        <ul className="steps" aria-label="Pasos del agente">
          {run.steps.map((step) => (
            <li key={step.id} data-status={step.status} className="step">
              <span className="step-icon">
                {step.status === "running" ? (
                  <Loader2 size={13} className="spin" />
                ) : step.status === "done" ? (
                  <Check size={13} />
                ) : (
                  <CircleAlert size={13} />
                )}
              </span>
              <span className="step-summary">{step.summary}</span>
              <span className="step-tool">{toolLabels[step.tool]}</span>
              {step.error === null ? null : <span className="step-error">{step.error}</span>}
            </li>
          ))}
        </ul>
      )}
      {run.applied_preferences.length === 0 ? null : (
        <p className="run-applied">
          <span className="eyebrow">Apliqué tus preferencias</span>
          {run.applied_preferences.map((preference) => preference.text).join(" · ")}
        </p>
      )}
      {touched.length === 0 || live ? null : (
        <div className="run-slides">
          <span className="eyebrow">Cambió</span>
          {run.slide_ids.map((slideId) => {
            const place = position(slideId);
            return place === undefined ? null : (
              <button key={slideId} type="button" className="slide-chip" onClick={() => onOpenSlide(slideId)}>
                {place}
              </button>
            );
          })}
        </div>
      )}
      {run.confirmation === null || run.status !== "awaiting_confirmation" ? null : (
        <div className="confirmation" role="group" aria-label="Confirmación">
          <p>{run.confirmation.summary}</p>
          <div className="row">
            <Button variant="primary" size="sm" disabled={busy} onClick={onConfirm}>
              Confirmar cambios
            </Button>
            <Button size="sm" variant="ghost" disabled={busy} onClick={onCancel}>
              Cancelar
            </Button>
          </div>
        </div>
      )}
      {run.offer === null || run.offer.status !== "pending" ? null : (
        <div className="offer" role="group" aria-label="Preferencia sugerida">
          <p>
            <span className="eyebrow">¿Recordarlo?</span>
            {run.offer.text}
          </p>
          <div className="row">
            <Button size="sm" variant="secondary" onClick={() => onOffer(run.offer?.id ?? 0, true)}>
              Recordar
            </Button>
            <Button size="sm" variant="ghost" onClick={() => onOffer(run.offer?.id ?? 0, false)}>
              No
            </Button>
          </div>
        </div>
      )}
      {run.offer?.status === "accepted" ? <p className="run-note">Guardado en tus preferencias.</p> : null}
      {run.failure === null ? null : (
        <div className="run-failure" role="alert">
          <CircleAlert size={16} aria-hidden="true" />
          <p>{run.failure.error}</p>
          <Button size="sm" onClick={onRetry} disabled={busy}>
            <RotateCcw size={14} aria-hidden="true" />
            Reintentar
          </Button>
        </div>
      )}
      {run.status === "running" ? (
        <div className="row run-live">
          <span className="run-progress" role="status">
            <Loader2 size={14} className="spin" aria-hidden="true" />
            {run.kind === "generate" && run.slide_ids.length > 0
              ? `Armando · ${run.slide_ids.length} listas`
              : "Trabajando"}
          </span>
          <Button size="sm" variant="ghost" onClick={onCancel}>
            <Square size={12} aria-hidden="true" />
            Detener
          </Button>
        </div>
      ) : null}
      {run.status === "completed" && run.can_undo && run.revision_id !== null ? (
        <div className="row">
          <Button size="sm" variant="ghost" disabled={busy} onClick={onUndo}>
            <Undo2 size={14} aria-hidden="true" />
            Deshacer
          </Button>
        </div>
      ) : null}
      {run.suggestions.length === 0 || run.status !== "completed" ? null : (
        <div className="suggestions">
          {run.suggestions.map((suggestion) => (
            <button key={suggestion} type="button" className="chip" onClick={() => onSuggestion(suggestion)}>
              {suggestion}
            </button>
          ))}
        </div>
      )}
    </div>
  );
}
