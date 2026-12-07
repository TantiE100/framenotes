import type { CSSProperties } from "react";
import { speakerColor, speakerInitial } from "@/lib/speakers.model.ts";

type Props = { number?: number; color?: string; label: string; size?: "sm" | "md" | "lg" };

export function speakerStyle(number: number): CSSProperties {
  return { "--speaker": speakerColor(number) } as CSSProperties;
}

export function SpeakerMark({ number = 1, color, label, size = "md" }: Props) {
  const style = { "--speaker": color ?? speakerColor(number) } as CSSProperties;
  return (
    <span className="speaker-mark" data-size={size} style={style} aria-hidden="true">
      {speakerInitial(label)}
    </span>
  );
}
