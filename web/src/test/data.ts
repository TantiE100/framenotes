import type {
  Account,
  Chapter,
  Clip,
  Meeting,
  MeetingRef,
  Notes,
  Scene,
  Segment,
  SpeakerDetail,
  Stage,
  StageProgress,
  Task,
} from "@/lib/types.ts";
import {
  type Line,
  onboardingWorkshop,
  prototypeDemo,
  quarterlyReview,
  retrospective,
  sprintClose,
  supplierInterview,
  weeklyFollowUp,
} from "@/test/scripts.ts";

export type Scenario = "rich" | "sparse" | "empty";

export type MediaKind = "landscape" | "vertical" | "audio";

export type Processing = { startedAt: number; stageMs: number; frozenStage: number | null };

export type MeetingRecord = {
  meeting: Meeting;
  segments: Segment[];
  speakers: SpeakerDetail[];
  scenes: Scene[];
  notes: Notes;
  clips: Clip[];
  media: MediaKind;
  processing: Processing | null;
};

export type World = {
  account: Account;
  records: MeetingRecord[];
  nextId: { segment: number; speaker: number; clip: number; scene: number; suggestion: number; meeting: number };
};

export const stageOrder: Stage[] = ["prepare", "diarize", "transcribe", "scenes", "notes"];

const minute = 60_000;
const day = 24 * 60 * minute;

function wordsOf(text: string) {
  return text.split(" ").filter(Boolean);
}

function buildSegments(lines: Line[], speakerIds: number[], firstId: number, pace: number, offset = 1200) {
  const segments: Segment[] = [];
  let cursor = offset;
  lines.forEach((line, index) => {
    const start = cursor;
    const words = wordsOf(line.text).map((text) => {
      const begin = cursor;
      cursor += Math.round((210 + text.length * 34) * pace);
      return { text, start_ms: begin, end_ms: cursor };
    });
    segments.push({
      id: firstId + index,
      speaker_id: speakerIds[line.speaker - 1] ?? speakerIds[0] ?? 0,
      start_ms: start,
      end_ms: cursor,
      text: line.text,
      edited: false,
      words,
    });
    cursor += Math.round((450 + ((index * 137) % 700)) * pace);
  });
  return segments;
}

function waveformOf(seed: number, length: number): number[] {
  return Array.from({ length }, (_, index) => {
    const phase = index / 7 + seed;
    const envelope = 0.5 + 0.5 * Math.sin(index / 19 + seed * 2.1);
    const detail = 0.5 + 0.5 * Math.sin(phase * 2.7) * Math.cos(phase * 1.3);
    const silence = Math.sin(index / 11 + seed) > 0.82 ? 0.12 : 1;
    return Math.round(Math.min(1, Math.max(0.04, envelope * detail * silence)) * 100) / 100;
  });
}

function allDone(): StageProgress[] {
  return stageOrder.map((name) => ({ name, state: "done" }));
}

type Spec = {
  id: number;
  title: string;
  ago: number;
  lines: Line[];
  speakerNames: Array<string | null>;
  media: MediaKind;
  hasSpeech?: boolean;
  scenes?: Array<{ at: number; description: string; text: string }>;
  summary?: string;
  chapters?: Array<{ at: number; title: string; summary: string; scene: number | null }>;
  decisions?: Array<{ at: number; text: string }>;
  tasks?: Array<{ at: number; text: string; owner: number | null; due?: [string, string] }>;
  failure?: { stage: Stage; message: string };
  processing?: Processing;
  suggestions?: Array<{ speaker: number; name: string; line: number }>;
  pace?: number;
  source?: "screen" | "camera" | "upload";
};

function ref(spec: Spec, now: number): MeetingRef {
  return { id: spec.id, title: spec.title, recorded_at: new Date(now - spec.ago).toISOString() };
}

export function createWorld(scenario: Scenario, now: number): World {
  const world: World = {
    account: { id: 1, name: "Lucía Rivas", email: "lucia@example.com" },
    records: [],
    nextId: { segment: 300, speaker: 20, clip: 1, scene: 30, suggestion: 5, meeting: 20 },
  };
  if (scenario === "empty") {
    return world;
  }
  const specs = scenario === "sparse" ? [richSpecs(now)[0] as Spec] : richSpecs(now);
  for (const spec of specs) {
    world.records.push(buildRecord(world, spec, now));
  }
  if (scenario === "rich") {
    attachFollowUps(world, now);
  }
  return world;
}

