import { limits as contract } from "@/lib/limits.gen.ts";
import type { Limits, Upload } from "@/lib/types.ts";

export type Attachment = {
  key: string;
  name: string;
  size: number;
  status: "uploading" | "done" | "error";
  upload: Upload | null;
  error: string | null;
};

export const promptMax = contract.PresentationInput.prompt.maxLength;

export const examplePrompts = [
  "Resultados de ventas del año para el directorio",
  "Defensa de mi proyecto de grado con el documento adjunto",
  "Propuesta comercial de un servicio para un cliente nuevo",
  "Clase de introducción a un tema para primer semestre",
];

export function extensionOf(name: string): string {
  const dot = name.lastIndexOf(".");
  return dot === -1 ? "" : name.slice(dot + 1).toLowerCase();
}

export function checkFile(file: { name: string; size: number }, attached: Attachment[], limits: Limits): string | null {
  const extension = extensionOf(file.name);
  const groups = [limits.sources, limits.datasets, limits.images];
  const group = groups.find((entry) => entry.extensions.includes(extension));
  if (group === undefined) {
    const all = [...new Set(groups.flatMap((entry) => entry.extensions))].map((entry) => entry.toUpperCase());
    return `Ese tipo de archivo no se puede usar. Prueba con ${all.slice(0, -1).join(", ")} o ${all.at(-1)}.`;
  }
  if (file.size > group.max_bytes) {
    return `Pesa más de ${Math.round(group.max_bytes / 1_048_576)} MB.`;
  }
  const same = attached.filter(
    (entry) => groups.find((candidate) => candidate.extensions.includes(extensionOf(entry.name))) === group,
  ).length;
  if (same >= group.max_count) {
    return `Ya adjuntaste el máximo de ${group.max_count} archivos de este tipo.`;
  }
  return null;
}

export function canSubmit(prompt: string, attachments: Attachment[], pending: boolean): boolean {
  const text = prompt.trim();
  return (
    !pending &&
    text.length >= contract.PresentationInput.prompt.minLength &&
    text.length <= promptMax &&
    attachments.every((entry) => entry.status === "done")
  );
}

export function uploadRefs(attachments: Attachment[]): Array<{ upload_id: number; sheet: null }> {
  return attachments.flatMap((entry) => (entry.upload === null ? [] : [{ upload_id: entry.upload.id, sheet: null }]));
}
