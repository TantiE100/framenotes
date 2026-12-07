import { ChevronLeft, ChevronRight, Maximize2, Minimize2, MonitorPlay, X } from "lucide-react";
import { type ReactNode, useCallback, useEffect, useRef, useState } from "react";
import { Button } from "@/components/Button.tsx";
import { Tip } from "@/components/Tip.tsx";
import { direction, stepForKey, stepForSwipe, stepForTap, stepIndex } from "@/features/present/player.model.ts";
import { formatClock } from "@/lib/format.ts";
import type { Slide, Theme } from "@/lib/types.ts";
import { SlideProvider } from "@/slides/provider.tsx";
import { SlideView } from "@/slides/Slide.tsx";

type Props = {
  title: string;
  theme: Theme;
  slides: Slide[];
  imageUrl: (assetId: number) => string | null;
  presenter: boolean;
  onExit?: () => void;
  header?: ReactNode;
};

export function Player({ title, theme, slides, imageUrl, presenter, onExit, header }: Props) {
  const [index, setIndex] = useState(0);
  const [from, setFrom] = useState(0);
  const [notesMode, setNotesMode] = useState(false);
  const [fullscreen, setFullscreen] = useState(false);
  const [seconds, setSeconds] = useState(0);
  const touch = useRef<{ x: number; y: number } | null>(null);
  const total = slides.length;
  const slide = slides[index];
  const next = slides[index + 1];

  const go = useCallback(
    (step: Parameters<typeof stepIndex>[2]) => {
      setIndex((current) => {
        const target = stepIndex(current, total, step);
        setFrom(current);
        return target;
      });
    },
    [total],
  );

  const toggleFullscreen = useCallback(async () => {
    if (document.fullscreenElement !== null) {
      await document.exitFullscreen();
    } else {
      await document.documentElement.requestFullscreen().catch(() => undefined);
    }
  }, []);

  useEffect(() => {
    const onKey = (event: KeyboardEvent) => {
      const step = stepForKey(event.key);
      if (step !== null) {
        event.preventDefault();
        go(step);
        return;
      }
      if (event.key.toLowerCase() === "f") {
        void toggleFullscreen();
      } else if (event.key.toLowerCase() === "p" && presenter) {
        setNotesMode((value) => !value);
      } else if (event.key === "Escape" && !document.fullscreenElement) {
        onExit?.();
      }
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [go, onExit, presenter, toggleFullscreen]);

  useEffect(() => {
    const onChange = () => setFullscreen(document.fullscreenElement !== null);
    document.addEventListener("fullscreenchange", onChange);
    return () => document.removeEventListener("fullscreenchange", onChange);
  }, []);

  useEffect(() => {
    if (!notesMode) {
      return;
    }
    const timer = window.setInterval(() => setSeconds((value) => value + 1), 1000);
    return () => window.clearInterval(timer);
  }, [notesMode]);

  if (slide === undefined) {
    return null;
  }

  const view = (target: Slide, position: number, animate: boolean) => (
    <SlideView slide={target} theme={theme} index={position + 1} total={total} deckTitle={title} animate={animate} />
  );

  return (
    <SlideProvider imageUrl={imageUrl}>
      <div className="player" data-presenter={notesMode || undefined}>
        {header}
        <div className="player-progress" aria-hidden="true">
          <span style={{ width: `${((index + 1) / total) * 100}%` }} />
        </div>
        <div className="player-main">
          <div
            className="player-stage"
            onPointerDown={(event) => {
              touch.current = { x: event.clientX, y: event.clientY };
            }}
            onPointerUp={(event) => {
              const start = touch.current;
              touch.current = null;
              if (start === null) {
                return;
              }
              const swipe = stepForSwipe(event.clientX - start.x, event.clientY - start.y);
              if (swipe !== null) {
                go(swipe);
              } else if (Math.abs(event.clientX - start.x) < 8) {
                go(
                  stepForTap(
                    event.clientX - event.currentTarget.getBoundingClientRect().left,
                    event.currentTarget.clientWidth,
                  ),
                );
              }
            }}
          >
            <div
              className="player-slide"
              key={slide.id}
              data-transition={theme.transition}
              data-direction={direction(from, index)}
              role="region"
              aria-live="polite"
              aria-label={`Diapositiva ${index + 1} de ${total}`}
            >
              {view(slide, index, true)}
            </div>
          </div>
          {notesMode ? (
            <aside className="player-side" aria-label="Modo presentador">
              <div className="player-clock" role="timer">
                {formatClock(seconds)}
              </div>
              <div className="player-next">
                <span className="eyebrow">Siguiente</span>
                {next === undefined ? (
                  <p className="player-end">Es la última diapositiva.</p>
                ) : (
                  <div className="player-next-slide">{view(next, index + 1, false)}</div>
                )}
              </div>
              <div className="player-notes">
                <span className="eyebrow">Notas</span>
                <p>{slide.notes === "" ? "Sin notas en esta diapositiva." : slide.notes}</p>
              </div>
            </aside>
          ) : null}
        </div>
        <div className="player-controls" role="toolbar" aria-label="Controles">
          <Button
            size="icon"
            variant="ghost"
            aria-label="Anterior"
            disabled={index === 0}
            onClick={() => go("previous")}
          >
            <ChevronLeft size={18} />
          </Button>
          <span className="player-count" aria-live="off">
            {index + 1} / {total}
          </span>
          <Button
            size="icon"
            variant="ghost"
            aria-label="Siguiente"
            disabled={index === total - 1}
            onClick={() => go("next")}
          >
            <ChevronRight size={18} />
          </Button>
          <span className="player-spacer" />
          {presenter ? (
            <Tip label="Modo presentador (P)">
              <Button
                size="icon"
                variant="ghost"
                aria-label="Modo presentador"
                aria-pressed={notesMode}
                onClick={() => setNotesMode((value) => !value)}
              >
                <MonitorPlay size={18} />
              </Button>
            </Tip>
          ) : null}
          <Tip label="Pantalla completa (F)">
            <Button size="icon" variant="ghost" aria-label="Pantalla completa" onClick={() => void toggleFullscreen()}>
              {fullscreen ? <Minimize2 size={18} /> : <Maximize2 size={18} />}
            </Button>
          </Tip>
          {onExit === undefined ? null : (
            <Tip label="Salir (Esc)">
              <Button size="icon" variant="ghost" aria-label="Salir" onClick={onExit}>
                <X size={18} />
              </Button>
            </Tip>
          )}
        </div>
      </div>
    </SlideProvider>
  );
}
