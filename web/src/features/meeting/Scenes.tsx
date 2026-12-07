import { ScanText } from "lucide-react";
import { useState } from "react";
import { AiMark } from "@/components/AiMark.tsx";
import { Skeleton } from "@/components/Skeleton.tsx";
import { Thumb } from "@/components/Thumb.tsx";
import { type MeetingSource, urls } from "@/features/meeting/source.model.ts";
import { sceneAt } from "@/features/meeting/timeline.model.ts";
import { usePlayer, usePlayerSelect } from "@/features/meeting/usePlayer.tsx";
import { formatClock } from "@/lib/time.model.ts";
import type { Scene } from "@/lib/types.ts";

type Props = { source: MeetingSource; scenes: Scene[]; loading: boolean; describing: boolean; pending: boolean };

export function Scenes({ source, scenes, loading, describing, pending }: Props) {
  const player = usePlayer();
  const currentId = usePlayerSelect((ms) => sceneAt(scenes, ms)?.id ?? null);
  const [picked, setPicked] = useState<{ id: number; at: number } | null>(null);
  const [lastCurrent, setLastCurrent] = useState(currentId);
  if (currentId !== lastCurrent) {
    setLastCurrent(currentId);
    setPicked(null);
  }
  const shownId = picked?.id ?? currentId ?? scenes[0]?.id ?? null;
  const shown = scenes.find((scene) => scene.id === shownId);

  if (loading) {
    return (
      <section className="scenes" aria-label="Escenas">
        <h2 className="section-title">Escenas</h2>
        <div className="scene-grid">
          {[0, 1, 2, 3].map((item) => (
            <Skeleton key={item} className="scene-skeleton" />
          ))}
        </div>
      </section>
    );
  }
  if (scenes.length === 0) {
    if (!pending) {
      return null;
    }
    return (
      <section className="scenes" aria-label="Escenas">
        <h2 className="section-title">Escenas</h2>
        <div className="scenes-pending">
          <div className="scene-grid">
            {[0, 1, 2, 3, 4].map((item) => (
              <Skeleton key={item} className="scene-skeleton" />
            ))}
          </div>
          <p className="scenes-pending-text">Las escenas aparecen aquí cuando termina la etapa «Detectar escenas».</p>
        </div>
      </section>
    );
  }
  return (
    <section className="scenes" aria-label="Escenas">
      <h2 className="section-title">
        Escenas <span className="section-count">{scenes.length}</span>
        {describing ? <span className="scenes-note">describiendo…</span> : null}
      </h2>
      <div className="scenes-body">
        <ul className="scene-grid scroll-thin">
          {scenes.map((scene) => (
            <li key={scene.id}>
              <button
                type="button"
                className="scene"
                data-current={scene.id === currentId || undefined}
                data-shown={scene.id === shownId || undefined}
                aria-label={`Escena del minuto ${formatClock(scene.start_ms)}`}
                aria-pressed={scene.id === shownId}
                onClick={() => {
                  setPicked({ id: scene.id, at: scene.start_ms });
                  player.seek(scene.start_ms);
                }}
              >
                <Thumb src={urls.sceneThumbnail(source, scene.id)} className="scene-thumb">
                  <span className="thumb-time">{formatClock(scene.start_ms)}</span>
                </Thumb>
              </button>
            </li>
          ))}
        </ul>
        {shown === undefined ? null : (
          <article className="scene-detail" aria-live="polite">
            <header className="scene-detail-head">
              <span className="time">{formatClock(shown.start_ms)}</span>
              <span className="eyebrow">Lo que se ve</span>
              <AiMark label="Descripción generada por IA a partir del cuadro" />
            </header>
            <p className="scene-description">{shown.description ?? "La IA todavía está describiendo esta escena."}</p>
            {shown.visible_text === null || shown.visible_text === "" ? null : (
              <div className="scene-text">
                <p className="scene-text-label">
                  <ScanText size={14} aria-hidden="true" />
                  Texto legible
                </p>
                <pre>{shown.visible_text}</pre>
              </div>
            )}
          </article>
        )}
      </div>
    </section>
  );
}
