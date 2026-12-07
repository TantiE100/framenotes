import type { UploadLimits } from "../../core/contract/types";
import { formatBytes, formatDuration } from "../../shared/format";

export function extensionOf(name: string): string {
  const dot = name.lastIndexOf(".");
  return dot === -1 ? "" : name.slice(dot + 1).toLowerCase();
}

export function formatsLabel(limits: UploadLimits): string {
  return limits.formats.map((format) => format.toUpperCase()).join(" o ");
}

export function describeLimits(limits: UploadLimits): string {
  const minutes = Math.round(limits.max_duration_ms / 60000);
  return `${formatsLabel(limits)}, hasta ${minutes} min y ${formatBytes(limits.max_bytes)}`;
}

export function validateFile(file: { name: string; size: number }, limits: UploadLimits): string | null {
  if (!limits.formats.includes(extensionOf(file.name))) {
    return `Solo se admiten archivos ${formatsLabel(limits)}.`;
  }
  if (file.size > limits.max_bytes) {
    return `El archivo pesa ${formatBytes(file.size)} y el máximo es ${formatBytes(limits.max_bytes)}.`;
  }
  if (file.size === 0) {
    return "El archivo está vacío.";
  }
  return null;
}

export function progressPercent(loaded: number, total: number): number {
  return total <= 0 ? 0 : Math.min(100, Math.floor((loaded / total) * 100));
}

export function durationLabel(limits: UploadLimits): string {
  return formatDuration(limits.max_duration_ms);
}