function richSpecs(now: number): Spec[] {
  return [
    {
      id: 7,
      pace: 2.4,
      title: "Revisión trimestral",
      ago: 2 * 60 * minute,
      lines: quarterlyReview,
      speakerNames: ["Lucía", "Martín", null],
      media: "landscape",
      source: "screen",
      suggestions: [{ speaker: 3, name: "Ana", line: 6 }],
      scenes: [
        {
          at: 0,
          description: "Diapositiva de título de la revisión del cuarto trimestre.",
          text: "Revisión trimestral\nResultados del Q4",
        },
        {
          at: 2,
          description: "Diapositiva con las cifras de ventas y la región norte por debajo de la meta.",
          text: "Ventas +12 por ciento\nRegión norte: 78 % de la meta",
        },
        {
          at: 8,
          description: "Gráfico de barras con la comparación de la campaña del norte contra el calendario previsto.",
          text: "Campaña norte\nOctubre previsto · Noviembre real",
        },
        {
          at: 12,
          description: "Tabla con el costo por envío de cada transportista.",
          text: "Costo por envío +8 %\nCambio de transportista",
        },
        {
          at: 17,
          description: "Propuesta de presupuesto del próximo año para marketing e inventario.",
          text: "Presupuesto 2027\nMarketing sin cambios · Inventario +15 %",
        },
        {
          at: 22,
          description: "Lista de pendientes de la reunión.",
          text: "Pendientes\nCalendario · Tarifa · Almacén",
        },
      ],
      summary:
        "Lucía presentó los resultados del cuarto trimestre: las ventas crecieron un 12 % impulsadas por los clientes recurrentes, pero la región norte quedó en el 78 % de la meta por una campaña que arrancó tarde. El equipo acordó mover esa campaña a enero con un calendario nuevo. También se vio que el costo por envío subió un 8 % por el cambio de transportista y se discutió el presupuesto del próximo año, a la espera del dato de capacidad del almacén del sur.",
      chapters: [
        {
          at: 0,
          title: "Resultados del trimestre",
          summary: "Ventas al alza y la región norte por debajo de la meta.",
          scene: 1,
        },
        {
          at: 12,
          title: "Costos logísticos",
          summary: "El costo por envío subió un 8 % por el cambio de transportista.",
          scene: 3,
        },
        {
          at: 17,
          title: "Presupuesto 2027",
          summary: "Marketing se mantiene, inventario sube un 15 % y falta validar el almacén.",
          scene: 4,
        },
      ],
      decisions: [
        { at: 11, text: "Mover la campaña del norte a enero." },
        { at: 20, text: "Revisar la capacidad del almacén antes de cerrar el presupuesto." },
      ],
      tasks: [
        {
          at: 10,
          text: "Preparar el nuevo calendario de la campaña.",
          owner: 3,
          due: ["2026-12-11", "para el viernes"],
        },
        {
          at: 16,
          text: "Dar seguimiento a la tarifa del transportista.",
          owner: 2,
          due: ["2026-12-14", "la semana próxima"],
        },
        { at: 20, text: "Pedir el dato de capacidad del almacén del sur.", owner: 1 },
      ],
    },
    {
      id: 8,
      title: "Planificación de la campaña del norte",
      ago: 5 * 60 * minute,
      lines: onboardingWorkshop,
      speakerNames: [null, null],
      media: "landscape",
      source: "screen",
      processing: { startedAt: now - 25_000, stageMs: 40_000, frozenStage: 2 },
      scenes: [
        { at: 0, description: "Portada del taller de planificación.", text: "Planificación\nCampaña norte" },
        { at: 2, description: "Cronograma de la campaña.", text: "Cronograma\nEnero · Febrero" },
      ],
      summary: "Se planificó la campaña del norte.",
      chapters: [{ at: 0, title: "Planificación", summary: "Cronograma de la campaña.", scene: 0 }],
    },
    {
      id: 9,
      title: "Seguimiento semanal",
      ago: 26 * 60 * minute,
      lines: weeklyFollowUp,
      speakerNames: ["Lucía", "Martín", "Ana"],
      media: "landscape",
      source: "screen",
      scenes: [
        {
          at: 0,
          description: "Tablero de pendientes de la semana.",
          text: "Pendientes\nCalendario · Tarifa · Almacén",
        },
        {
          at: 4,
          description: "Estado del calendario de la campaña.",
          text: "Calendario de la campaña\nFaltan dos tiendas",
        },
      ],
      summary:
        "Se revisaron los pendientes de la reunión anterior. La tarifa del transportista quedó cerrada con un 5 % de descuento, el calendario de la campaña está casi listo y el dato del almacén sigue bloqueado hasta que vuelva el encargado.",
      chapters: [
        {
          at: 0,
          title: "Estado de los pendientes",
          summary: "Tarifa cerrada, calendario casi listo y almacén bloqueado.",
          scene: 0,
        },
      ],
      decisions: [{ at: 5, text: "Retomar el dato del almacén cuando llegue el encargado." }],
      tasks: [{ at: 6, text: "Avanzar con los textos de la campaña.", owner: 3 }],
    },
    {
      id: 10,
      title: "Entrevista con proveedor",
      ago: 3 * day,
      lines: supplierInterview,
      speakerNames: ["Lucía", null],
      media: "audio",
      source: "upload",
      summary:
        "El proveedor explicó que trabaja con tres tramos de tarifa por volumen, revisados cada seis meses. Lucía enviará una propuesta escrita con los volúmenes proyectados.",
      chapters: [
        { at: 0, title: "Tarifas por volumen", summary: "Tres tramos de tarifa, revisión semestral.", scene: null },
      ],
      tasks: [
        {
          at: 4,
          text: "Enviar la propuesta escrita con los volúmenes proyectados.",
          owner: 1,
          due: ["2026-12-09", "esta semana"],
        },
      ],
    },
    {
      id: 11,
      title: "Demo del prototipo móvil",
      ago: 5 * day,
      lines: prototypeDemo,
      speakerNames: ["Lucía", "Martín"],
      media: "vertical",
      source: "camera",
      scenes: [
        {
          at: 0,
          description: "Pantalla de inicio de la aplicación con la lista de reuniones recientes.",
          text: "Reuniones recientes\nGrabar",
        },
        { at: 2, description: "Diálogo de permiso del micrófono.", text: "Permitir el micrófono" },
      ],
      summary:
        "Demostración del prototipo en el celular: pantalla de inicio, botón de grabar fijo y subida automática al recuperar la red.",
      chapters: [
        { at: 0, title: "Recorrido del prototipo", summary: "Inicio, botón de grabar y subida automática.", scene: 0 },
      ],
    },
    {
      id: 12,
      title: "Reunión sin voz",
      ago: 9 * day,
      lines: [],
      speakerNames: [],
      media: "landscape",
      hasSpeech: false,
      source: "screen",
      scenes: [{ at: 0, description: "Escritorio con una hoja de cálculo abierta.", text: "Presupuesto\nHoja 1" }],
    },
    {
      id: 13,
      title: "Cierre de sprint",
      ago: 12 * day,
      lines: sprintClose,
      speakerNames: ["Lucía", "Martín"],
      media: "landscape",
      source: "screen",
      failure: { stage: "scenes", message: "La IA no respondió a tiempo al describir las escenas." },
    },
    {
      id: 14,
      title: "Taller de incorporación",
      ago: 20 * day,
      lines: onboardingWorkshop,
      speakerNames: ["Lucía", "Martín"],
      media: "landscape",
      source: "upload",
      scenes: [
        {
          at: 0,
          description: "Agenda del taller de incorporación.",
          text: "Taller de incorporación\nSemana 1 · Semana 2",
        },
        { at: 3, description: "Guía única de incorporación.", text: "Una sola guía\nAccesos · Herramientas" },
      ],
      summary:
        "El taller recorrió las dos primeras semanas de una persona nueva: accesos y herramientas, y una tarea real acompañada.",
      chapters: [
        {
          at: 0,
          title: "Las dos primeras semanas",
          summary: "Accesos, herramientas y una tarea real acompañada.",
          scene: 0,
        },
      ],
      decisions: [{ at: 4, text: "Publicar la guía de incorporación la próxima semana." }],
    },
    {
      id: 15,
      title: "Retrospectiva de octubre",
      ago: 41 * day,
      lines: retrospective,
      speakerNames: ["Lucía", "Martín"],
      media: "audio",
      source: "upload",
      summary: "Se acordó probar la estimación por tamaño en lugar de por horas durante noviembre.",
      chapters: [{ at: 0, title: "Qué cambiar", summary: "Estimar por tamaño en lugar de por horas.", scene: null }],
      decisions: [{ at: 2, text: "Estimar por tamaño durante el próximo mes." }],
    },
  ];
}

