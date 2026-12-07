import { formatBytes, formatDuration } from "@/lib/time.model.ts";
import type { Limits } from "@/lib/types.ts";

export type FileVerdict = { ok: true } | { ok: false; reason: string };

export function extensionOf(name: string): string {
  const dot = name.lastIndexOf(".");
  return dot === -1 ? "" : name.slice(dot + 1).toLowerCase();
}

export function titleOf(name: string): string {
  const dot = name.lastIndexOf(".");
  return (dot > 0 ? name.slice(0, dot) : name).trim();
}

export function checkFile(file: { name: string; size: number }, limits: Limits["recording"]): FileVerdict {
  const extension = extensionOf(file.name);
  if (!limits.extensions.includes(extension)) {
    const allowed = limits.extensions.map((value) => value.toUpperCase()).join(", ");
    return {
      ok: false,
      reason: `El formato ${extension === "" ? "del archivo" : extension.toUpperCase()} no está permitido. Usa ${allowed}.`,
    };
  }
  if (file.size > limits.max_bytes) {
    return {
      ok: false,
      reason: `El archivo pesa ${formatBytes(file.size)} y el máximo es ${formatBytes(limits.max_bytes)}.`,
    };
  }
  return { ok: true };
}

export function limitsSummary(limits: Limits["recording"]): string {
  const formats = limits.extensions.map((value) => value.toUpperCase()).join(", ");
  return `${formats} · hasta ${formatDuration(limits.max_duration_ms)} y ${formatBytes(limits.max_bytes)}`;
}

export function acceptOf(limits: Limits["recording"]): string {
  return limits.extensions.map((value) => `.${value}`).join(",");
}
