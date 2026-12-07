import { delay, HttpResponse, http } from "msw";
import { formatClock } from "@/lib/time.model.ts";
import type { Meeting, MeetingRef, SearchHit, SpeakerDetail, Stage, StageProgress, Task } from "@/lib/types.ts";
import { clipFrom, createWorld, type MeetingRecord, type Scenario, stageOrder, type World } from "@/test/data.ts";
import { slideSvg } from "@/test/scenes.ts";
import { vttOf } from "@/test/vtt.ts";

export type Chaos = { delay: number; failing: string[] };

export type Mock = {
  world: World;
  signedIn: boolean;
  chaos: Chaos;
  shares: Map<string, { meetingId: number; clipId: number | null }>;
  startedAt: number;
};

export function createMock(scenario: Scenario, signedIn: boolean, chaos: Chaos = { delay: 0, failing: [] }): Mock {
  const now = Date.now();
  const mock: Mock = { world: createWorld(scenario, now), signedIn, chaos, shares: new Map(), startedAt: now };
  const first = mock.world.records.find((record) => record.meeting.id === 7);
  if (first !== undefined) {
    const ready = clipFrom(mock.world, first, "Calendario de la campaña", 33_000, 52_000);
    ready.status = "ready";
    ready.share_token = "clip-demo";
    const rendering = clipFrom(mock.world, first, "Costo por envío", 118_000, 140_000);
    rendering.status = "processing";
    first.meeting.share_token = "revision-demo";
    mock.shares.set("revision-demo", { meetingId: 7, clipId: null });
    mock.shares.set("clip-demo", { meetingId: 7, clipId: ready.id });
  }
  return mock;
}

const pathOf = (path: string) => `/api${path}`;

function failure(status: number, code: string, error: string, field?: string, headers?: Record<string, string>) {
  return HttpResponse.json(field === undefined ? { error, code } : { error, code, field }, { status, headers });
}

const invalidSession = () => failure(401, "invalid_session", "Tu sesión no es válida. Vuelve a iniciar sesión.");
const meetingMissing = () => failure(404, "meeting_not_found", "No encontramos esta reunión.");
const shareMissing = () => failure(404, "share_link_invalid", "Este link no está disponible.");

function fold(text: string): string {
  return Array.from(text)
    .map((char) => char.normalize("NFD").charAt(0).toLowerCase())
    .join("");
}

function highlightsOf(text: string, query: string) {
  const haystack = fold(text);
  const needle = fold(query);
  const found: Array<{ start: number; end: number }> = [];
  let from = 0;
  for (;;) {
    const at = haystack.indexOf(needle, from);
    if (at === -1) {
      break;
    }
    found.push({ start: at, end: at + needle.length });
    from = at + needle.length;
  }
  return found;
}

function progressOf(record: MeetingRecord): { stages: StageProgress[]; current: number; ready: boolean } {
  const processing = record.processing;
  if (processing === null) {
    return { stages: record.meeting.stages, current: -1, ready: true };
  }
  const frozen = processing.frozenStage;
  const elapsed = Date.now() - processing.startedAt;
  const index = frozen ?? Math.floor(elapsed / processing.stageMs);
  if (frozen === null && index >= stageOrder.length) {
    record.processing = null;
    record.meeting.status = "ready";
    record.meeting.stage = null;
    record.meeting.has_speech = true;
    record.meeting.stages = stageOrder.map((name) => ({ name, state: "done" }));
    record.meeting.can = { retry: false, regenerate_notes: true, edit_transcript: true, create_clip: true };
    return { stages: record.meeting.stages, current: -1, ready: true };
  }
  const stages: StageProgress[] = stageOrder.map((name, position) => ({
    name,
    state: position < index ? "done" : position === index ? "running" : "pending",
  }));
  record.meeting.status = "processing";
  record.meeting.stage = stageOrder[index] ?? null;
  record.meeting.stages = stages;
  return { stages, current: index, ready: false };
}

function stageDone(record: MeetingRecord, stage: Stage): boolean {
  const { stages } = progressOf(record);
  const found = stages.find((entry) => entry.name === stage);
  return found?.state === "done" || found?.state === "skipped";
}

function refOf(record: MeetingRecord): MeetingRef {
  return { id: record.meeting.id, title: record.meeting.title, recorded_at: record.meeting.recorded_at };
}

function allTasks(world: World): Task[] {
  return world.records.flatMap((record) => record.notes.tasks);
}

function summaryOf(record: MeetingRecord) {
  progressOf(record);
  const { id, title, recorded_at, duration_ms, has_video, status, stage, speakers } = record.meeting;
  return { id, title, recorded_at, duration_ms, has_video, status, stage, speakers };
}