function buildRecord(world: World, spec: Spec, now: number): MeetingRecord {
  const speakers: SpeakerDetail[] = spec.speakerNames.map((name, index) => {
    const id = world.nextId.speaker++;
    const number = index + 1;
    return {
      id,
      number,
      name,
      label: name ?? `Hablante ${number}`,
      segment_count: spec.lines.filter((line) => line.speaker === number).length,
      suggestions: [],
    };
  });
  const firstSegment = world.nextId.segment;
  const segments = buildSegments(
    spec.lines,
    speakers.map((speaker) => speaker.id),
    firstSegment,
    spec.pace ?? 3,
  );
  world.nextId.segment += spec.lines.length;
  for (const suggestion of spec.suggestions ?? []) {
    const speaker = speakers[suggestion.speaker - 1];
    const segment = segments[suggestion.line];
    if (speaker !== undefined && segment !== undefined) {
      speaker.suggestions.push({
        id: world.nextId.suggestion++,
        name: suggestion.name,
        at_ms: segment.start_ms,
        segment_id: segment.id,
      });
    }
  }
  const lastEnd = segments.at(-1)?.end_ms ?? 0;
  const duration = Math.max(lastEnd + 4000, spec.hasSpeech === false ? 62_000 : 20_000);
  const sceneAt = (index: number) => segments[index]?.start_ms ?? index * 6000;
  const scenes: Scene[] =
    spec.media === "audio"
      ? []
      : (spec.scenes ?? []).map((scene) => ({
          id: world.nextId.scene++,
          start_ms: scene.at === 0 ? 0 : sceneAt(scene.at),
          description: scene.description,
          visible_text: scene.text,
        }));
  const chapters: Chapter[] = (spec.chapters ?? []).map((chapter, index) => ({
    id: 40 + spec.id * 10 + index,
    title: chapter.title,
    summary: chapter.summary,
    start_ms: chapter.at === 0 ? 0 : sceneAt(chapter.at),
    scene_id: chapter.scene === null ? null : (scenes[chapter.scene]?.id ?? null),
  }));
  const tasks: Task[] = (spec.tasks ?? []).map((task, index) => {
    const owner = task.owner === null ? undefined : speakers[task.owner - 1];
    const ownerName = owner?.name ?? owner?.label;
    const segment = segments[task.at];
    return {
      id: 80 + spec.id * 4 + index,
      text: task.text,
      owner:
        owner === undefined || ownerName === undefined
          ? null
          : { key: `name:${ownerName.toLowerCase()}`, label: ownerName, speaker_id: owner.id },
      due_on: task.due?.[0] ?? null,
      due_text: task.due?.[1] ?? null,
      at_ms: segment?.start_ms ?? 0,
      segment_id: segment?.id ?? null,
      scene_id: null,
      done: false,
      done_at: null,
      meeting: ref(spec, now),
      follow_ups: [],
    };
  });
  const hasNotes = spec.summary !== undefined;
  const notes: Notes = {
    summary: hasNotes ? (spec.summary ?? null) : null,
    generated_at: hasNotes ? new Date(now - spec.ago + duration + 90_000).toISOString() : null,
    stale: false,
    chapters,
    decisions: (spec.decisions ?? []).map((decision, index) => {
      const segment = segments[decision.at];
      return {
        id: 12 + spec.id * 3 + index,
        text: decision.text,
        at_ms: segment?.start_ms ?? 0,
        segment_id: segment?.id ?? null,
        scene_id: null,
      };
    }),
    tasks,
  };
  const processing = spec.processing ?? null;
  const hasSpeech = spec.hasSpeech ?? true;
  const failure = spec.failure ?? null;
  const stages: StageProgress[] = allDone().map((stage) => {
    if (!hasSpeech && (stage.name === "transcribe" || stage.name === "notes")) {
      return { name: stage.name, state: "skipped" };
    }
    if (spec.media === "audio" && stage.name === "scenes") {
      return { name: stage.name, state: "skipped" };
    }
    return stage;
  });
  const failedIndex = failure === null ? -1 : stageOrder.indexOf(failure.stage);
  const meeting: Meeting = {
    id: spec.id,
    title: spec.title,
    recorded_at: new Date(now - spec.ago).toISOString(),
    created_at: new Date(now - spec.ago + duration + 20_000).toISOString(),
    source: spec.source ?? "upload",
    duration_ms: duration,
    has_video: spec.media !== "audio",
    width: spec.media === "audio" ? null : spec.media === "vertical" ? 1080 : 1920,
    height: spec.media === "audio" ? null : spec.media === "vertical" ? 1920 : 1080,
    has_speech: processing === null ? hasSpeech : null,
    status: failure !== null ? "failed" : processing !== null ? "processing" : "ready",
    stage: failure !== null ? failure.stage : processing !== null ? "transcribe" : null,
    stages:
      failure === null
        ? stages
        : stages.map((stage, index) => ({
            name: stage.name,
            state: index < failedIndex ? "done" : index === failedIndex ? "failed" : "pending",
          })),
    failure,
    waveform: waveformOf(spec.id, 320),
    speakers: speakers.map((speaker) => ({ id: speaker.id, number: speaker.number, label: speaker.label })),
    notes_stale: false,
    suggested_questions: hasNotes
      ? ["¿Qué cifra de ventas se mostró?", "¿Qué quedó pendiente y con quién?", "¿Qué se decidió sobre la campaña?"]
      : [],
    share_token: null,
    can: {
      retry: failure !== null,
      regenerate_notes: hasSpeech && failure === null && processing === null,
      edit_transcript: hasSpeech && processing === null,
      create_clip: hasSpeech && processing === null && spec.media !== "audio",
    },
  };
  return { meeting, segments, speakers, scenes, notes, clips: [], media: spec.media, processing };
}

