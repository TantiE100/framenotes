import { useRef } from "react";
import { percent } from "@/features/meeting/timeline.model.ts";
import { useTimeEffect } from "@/features/meeting/usePlayer.tsx";

type Props = { values: number[]; durationMs: number; className?: string };

function pathOf(values: number[]): string {
  return values
    .map((value, index) => {
      const half = Math.max(2, value * 46);
      return `M${index + 0.5} ${50 - half}V${50 + half}`;
    })
    .join("");
}

export function Waveform({ values, durationMs, className }: Props) {
  const played = useRef<HTMLDivElement>(null);
  useTimeEffect((ms) => {
    played.current?.style.setProperty("--progress", `${percent(ms, durationMs)}%`);
  });
  const d = pathOf(values);
  const viewBox = `0 0 ${Math.max(values.length, 1)} 100`;
  return (
    <div className={["waveform", className].filter(Boolean).join(" ")} aria-hidden="true">
      <svg viewBox={viewBox} preserveAspectRatio="none" className="waveform-base" aria-hidden="true">
        <path d={d} />
      </svg>
      <div className="waveform-played" ref={played}>
        <svg viewBox={viewBox} preserveAspectRatio="none" aria-hidden="true">
          <path d={d} />
        </svg>
      </div>
    </div>
  );
}