function slideOf(record: MeetingRecord, sceneId: number | null): string {
  const scene = record.scenes.find((entry) => entry.id === sceneId) ?? record.scenes[0];
  const text = scene?.visible_text ?? record.meeting.title;
  return slideSvg(scene?.id ?? record.meeting.id, text, record.media);
}

function svg(body: string) {
  return new HttpResponse(body, { headers: { "Content-Type": "image/svg+xml", "Cache-Control": "max-age=60" } });
}

function citationsFor(record: MeetingRecord, question: string) {
  const lower = fold(question);
  const marker = (ms: number) => `[${record.meeting.title} · ${formatClock(ms)}]`;
  const segment = (index: number) => record.segments[index];
  const scene = record.scenes[1] ?? record.scenes[0];
  if (lower.includes("error")) {
    return { kind: "error" as const };
  }
  if (lower.includes("marca") || lower.includes("cambia") || lower.includes("borra")) {
    return {
      kind: "text" as const,
      parts: [
        "Solo puedo consultar tus reuniones, no puedo cambiar tareas, nombres ni notas. Puedes marcar una tarea como hecha desde la pantalla de Pendientes.",
      ],
      citations: [],
    };
  }
  const sales = segment(2);
  if ((lower.includes("cifra") || lower.includes("ventas") || lower.includes("pantalla")) && sales !== undefined) {
    const at = scene?.start_ms ?? sales.start_ms;
    return {
      kind: "text" as const,
      parts: [
        `En pantalla se mostró que las ventas crecieron un 12 % y que la región norte quedó en el 78 % de la meta ${marker(at)}. `,
        `Lucía lo comentó en voz alta poco después: el crecimiento vino sobre todo de los clientes recurrentes ${marker(sales.start_ms)}.`,
      ],
      citations: [
        { marker: marker(at), at_ms: at, scene_id: scene?.id ?? null },
        { marker: marker(sales.start_ms), at_ms: sales.start_ms, scene_id: null },
      ],
    };
  }
  const calendar = segment(10);
  const tariff = segment(16);
  if (
    (lower.includes("pendiente") || lower.includes("tarea") || lower.includes("quedo")) &&
    calendar !== undefined &&
    tariff !== undefined
  ) {
    return {
      kind: "text" as const,
      parts: [
        `Quedaron dos pendientes con responsable. Ana prepara el nuevo calendario de la campaña del norte para el viernes ${marker(calendar.start_ms)}. `,
        `Martín da seguimiento a la tarifa del transportista y la trae la semana próxima ${marker(tariff.start_ms)}.`,
      ],
      citations: [
        { marker: marker(calendar.start_ms), at_ms: calendar.start_ms, scene_id: null },
        { marker: marker(tariff.start_ms), at_ms: tariff.start_ms, scene_id: null },
      ],
    };
  }
  const decision = segment(8);
  if (decision !== undefined && (lower.includes("decid") || lower.includes("campana") || lower.includes("norte"))) {
    return {
      kind: "text" as const,
      parts: [
        `Se decidió mover la campaña del norte a enero, cuando el inventario esté repuesto ${marker(decision.start_ms)}.`,
      ],
      citations: [{ marker: marker(decision.start_ms), at_ms: decision.start_ms, scene_id: null }],
    };
  }
  return {
    kind: "text" as const,
    parts: ["No encontré eso en tus reuniones."],
    citations: [],
  };
}

function streamAnswer(record: MeetingRecord, question: string) {
  const encoder = new TextEncoder();
  const plan = citationsFor(record, question);
  const frame = (event: string, data: unknown) => encoder.encode(`event: ${event}\ndata: ${JSON.stringify(data)}\n\n`);
  const stream = new ReadableStream<Uint8Array>({
    async start(controller) {
      await new Promise((resolve) => setTimeout(resolve, 350));
      if (plan.kind === "error") {
        controller.enqueue(
          frame("error", {
            error: "La IA no pudo responder en este momento. Intenta de nuevo.",
            code: "ai_unavailable",
          }),
        );
        controller.close();
        return;
      }
      for (const part of plan.parts) {
        for (const citation of plan.citations) {
          if (part.includes(citation.marker)) {
            controller.enqueue(
              frame("citation", {
                marker: citation.marker,
                meeting_id: record.meeting.id,
                meeting_title: record.meeting.title,
                at_ms: citation.at_ms,
                scene_id: citation.scene_id,
              }),
            );
          }
        }
        const words = part.split(/(?<= )/);
        for (let index = 0; index < words.length; index += 3) {
          controller.enqueue(frame("delta", { text: words.slice(index, index + 3).join("") }));
          await new Promise((resolve) => setTimeout(resolve, 45));
        }
      }
      controller.enqueue(frame("done", {}));
      controller.close();
    },
  });
  return new HttpResponse(stream, { headers: { "Content-Type": "text/event-stream", "Cache-Control": "no-store" } });
}