function attachFollowUps(world: World, now: number) {
  const first = world.records.find((record) => record.meeting.id === 7);
  const follow = world.records.find((record) => record.meeting.id === 9);
  if (first === undefined || follow === undefined) {
    return;
  }
  const meeting = ref(
    { id: 9, title: follow.meeting.title, ago: now - Date.parse(follow.meeting.recorded_at) } as Spec,
    now,
  );
  const link = (index: number, line: number, status: "progressed" | "done" | "blocked", quote: string, id: number) => {
    const task = first.notes.tasks[index];
    const segment = follow.segments[line];
    if (task === undefined || segment === undefined) {
      return;
    }
    task.follow_ups.push({ id, status, quote, at_ms: segment.start_ms, segment_id: segment.id, meeting });
  };
  link(0, 2, "progressed", "El calendario de la campaña ya está casi listo, me faltan las fechas de dos tiendas.", 4);
  link(1, 1, "done", "La tarifa del transportista quedó cerrada con un descuento del 5 %.", 5);
  link(2, 4, "blocked", "Todavía no tenemos el dato del almacén, el encargado está de viaje hasta el jueves.", 6);
}

export function clipFrom(world: World, record: MeetingRecord, title: string, startMs: number, endMs: number): Clip {
  const clip: Clip = {
    id: world.nextId.clip++,
    title,
    start_ms: startMs,
    end_ms: endMs,
    status: "processing",
    failure: null,
    share_token: null,
    created_at: new Date().toISOString(),
  };
  record.clips.unshift(clip);
  return clip;
}
