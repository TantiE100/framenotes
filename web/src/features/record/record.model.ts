import type { Source } from "@/lib/types.ts";

export type RecordKind = Extract<Source, "screen" | "camera">;

const candidates = ["video/webm;codecs=vp9,opus", "video/webm;codecs=vp8,opus", "video/webm", "video/mp4"] as const;

export function pickMimeType(isSupported: (type: string) => boolean): string | undefined {
  return candidates.find((type) => isSupported(type));
}

export function extensionFor(mimeType: string): string {
  return mimeType.startsWith("video/mp4") ? "mp4" : "webm";
}

export function recordingName(kind: RecordKind, date: Date, mimeType: string): string {
  const pad = (value: number) => String(value).padStart(2, "0");
  const stamp = `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())} ${pad(date.getHours())}.${pad(date.getMinutes())}`;
  const label = kind === "screen" ? "Pantalla" : "Cámara";
  return `${label} ${stamp}.${extensionFor(mimeType)}`;
}

export function permissionMessage(name: string, kind: RecordKind): string {
  if (name === "NotAllowedError" || name === "SecurityError") {
    return kind === "screen"
      ? "No diste permiso para compartir la pantalla o el micrófono. Vuelve a intentarlo y acepta los permisos del navegador."
      : "No diste permiso para usar la cámara o el micrófono. Actívalos en el candado de la barra de direcciones.";
  }
  if (name === "NotFoundError" || name === "OverconstrainedError") {
    return kind === "screen"
      ? "No encontramos un micrófono para acompañar la grabación."
      : "No encontramos una cámara o un micrófono.";
  }
  if (name === "NotReadableError") {
    return "Otra aplicación está usando la cámara o el micrófono. Ciérrala e intenta de nuevo.";
  }
  if (name === "AbortError") {
    return "Se canceló la selección. Puedes volver a intentarlo.";
  }
  return "No pudimos iniciar la grabación. Intenta de nuevo.";
}

export function levelFromSamples(samples: Uint8Array): number {
  if (samples.length === 0) {
    return 0;
  }
  let sum = 0;
  for (const sample of samples) {
    const centered = (sample - 128) / 128;
    sum += centered * centered;
  }
  return Math.min(1, Math.sqrt(sum / samples.length) * 3);
}

export function supportsRecording(): { screen: boolean; camera: boolean; recorder: boolean } {
  const recorder = typeof MediaRecorder !== "undefined";
  const devices = typeof navigator !== "undefined" ? navigator.mediaDevices : undefined;
  return {
    recorder,
    camera: recorder && devices !== undefined && typeof devices.getUserMedia === "function",
    screen: recorder && devices !== undefined && typeof devices.getDisplayMedia === "function",
  };
}