function ownersOf(tasks: Task[]) {
  const owners = new Map<string, { key: string; label: string; open_count: number }>();
  for (const task of tasks) {
    if (task.owner === null || task.done) {
      continue;
    }
    const entry = owners.get(task.owner.key) ?? { key: task.owner.key, label: task.owner.label, open_count: 0 };
    entry.open_count += 1;
    owners.set(task.owner.key, entry);
  }
  return [...owners.values()];
}

export function createHandlers(getMock: () => Mock) {
  const mock = () => getMock();
  const guard = async (path: string, options: { auth?: boolean } = {}) => {
    const current = mock();
    if (current.chaos.delay > 0) {
      await delay(current.chaos.delay);
    }
    if (current.chaos.failing.some((name) => path.includes(name))) {
      return failure(500, "internal_error", "Ocurrió un error inesperado. Intenta de nuevo.");
    }
    if (options.auth !== false && !current.signedIn) {
      return invalidSession();
    }
    return null;
  };
  const record = (id: string | readonly string[] | undefined) =>
    mock().world.records.find((entry) => String(entry.meeting.id) === String(id));
  const shared = (token: string | readonly string[] | undefined) => {
    const found = mock().shares.get(String(token));
    if (found === undefined) {
      return undefined;
    }
    const target = mock().world.records.find((entry) => entry.meeting.id === found.meetingId);
    if (target === undefined || (found.clipId === null && target.meeting.share_token !== String(token))) {
      return undefined;
    }
    return { record: target, clipId: found.clipId };
  };

  const meetingFull = (target: MeetingRecord): Meeting => {
    progressOf(target);
    return target.meeting;
  };

  return [
    http.post(pathOf("/auth/signup"), async ({ request }) => {
      const blocked = await guard("/auth/signup", { auth: false });
      if (blocked) return blocked;
      const body = (await request.json()) as { name: string; email: string; password: string };
      if (body.email.toLowerCase() === mock().world.account.email || body.email.startsWith("taken@")) {
        return failure(409, "email_taken", "Ya hay una cuenta con este correo.", "email");
      }
      mock().signedIn = true;
      mock().world.account = { id: 2, name: body.name, email: body.email };
      mock().world.records = [];
      return HttpResponse.json(mock().world.account, { status: 201, headers: { Location: "/api/auth/me" } });
    }),
    http.post(pathOf("/auth/login"), async ({ request }) => {
      const blocked = await guard("/auth/login", { auth: false });
      if (blocked) return blocked;
      const body = (await request.json()) as { email: string; password: string };
      if (body.email.toLowerCase() !== mock().world.account.email || body.password !== "cuaderno-de-notas") {
        return failure(401, "invalid_credentials", "El correo o la contraseña no son correctos.");
      }
      mock().signedIn = true;
      return HttpResponse.json(mock().world.account);
    }),
    http.post(pathOf("/auth/logout"), () => {
      mock().signedIn = false;
      return new HttpResponse(null, { status: 204 });
    }),
    http.get(pathOf("/auth/me"), async () => {
      const blocked = await guard("/auth/me");
      if (blocked) return blocked;
      return HttpResponse.json(mock().world.account);
    }),
    http.get(pathOf("/limits"), async () => {
      const blocked = await guard("/limits");
      if (blocked) return blocked;
      return HttpResponse.json({
        recording: {
          max_bytes: 2_147_483_648,
          max_duration_ms: 3_600_000,
          extensions: ["mp4", "mov", "webm", "mp3", "m4a", "wav"],
          media_types: [
            "video/mp4",
            "video/quicktime",
            "video/webm",
            "audio/webm",
            "audio/mpeg",
            "audio/mp4",
            "audio/x-m4a",
            "audio/wav",
            "audio/x-wav",
          ],
        },
        clip: { min_duration_ms: 5000, max_duration_ms: 180_000 },
      });
    }),
    http.get(pathOf("/meetings"), async ({ request }) => {
      const blocked = await guard("/meetings");
      if (blocked) return blocked;
      const url = new URL(request.url);
      if (url.searchParams.get("before") !== null) {
        return HttpResponse.json({ items: [], next_cursor: null });
      }
      const items = [...mock().world.records]
        .sort((a, b) => Date.parse(b.meeting.recorded_at) - Date.parse(a.meeting.recorded_at))
        .map((entry) => summaryOf(entry));
      return HttpResponse.json({ items, next_cursor: null });
    }),
    http.post(pathOf("/meetings"), async ({ request }) => {
      const blocked = await guard("/meetings");
      if (blocked) return blocked;
      const form = await request.formData();
      const file = form.get("file");
      const title = String(form.get("title") ?? "").trim();
      const name = file instanceof File ? file.name.replace(/\.[^.]+$/, "") : "Reunión";
      if (name.toLowerCase().includes("larga")) {
        return failure(400, "invalid_data", "La grabación dura más de 60 minutos.", "file");
      }
      const id = mock().world.nextId.meeting++;
      const source = String(form.get("source") ?? "upload") as "upload" | "screen" | "camera";
      const template = mock().world.records[0];
      const now = Date.now();
      const created: MeetingRecord = {
        meeting: {
          ...(template?.meeting ?? ({} as Meeting)),
          id,
          title: title === "" ? name : title,
          recorded_at: new Date(now).toISOString(),
          created_at: new Date(now).toISOString(),
          source,
          status: "processing",
          stage: "prepare",
          has_speech: null,
          share_token: null,
          speakers: [],
          notes_stale: false,
          suggested_questions: [],
          can: { retry: false, regenerate_notes: false, edit_transcript: false, create_clip: false },
        },
        segments: template?.segments ?? [],
        speakers: template?.speakers ?? [],
        scenes: template?.scenes ?? [],
        notes: template?.notes ?? {
          summary: null,
          generated_at: null,
          stale: false,
          chapters: [],
          decisions: [],
          tasks: [],
        },
        clips: [],
        media: template?.media ?? "landscape",
        processing: { startedAt: now, stageMs: 8000, frozenStage: null },
      };
      created.notes = { ...created.notes, tasks: [] };
      mock().world.records.unshift(created);
      return HttpResponse.json(created.meeting, { status: 201, headers: { Location: `/api/meetings/${id}` } });
    }),
    http.get(pathOf("/meetings/:id"), async ({ params }) => {
      const blocked = await guard("/meetings/");
      if (blocked) return blocked;
      const target = record(params["id"]);
      return target === undefined ? meetingMissing() : HttpResponse.json(meetingFull(target));
    }),
    http.patch(pathOf("/meetings/:id"), async ({ params, request }) => {
      const blocked = await guard("/meetings/");
      if (blocked) return blocked;
      const target = record(params["id"]);
      if (target === undefined) return meetingMissing();
      const body = (await request.json()) as { title: string };
      target.meeting.title = body.title;
      for (const task of target.notes.tasks) task.meeting.title = body.title;
      return HttpResponse.json(target.meeting);
    }),
    http.delete(pathOf("/meetings/:id"), async ({ params }) => {
      const blocked = await guard("/meetings/");
      if (blocked) return blocked;
      const target = record(params["id"]);
      if (target === undefined) return meetingMissing();
      mock().world.records = mock().world.records.filter((entry) => entry !== target);
      return new HttpResponse(null, { status: 204 });
    }),
    http.post(pathOf("/meetings/:id/retry"), async ({ params }) => {
      const blocked = await guard("/meetings/");
      if (blocked) return blocked;
      const target = record(params["id"]);
      if (target === undefined) return meetingMissing();
      if (target.meeting.status !== "failed") {
        return failure(409, "meeting_not_failed", "Esta reunión no falló.");
      }
      target.meeting.failure = null;
      target.processing = { startedAt: Date.now(), stageMs: 5000, frozenStage: null };
      target.meeting.status = "processing";
      return HttpResponse.json(meetingFull(target), { status: 202 });
    }),
    http.get(pathOf("/meetings/:id/poster"), ({ params }) => {
      const target = record(params["id"]);
      if (target === undefined) return meetingMissing();
      if (!target.meeting.has_video) return failure(404, "media_missing", "Esta reunión no tiene video.");
      return svg(slideOf(target, target.scenes[0]?.id ?? null));
    }),
    http.get(pathOf("/meetings/:id/subtitles"), ({ params }) => {
      const target = record(params["id"]);
      if (target === undefined) return meetingMissing();
      return new HttpResponse(vttOf(target.segments), { headers: { "Content-Type": "text/vtt" } });
    }),
    http.get(pathOf("/meetings/:id/transcript"), async ({ params }) => {
      const blocked = await guard("/meetings/");
      if (blocked) return blocked;
      const target = record(params["id"]);
      if (target === undefined) return meetingMissing();
      const ready = stageDone(target, "transcribe");
      return HttpResponse.json({ items: ready ? target.segments : [] });
    }),
    http.patch(pathOf("/meetings/:id/segments/:segmentId"), async ({ params, request }) => {
      const blocked = await guard("/meetings/");
      if (blocked) return blocked;
      const target = record(params["id"]);
      if (target === undefined) return meetingMissing();
      const segment = target.segments.find((entry) => String(entry.id) === String(params["segmentId"]));
      if (segment === undefined) return failure(404, "segment_not_found", "No encontramos este fragmento.");
      const body = (await request.json()) as { text?: string; speaker_id?: number };
      if (body.text !== undefined) {
        const words = body.text.split(" ").filter(Boolean);
        const span = Math.max(segment.end_ms - segment.start_ms, 1);
        segment.words = words.map((text, index) => ({
          text,
          start_ms: segment.start_ms + Math.round((span * index) / words.length),
          end_ms: segment.start_ms + Math.round((span * (index + 1)) / words.length),
        }));
        segment.text = body.text;
        segment.edited = true;
        target.meeting.notes_stale = true;
        target.notes.stale = true;
      }
      if (body.speaker_id !== undefined) segment.speaker_id = body.speaker_id;
      return HttpResponse.json(segment);
    }),
    http.get(pathOf("/meetings/:id/speakers"), async ({ params }) => {
      const blocked = await guard("/meetings/");
      if (blocked) return blocked;
      const target = record(params["id"]);
      if (target === undefined) return meetingMissing();
      return HttpResponse.json({ items: target.speakers });
    }),
    http.post(pathOf("/meetings/:id/speakers"), async ({ params }) => {
      const target = record(params["id"]);
      if (target === undefined) return meetingMissing();
      const number = target.speakers.length + 1;
      const created: SpeakerDetail = {
        id: mock().world.nextId.speaker++,
        number,
        name: null,
        label: `Hablante ${number}`,
        segment_count: 0,
        suggestions: [],
      };
      target.speakers.push(created);
      target.meeting.speakers.push({ id: created.id, number, label: created.label });
      return HttpResponse.json(created, { status: 201 });
    }),
    http.patch(pathOf("/meetings/:id/speakers/:speakerId"), async ({ params, request }) => {
      const target = record(params["id"]);
      if (target === undefined) return meetingMissing();
      const speaker = target.speakers.find((entry) => String(entry.id) === String(params["speakerId"]));
      if (speaker === undefined) return failure(404, "speaker_not_found", "No encontramos este hablante.");
      const body = (await request.json()) as { name: string | null };
      speaker.name = body.name;
      speaker.label = body.name ?? `Hablante ${speaker.number}`;
      const chip = target.meeting.speakers.find((entry) => entry.id === speaker.id);
      if (chip !== undefined) chip.label = speaker.label;
      return HttpResponse.json(speaker);
    }),
    http.post(pathOf("/meetings/:id/speakers/:speakerId/suggestions/:suggestionId/accept"), ({ params }) => {
      const target = record(params["id"]);
      if (target === undefined) return meetingMissing();
      const speaker = target.speakers.find((entry) => String(entry.id) === String(params["speakerId"]));
      const suggestion = speaker?.suggestions.find((entry) => String(entry.id) === String(params["suggestionId"]));
      if (speaker === undefined || suggestion === undefined) {
        return failure(404, "suggestion_not_found", "No encontramos esta sugerencia.");
      }
      speaker.name = suggestion.name;
      speaker.label = suggestion.name;
      speaker.suggestions = [];
      const chip = target.meeting.speakers.find((entry) => entry.id === speaker.id);
      if (chip !== undefined) chip.label = speaker.label;
      return HttpResponse.json(speaker);
    }),
    http.delete(pathOf("/meetings/:id/speakers/:speakerId/suggestions/:suggestionId"), ({ params }) => {
      const target = record(params["id"]);
      const speaker = target?.speakers.find((entry) => String(entry.id) === String(params["speakerId"]));
      if (speaker === undefined) return failure(404, "speaker_not_found", "No encontramos este hablante.");
      speaker.suggestions = speaker.suggestions.filter((entry) => String(entry.id) !== String(params["suggestionId"]));
      return new HttpResponse(null, { status: 204 });
    }),
    http.get(pathOf("/meetings/:id/scenes"), async ({ params }) => {
      const blocked = await guard("/meetings/");
      if (blocked) return blocked;
      const target = record(params["id"]);
      if (target === undefined) return meetingMissing();
      return HttpResponse.json({ items: stageDone(target, "scenes") ? target.scenes : [] });
    }),
    http.get(pathOf("/meetings/:id/scenes/:sceneId/:kind"), ({ params }) => {
      const target = record(params["id"]);
      if (target === undefined) return meetingMissing();
      return svg(slideOf(target, Number(params["sceneId"])));
    }),
    http.get(pathOf("/meetings/:id/notes"), async ({ params }) => {
      const blocked = await guard("/meetings/");
      if (blocked) return blocked;
      const target = record(params["id"]);
      if (target === undefined) return meetingMissing();
      if (!stageDone(target, "notes")) {
        return HttpResponse.json({
          summary: null,
          generated_at: null,
          stale: false,
          chapters: [],
          decisions: [],
          tasks: [],
        });
      }
      return HttpResponse.json({ ...target.notes, stale: target.meeting.notes_stale });
    }),
    http.post(pathOf("/meetings/:id/notes/regenerate"), async ({ params }) => {
      const target = record(params["id"]);
      if (target === undefined) return meetingMissing();
      target.meeting.notes_stale = false;
      target.notes.stale = false;
      target.notes.generated_at = new Date().toISOString();
      return HttpResponse.json(meetingFull(target), { status: 202 });
    }),
    http.put(pathOf("/meetings/:id/share"), async ({ params, request }) => {
      const target = record(params["id"]);
      if (target === undefined) return meetingMissing();
      const body = (await request.json()) as { enabled: boolean };
      if (body.enabled && target.meeting.share_token === null) {
        const token = `m${target.meeting.id}-${Math.random().toString(36).slice(2, 10)}`;
        target.meeting.share_token = token;
        mock().shares.set(token, { meetingId: target.meeting.id, clipId: null });
      }
      if (!body.enabled && target.meeting.share_token !== null) {
        mock().shares.delete(target.meeting.share_token);
        target.meeting.share_token = null;
      }
      return HttpResponse.json(target.meeting);
    }),
    http.post(pathOf("/meetings/:id/ask"), async ({ params, request }) => {
      const blocked = await guard("/meetings/");
      if (blocked) return blocked;
      const target = record(params["id"]);
      if (target === undefined) return meetingMissing();
      const body = (await request.json()) as { messages: Array<{ role: string; content: string }> };
      return streamAnswer(target, body.messages.at(-1)?.content ?? "");
    }),
    http.post(pathOf("/ask"), async ({ request }) => {
      const blocked = await guard("/ask");
      if (blocked) return blocked;
      const body = (await request.json()) as { messages: Array<{ role: string; content: string }> };
      const source = mock().world.records.find((entry) => entry.meeting.id === 7) ?? mock().world.records[0];
      if (source === undefined) {
        return streamAnswer(
          { meeting: { id: 0, title: "", has_video: false }, segments: [], scenes: [] } as unknown as MeetingRecord,
          "",
        );
      }
      return streamAnswer(source, body.messages.at(-1)?.content ?? "");
    }),
    http.get(pathOf("/ask/suggestions"), async () => {
      const blocked = await guard("/ask/suggestions");
      if (blocked) return blocked;
      const withNotes = mock()
        .world.records.filter((entry) => entry.notes.summary !== null)
        .slice(0, 3);
      const questions = [
        "¿Qué cifra de ventas se mostró?",
        "¿Qué quedó pendiente con Martín?",
        "¿Qué se decidió sobre la campaña del norte?",
      ];
      return HttpResponse.json({ items: withNotes.map((_, index) => questions[index] ?? "").filter(Boolean) });
    }),
    http.get(pathOf("/meetings/:id/clips"), async ({ params }) => {
      const blocked = await guard("/meetings/");
      if (blocked) return blocked;
      const target = record(params["id"]);
      if (target === undefined) return meetingMissing();
      for (const clip of target.clips) {
        if (
          clip.status === "processing" &&
          Date.now() - Date.parse(clip.created_at) > 6000 &&
          clip.title !== "Costo por envío"
        ) {
          clip.status = "ready";
        }
      }
      return HttpResponse.json({ items: target.clips });
    }),
    http.post(pathOf("/meetings/:id/clips"), async ({ params, request }) => {
      const blocked = await guard("/meetings/");
      if (blocked) return blocked;
      const target = record(params["id"]);
      if (target === undefined) return meetingMissing();
      const body = (await request.json()) as {
        title: string;
        start: { segment_id: number; word: number };
        end: { segment_id: number; word: number };
      };
      const from = target.segments.find((entry) => entry.id === body.start.segment_id)?.words[body.start.word];
      const to = target.segments.find((entry) => entry.id === body.end.segment_id)?.words[body.end.word];
      if (from === undefined || to === undefined) {
        return failure(400, "invalid_data", "El tramo no es válido.", "start");
      }
      const duration = to.end_ms - from.start_ms;
      if (duration < 5000) return failure(400, "invalid_data", "El clip debe durar al menos 5 segundos.", "end");
      if (duration > 180_000) return failure(400, "invalid_data", "El clip puede durar hasta 3 minutos.", "end");
      const clip = clipFrom(mock().world, target, body.title, from.start_ms, to.end_ms);
      return HttpResponse.json(clip, {
        status: 202,
        headers: { Location: `/api/meetings/${target.meeting.id}/clips/${clip.id}` },
      });
    }),
    http.get(pathOf("/meetings/:id/clips/:clipId"), ({ params }) => {
      const target = record(params["id"]);
      const clip = target?.clips.find((entry) => String(entry.id) === String(params["clipId"]));
      if (clip === undefined) return failure(404, "clip_not_found", "No encontramos este clip.");
      if (
        clip.status === "processing" &&
        Date.now() - Date.parse(clip.created_at) > 6000 &&
        clip.title !== "Costo por envío"
      ) {
        clip.status = "ready";
      }
      return HttpResponse.json(clip);
    }),
    http.delete(pathOf("/meetings/:id/clips/:clipId"), ({ params }) => {
      const target = record(params["id"]);
      if (target === undefined) return meetingMissing();
      target.clips = target.clips.filter((entry) => String(entry.id) !== String(params["clipId"]));
      return new HttpResponse(null, { status: 204 });
    }),
    http.put(pathOf("/meetings/:id/clips/:clipId/share"), async ({ params, request }) => {
      const target = record(params["id"]);
      const clip = target?.clips.find((entry) => String(entry.id) === String(params["clipId"]));
      if (target === undefined || clip === undefined)
        return failure(404, "clip_not_found", "No encontramos este clip.");
      const body = (await request.json()) as { enabled: boolean };
      if (body.enabled && clip.share_token === null) {
        const token = `c${clip.id}-${Math.random().toString(36).slice(2, 10)}`;
        clip.share_token = token;
        mock().shares.set(token, { meetingId: target.meeting.id, clipId: clip.id });
      }
      if (!body.enabled && clip.share_token !== null) {
        mock().shares.delete(clip.share_token);
        clip.share_token = null;
      }
      return HttpResponse.json(clip);
    }),
    http.get(pathOf("/tasks/filters"), async () => {
      const blocked = await guard("/tasks");
      if (blocked) return blocked;
      const tasks = allTasks(mock().world);
      const meetings = mock()
        .world.records.map((entry) => ({
          ...refOf(entry),
          open_count: entry.notes.tasks.filter((task) => !task.done).length,
        }))
        .filter((entry) => entry.open_count > 0);
      return HttpResponse.json({ owners: ownersOf(tasks), meetings });
    }),
    http.get(pathOf("/tasks"), async ({ request }) => {
      const blocked = await guard("/tasks");
      if (blocked) return blocked;
      const url = new URL(request.url);
      const status = url.searchParams.get("status");
      const owner = url.searchParams.get("owner");
      const meetingId = url.searchParams.get("meeting_id");
      const items = allTasks(mock().world)
        .filter((task) => (status === "done" ? task.done : !task.done))
        .filter((task) => (owner === null ? true : owner === "none" ? task.owner === null : task.owner?.key === owner))
        .filter((task) => (meetingId === null ? true : String(task.meeting.id) === meetingId))
        .sort(
          (a, b) =>
            (a.owner?.label ?? "~").localeCompare(b.owner?.label ?? "~") ||
            Date.parse(b.meeting.recorded_at) - Date.parse(a.meeting.recorded_at),
        );
      return HttpResponse.json({ items });
    }),
    http.patch(pathOf("/tasks/:taskId"), async ({ params, request }) => {
      const blocked = await guard("/tasks");
      if (blocked) return blocked;
      const task = allTasks(mock().world).find((entry) => String(entry.id) === String(params["taskId"]));
      if (task === undefined) return failure(404, "task_not_found", "No encontramos esta tarea.");
      const body = (await request.json()) as { done: boolean };
      task.done = body.done;
      task.done_at = body.done ? new Date().toISOString() : null;
      return HttpResponse.json(task);
    }),
    http.get(pathOf("/search"), async ({ request }) => {
      const blocked = await guard("/search");
      if (blocked) return blocked;
      const query = new URL(request.url).searchParams.get("q") ?? "";
      if (query.length < 2) return failure(400, "invalid_data", "Escribe al menos 2 letras.", "q");
      const items: SearchHit[] = [];
      const ordered = [...mock().world.records].sort(
        (a, b) => Date.parse(b.meeting.recorded_at) - Date.parse(a.meeting.recorded_at),
      );
      for (const entry of ordered) {
        for (const scene of entry.scenes) {
          const text = `${scene.description ?? ""} ${scene.visible_text ?? ""}`.replace(/\s+/g, " ").trim();
          const highlights = highlightsOf(text, query);
          if (highlights.length > 0) {
            items.push({
              kind: "screen",
              meeting: refOf(entry),
              at_ms: scene.start_ms,
              segment_id: null,
              scene_id: scene.id,
              speaker: null,
              text,
              highlights,
            });
          }
        }
        for (const segment of entry.segments) {
          const highlights = highlightsOf(segment.text, query);
          const speaker = entry.meeting.speakers.find((chip) => chip.id === segment.speaker_id) ?? null;
          if (highlights.length > 0) {
            items.push({
              kind: "speech",
              meeting: refOf(entry),
              at_ms: segment.start_ms,
              segment_id: segment.id,
              scene_id: null,
              speaker,
              text: segment.text,
              highlights,
            });
          }
        }
      }
      return HttpResponse.json({ items, next_cursor: null });
    }),
    http.get(pathOf("/shared/meetings/:token"), async ({ params }) => {
      const blocked = await guard("/shared/", { auth: false });
      if (blocked) return blocked;
      const found = shared(params["token"]);
      if (found === undefined || found.clipId !== null) return shareMissing();
      const { title, recorded_at, duration_ms, has_video, width, height, waveform, speakers } = found.record.meeting;
      return HttpResponse.json({
        title,
        recorded_at,
        duration_ms,
        has_video,
        width,
        height,
        has_speech: found.record.meeting.has_speech ?? true,
        waveform,
        speakers,
      });
    }),
    http.get(pathOf("/shared/meetings/:token/poster"), ({ params }) => {
      const found = shared(params["token"]);
      if (found === undefined) return shareMissing();
      return svg(slideOf(found.record, found.record.scenes[0]?.id ?? null));
    }),
    http.get(pathOf("/shared/meetings/:token/subtitles"), ({ params }) => {
      const found = shared(params["token"]);
      if (found === undefined) return shareMissing();
      return new HttpResponse(vttOf(found.record.segments), { headers: { "Content-Type": "text/vtt" } });
    }),
    http.get(pathOf("/shared/meetings/:token/transcript"), ({ params }) => {
      const found = shared(params["token"]);
      if (found === undefined) return shareMissing();
      return HttpResponse.json({ items: found.record.segments });
    }),
    http.get(pathOf("/shared/meetings/:token/speakers"), ({ params }) => {
      const found = shared(params["token"]);
      if (found === undefined) return shareMissing();
      const items = found.record.speakers.map(({ id, number, name, label, segment_count }) => ({
        id,
        number,
        name,
        label,
        segment_count,
      }));
      return HttpResponse.json({ items });
    }),
    http.get(pathOf("/shared/meetings/:token/scenes"), ({ params }) => {
      const found = shared(params["token"]);
      if (found === undefined) return shareMissing();
      return HttpResponse.json({ items: found.record.scenes });
    }),
    http.get(pathOf("/shared/meetings/:token/scenes/:sceneId/:kind"), ({ params }) => {
      const found = shared(params["token"]);
      if (found === undefined) return shareMissing();
      return svg(slideOf(found.record, Number(params["sceneId"])));
    }),
    http.get(pathOf("/shared/meetings/:token/notes"), ({ params }) => {
      const found = shared(params["token"]);
      if (found === undefined) return shareMissing();
      const { summary, generated_at, chapters, decisions, tasks } = found.record.notes;
      const open = tasks.map(({ id, text, owner, due_on, due_text, at_ms, segment_id, scene_id, done }) => ({
        id,
        text,
        owner,
        due_on,
        due_text,
        at_ms,
        segment_id,
        scene_id,
        done,
      }));
      return HttpResponse.json({ summary, generated_at, chapters, decisions, tasks: open });
    }),
    http.get(pathOf("/shared/clips/:token"), ({ params }) => {
      const found = shared(params["token"]);
      const clip = found?.record.clips.find((entry) => entry.id === found.clipId);
      if (found === undefined || clip === undefined) return shareMissing();
      const meeting = found.record.meeting;
      return HttpResponse.json({
        title: clip.title,
        start_ms: clip.start_ms,
        end_ms: clip.end_ms,
        width: meeting.width ?? 1920,
        height: meeting.height ?? 1080,
        meeting: { title: meeting.title, recorded_at: meeting.recorded_at },
      });
    }),
  ];
}
