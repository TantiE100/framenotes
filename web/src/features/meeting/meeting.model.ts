import type { Meeting, MeetingSummary, Stage, StageProgress } from "@/lib/types.ts";

export const stageLabels: Record<Stage, string> = {
  prepare: "Preparando el video",
  diarize: "Separando hablantes",
  transcribe: "Transcribiendo",
  scenes: "Detectando escenas",
  notes: "Redactando notas",
};

export const stageNames: Record<Stage, string> = {
  prepare: "Preparar",
  diarize: "Separar hablantes",
  transcribe: "Transcribir",
  scenes: "Detectar escenas",
  notes: "Redactar notas",
};

export const stageOrder: Stage[] = ["prepare", "diarize", "transcribe", "scenes", "notes"];

export function stageFraction(stages: StageProgress[]): number {
  if (stages.length === 0) {
    return 0;
  }
  const settled = stages.filter((stage) => stage.state === "done" || stage.state === "skipped").length;
  const running = stages.some((stage) => stage.state === "running") ? 0.5 : 0;
  return Math.min(1, (settled + running) / stages.length);
}

export function stageFractionOf(stage: Stage | null): number {
  if (stage === null) {
    return 0;
  }
  return (stageOrder.indexOf(stage) + 0.5) / stageOrder.length;
}

export function stageDone(stages: StageProgress[], stage: Stage): boolean {
  const found = stages.find((entry) => entry.name === stage);
  return found?.state === "done" || found?.state === "skipped";
}

export function statusLine(meeting: Pick<MeetingSummary, "status" | "stage">): string | null {
  if (meeting.status === "processing") {
    return meeting.stage === null ? "Procesando" : stageLabels[meeting.stage];
  }
  return meeting.status === "failed" ? "No se pudo procesar" : null;
}

export function isFailed(meeting: Pick<Meeting, "status">): boolean {
  return meeting.status === "failed";
}

export function speakersLine(speakers: Array<{ label: string }>): string {
  const names = speakers.map((speaker) => speaker.label);
  if (names.length === 0) {
    return "Sin hablantes";
  }
  if (names.length === 1) {
    return names[0] ?? "";
  }
  return `${names.slice(0, -1).join(", ")} y ${names.at(-1)}`;
}
