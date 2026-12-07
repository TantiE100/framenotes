import { AlertTriangle, Check, Circle, Minus } from "lucide-react";
import { Spinner } from "@/components/Spinner.tsx";
import { stageNames } from "@/features/meeting/meeting.model.ts";
import type { Meeting, StageState } from "@/lib/types.ts";

const stateText: Record<StageState, string> = {
  pending: "En espera",
  running: "En curso",
  done: "Listo",
  skipped: "No aplica",
  failed: "Falló",
};

function StateIcon({ state }: { state: StageState }) {
  if (state === "running") return <Spinner />;
  if (state === "done") return <Check size={14} strokeWidth={2.5} aria-hidden="true" />;
  if (state === "failed") return <AlertTriangle size={14} aria-hidden="true" />;
  if (state === "skipped") return <Minus size={14} aria-hidden="true" />;
  return <Circle size={10} aria-hidden="true" />;
}

export function Processing({ meeting }: { meeting: Meeting }) {
  const ready = meeting.stages.filter(
    (stage) => stage.state === "done" && (stage.name === "prepare" || stage.name === "transcribe"),
  );
  return (
    <section className="processing" aria-label="Avance del procesamiento">
      <header className="processing-head">
        <h2 className="processing-title">Procesando la reunión</h2>
        <p className="processing-lead">
          Lo que ya está listo se muestra en cuanto existe
          {ready.length > 0 ? ": revisa el video y la transcripción mientras terminan las notas." : "."}
        </p>
      </header>
      <ol className="stages" aria-live="polite">
        {meeting.stages.map((stage, index) => (
          <li className="stage-row" key={stage.name} data-state={stage.state}>
            <span className="stage-icon">
              <StateIcon state={stage.state} />
            </span>
            <span
              className="stage-line"
              aria-hidden="true"
              data-last={index === meeting.stages.length - 1 || undefined}
            />
            <span className="stage-name">{stageNames[stage.name]}</span>
            <span className="stage-state">{stateText[stage.state]}</span>
          </li>
        ))}
      </ol>
    </section>
  );
}
