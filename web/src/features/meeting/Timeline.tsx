import { useRef, useState } from "react";
import { Tip } from "@/components/Tip.tsx";
import { buildLanes, chapterAt, percent, timeFromFraction } from "@/features/meeting/timeline.model.ts";
import { usePlayer, usePlayerSelect, useTimeEffect } from "@/features/meeting/usePlayer.tsx";
import { Waveform } from "@/features/meeting/Waveform.tsx";
import { speakerColor } from "@/lib/speakers.model.ts";
import { formatClock } from "@/lib/time.model.ts";
import type { Chapter, Segment, SpeakerChip } from "@/lib/types.ts";

type Props = {
  durationMs: number;
  waveform: number[];
  segments: Segment[];
  speakers: SpeakerChip[];
  chapters: Chapter[];
};

export function Timeline({ durationMs, waveform, segments, speakers, chapters }: Props) {
  const player = usePlayer();
  const track = useRef<HTMLDivElement>(null);
  const playhead = useRef<HTMLSpanElement>(null);
  const [hover, setHover] = useState<number | null>(null);
  const dragging = useRef(false);
  const lanes = buildLanes(segments, speakers);
  const second = usePlayerSelect((ms) => Math.floor(ms / 1000));
  const chapter = usePlayerSelect((ms) => chapterAt(chapters, ms)?.id ?? null);
  const chapterTitle = chapters.find((entry) => entry.id === chapter)?.title ?? "\u00a0";

  useTimeEffect((ms) => {
    playhead.current?.style.setProperty("left", `${percent(ms, durationMs)}%`);
  });

  const fractionOf = (clientX: number) => {
    const box = track.current?.getBoundingClientRect();
    return box === undefined || box.width === 0 ? 0 : (clientX - box.left) / box.width;
  };

  return (
    <section className="timeline" aria-label="Línea de tiempo">
      <div className="timeline-marks">
        {chapters.map((entry) => (
          <Tip key={entry.id} label={entry.title}>
            <button
              type="button"
              className="chapter-mark"
              style={{ left: `${percent(entry.start_ms, durationMs)}%` }}
              aria-label={`Capítulo «${entry.title}», minuto ${formatClock(entry.start_ms)}`}
              onClick={() => player.seek(entry.start_ms)}
            />
          </Tip>
        ))}
      </div>
      <div
        ref={track}
        className="timeline-track"
        role="slider"
        tabIndex={0}
        aria-label="Posición en la reunión"
        aria-valuemin={0}
        aria-valuemax={Math.round(durationMs / 1000)}
        aria-valuenow={second}
        aria-valuetext={`${formatClock(second * 1000)} de ${formatClock(durationMs)}`}
        onPointerDown={(event) => {
          dragging.current = true;
          event.currentTarget.setPointerCapture(event.pointerId);
          player.seek(timeFromFraction(fractionOf(event.clientX), durationMs));
        }}
        onPointerMove={(event) => {
          const fraction = fractionOf(event.clientX);
          setHover(timeFromFraction(fraction, durationMs));
          if (dragging.current) {
            player.seek(timeFromFraction(fraction, durationMs));
          }
        }}
        onPointerUp={() => {
          dragging.current = false;
        }}
        onPointerLeave={() => setHover(null)}
        onKeyDown={(event) => {
          if (event.key === "Home") {
            event.preventDefault();
            player.seek(0);
          } else if (event.key === "End") {
            event.preventDefault();
            player.seek(durationMs);
          }
        }}
      >
        {waveform.length > 0 ? <Waveform values={waveform} durationMs={durationMs} className="timeline-wave" /> : null}
        <div className="lanes">
          {lanes.map((lane) => (
            <div className="lane" key={lane.speaker.id}>
              {lane.spans.map((span) => (
                <span
                  key={span.start}
                  className="lane-span"
                  style={{
                    left: `${percent(span.start, durationMs)}%`,
                    width: `${Math.max(0.3, percent(span.end - span.start, durationMs))}%`,
                    background: speakerColor(lane.speaker.number),
                  }}
                />
              ))}
            </div>
          ))}
        </div>
        <span className="playhead" ref={playhead} />
        {hover === null ? null : (
          <span className="hover-time" style={{ left: `${percent(hover, durationMs)}%` }}>
            {formatClock(hover)}
          </span>
        )}
      </div>
      <div className="timeline-foot">
        <span className="time">00:00</span>
        <span className="timeline-chapter">{chapterTitle}</span>
        <span className="time">{formatClock(durationMs)}</span>
      </div>
    </section>
  );
}
