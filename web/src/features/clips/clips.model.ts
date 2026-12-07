import { limits } from "@/lib/limits.gen.ts";
import { formatDuration } from "@/lib/time.model.ts";
import type { Clip, Limits } from "@/lib/types.ts";

const titleLimit = limits.ClipInput.title;

export function rangeError(durationMs: number, clipLimits: Limits["clip"]): string | undefined {
  if (durationMs < clipLimits.min_duration_ms) {
    return `El clip debe durar al menos ${formatDuration(clipLimits.min_duration_ms)}. Estira la selección.`;
  }
  if (durationMs > clipLimits.max_duration_ms) {
    return `El clip puede durar hasta ${formatDuration(clipLimits.max_duration_ms)}. Acorta la selección.`;
  }
  return undefined;
}

export function titleError(title: string): string | undefined {
  const value = title.trim();
  if (value.length < titleLimit.minLength) {
    return "Escribe un título para el clip.";
  }
  if (value.length > titleLimit.maxLength) {
    return `El título puede tener hasta ${titleLimit.maxLength} caracteres.`;
  }
  return undefined;
}

export const titleMax = titleLimit.maxLength;

export function isPending(clips: Clip[]): boolean {
  return clips.some((clip) => clip.status === "processing");
}

export const clipStatusText: Record<Clip["status"], string> = {
  processing: "Generando el video",
  ready: "Listo",
  failed: "No se pudo generar",
};
