import { delay, HttpResponse, type HttpResponseResolver, http } from "msw";
import type { Account, Dataset, Presentation, Slide, SlideEdit, Source, Template, Upload } from "@/lib/types.ts";
import { type Deck, decks } from "@/test/decks.ts";
import { placeholderSvg } from "@/test/images.ts";
import { chatScript, emptyRun, generationScript } from "@/test/scripts.ts";
import { instituteTheme, themes } from "@/test/themes.ts";
import {
  createWorld,
  presentationOf,
  type Record,
  recordFromDeck,
  reportWithSubstitute,
  type Scenario,
} from "@/test/world.ts";

export type MockOptions = {
  scenario: Scenario;
  signedIn: boolean;
  delayMs: number;
  failing: string[];
  slowGeneration: boolean;
};

const account: Account = { id: 1, name: "Ana Prueba", email: "demo@framenotes.local", favorite_template_id: 2 };

export const limitsBody = {
  sources: { max_count: 10, max_bytes: 20_971_520, extensions: ["pdf", "docx", "md", "txt"] },
  datasets: { max_count: 5, max_bytes: 10_485_760, max_rows: 100_000, extensions: ["xlsx", "csv", "tsv"] },
  images: { max_count: 20, max_bytes: 10_485_760, extensions: ["png", "jpg", "jpeg", "webp"] },
  templates: { max_count: 10, max_bytes: 26_214_400, extensions: ["pptx"] },
  slides: { min: 1, max: 30 },
  message: { max_length: 4000 },
  preferences: { max_count: 30, min_length: 8, max_length: 300 },
  unconfirmed_slide_changes: 3,
  icons: [
    "list-checks",
    "target",
    "rocket",
    "users",
    "chart-line",
    "lightbulb",
    "shield-check",
    "calendar",
    "book-open",
    "flag",
    "trending-up",
    "layers",
  ],
};

const failure = (status: number, code: string, error: string, field?: string) =>
  HttpResponse.json(field === undefined ? { error, code } : { error, code, field }, { status });
const notFound = () => failure(404, "presentation_not_found", "No encontramos esa presentación.");

function fallbackDeck(): Deck {
  throw new Error("the mock has no decks");
}

function renumber(slides: Slide[]) {
  for (const [position, slide] of slides.entries()) {
    slide.position = position + 1;
  }
}

function stamp() {
  return new Date().toISOString();
}

function apply(slide: Slide, edit: SlideEdit): Slide {
  const next = structuredClone(slide);
  switch (edit.op) {
    case "set_text":
      next.elements = next.elements.map((element) =>
        element.id === edit.element_id && "text" in element ? { ...element, text: edit.text } : element,
      );
      break;
    case "set_items":
      next.elements = next.elements.map((element) =>
        element.id === edit.element_id && element.type === "bullets" ? { ...element, items: edit.items } : element,
      );
      break;
    case "set_quote":
      next.elements = next.elements.map((element) =>
        element.id === edit.element_id && element.type === "quote"
          ? { ...element, text: edit.text, author: edit.author }
          : element,
      );
      break;
    case "set_notes":
      next.notes = edit.notes;
      break;
    case "set_layout":
      next.layout = edit.layout;
      break;
    case "set_table":
      next.elements = next.elements.map((element) =>
        element.id === edit.element_id && element.type === "table"
          ? { ...element, header: edit.header, rows: edit.rows }
          : element,
      );
      break;
    case "remove_element":
      next.elements = next.elements.filter((element) => element.id !== edit.element_id);
      break;
    case "set_chart":
      next.elements = next.elements.map((element) =>
        element.id === edit.element_id && element.type === "chart"
          ? { ...element, chart_type: edit.chart_type }
          : element,
      );
      break;
    default:
      break;
  }
  return next;
}

function commit(record: Record, summary: string, slideIds: number[], before: Slide[]) {
  record.revision += 1;
  record.snapshots.push({
    revision: record.revision,
    before,
    after: structuredClone(record.slides),
    theme: record.theme,
  });
  record.revisions.unshift({
    id: record.revision,
    number: record.revision,
    author: "user",
    summary,
    run_id: null,
    slide_ids: slideIds,
    created_at: stamp(),
    undone_at: null,
    can_restore: true,
    can_revert: false,
  });
  record.updatedAt = stamp();
}

function summaryOf(record: Record) {
  const cover =
    record.slides[0] ??
    ({ id: 0, position: 1, layout: "cover", elements: [], figures: {}, notes: "", citations: [], review: [] } as Slide);
  return {
    id: record.id,
    title: record.title,
    template: presentationOf(record).template,
    theme: record.theme,
    cover,
    slide_count: record.slides.length,
    generating: record.activeRun?.run.status === "running",
    created_at: record.createdAt,
    updated_at: record.updatedAt,
  };
}

function drive(record: Record, speed: number) {
  const active = record.activeRun;
  if (active === null) {
    return;
  }
  const next = () => {
    const entry = active.script[active.cursor];
    if (entry === undefined || active.stopped) {
      return;
    }
    window.setTimeout(() => {
      if (active.stopped) {
        return;
      }
      entry.apply(record);
      active.cursor += 1;
      active.log.push({ event: entry.event.event, data: JSON.parse(JSON.stringify(entry.event.data ?? null)) });
      if (entry.event.event !== "done" && entry.event.event !== "error") {
        next();
      }
    }, entry.at * speed);
  };
  next();
}

function sseBody(record: Record, signal: AbortSignal): ReadableStream<Uint8Array> {
  const encoder = new TextEncoder();
  let timer: number | undefined;
  return new ReadableStream({
    start(controller) {
      const active = record.activeRun;
      if (active === null) {
        controller.close();
        return;
      }
      const send = (event: string, data: unknown) => {
        try {
          controller.enqueue(encoder.encode(`event: ${event}\ndata: ${JSON.stringify(data)}\n\n`));
        } catch {
          window.clearInterval(timer);
        }
      };
      let sent = active.log.length;
      send("snapshot", active.run);
      const finished = () => active.run.status !== "running";
      if (finished()) {
        controller.close();
        return;
      }
      timer = window.setInterval(() => {
        while (sent < active.log.length) {
          const item = active.log[sent];
          sent += 1;
          if (item !== undefined) {
            send(item.event, item.data);
          }
        }
        if (finished() || signal.aborted) {
          window.clearInterval(timer);
          try {
            controller.close();
          } catch {
            return;
          }
        }
      }, 40);
    },
    cancel() {
      window.clearInterval(timer);
    },
  });
}

function sheetsFor(name: string) {
  return [
    {
      name: name.replace(/\.[^.]+$/, ""),
      rows: 240,
      columns: 5,
      preview: [
        ["Fecha", "Región", "Producto", "Cantidad", "Total (Bs)"],
        ["2026-01-02", "Norte", "Café molido 500 g", "24", "1224,5"],
        ["2026-01-03", "Sur", "Aceite 900 ml", "30", "1560"],
      ],
    },
  ];
}

export function createHandlers(options: MockOptions) {
  const world = createWorld(options.scenario);
  const state = { signedIn: options.signedIn, account, speed: options.slowGeneration ? 2.4 : 1 };
  const shouldFail = (name: string) => options.failing.includes(name);
  const wait = () => (options.delayMs > 0 ? delay(options.delayMs) : Promise.resolve());
  const find = (id: string | readonly string[] | undefined) => world.records.find((record) => record.id === Number(id));
  const guarded =
    (handler: HttpResponseResolver): HttpResponseResolver =>
    async (info) => {
      await wait();
      if (!state.signedIn) {
        return failure(401, "invalid_session", "Tu sesión terminó. Entra de nuevo.");
      }
      return handler(info);
    };

  return [
    http.get("/api/health", () => HttpResponse.json({ status: "ok" })),
    http.post("/api/auth/signup", async ({ request }) => {
      await wait();
      const body = (await request.json()) as { name: string; email: string; password: string };
      if (body.email === "taken@example.com") {
        return failure(409, "email_taken", "Ya existe una cuenta con ese correo.", "email");
      }
      state.signedIn = true;
      state.account = { ...account, name: body.name, email: body.email };
      return HttpResponse.json(state.account, { status: 201 });
    }),
    http.post("/api/auth/login", async ({ request }) => {
      await wait();
      const body = (await request.json()) as { email: string; password: string };
      if (body.password === "incorrecta") {
        return failure(401, "invalid_credentials", "El correo o la contraseña no coinciden.");
      }
      state.signedIn = true;
      return HttpResponse.json(state.account);
    }),
    http.post("/api/auth/logout", () => {
      state.signedIn = false;
      return new HttpResponse(null, { status: 204 });
    }),
    http.get("/api/auth/me", async () => {
      await wait();
      if (!state.signedIn) {
        return failure(401, "invalid_session", "Tu sesión terminó. Entra de nuevo.");
      }
      return HttpResponse.json({ ...state.account, favorite_template_id: world.favoriteTemplateId });
    }),
    http.get("/api/limits", () => HttpResponse.json(limitsBody)),

    http.post(
      "/api/uploads",
      guarded(async ({ request }) => {
        const form = await request.formData();
        const file = form.get("file");
        const name = file instanceof File ? file.name : "archivo";
        const size = file instanceof File ? file.size : 1000;
        const extension = name.split(".").pop()?.toLowerCase() ?? "";
        const kind = ["xlsx", "csv", "tsv"].includes(extension)
          ? "dataset"
          : ["png", "jpg", "jpeg", "webp"].includes(extension)
            ? "image"
            : extension === "pptx"
              ? "template"
              : "source";
        if (extension === "exe") {
          return failure(
            415,
            "unsupported_file",
            "Ese tipo de archivo no se puede usar. Prueba con PDF, DOCX, XLSX, CSV, PNG o PPTX.",
            "file",
          );
        }
        world.nextId += 1;
        const upload: Upload = {
          id: world.nextId,
          kind: kind as Upload["kind"],
          name,
          media_type: file instanceof File ? file.type : "application/octet-stream",
          byte_size: size,
          pages: kind === "source" ? 8 : null,
          sheets: kind === "dataset" ? sheetsFor(name) : null,
          suggested_sheet: kind === "dataset" ? (sheetsFor(name)[0]?.name ?? null) : null,
          width: kind === "image" ? 1600 : null,
          height: kind === "image" ? 900 : null,
          expires_at: new Date(Date.now() + 3_600_000).toISOString(),
        };
        world.uploads.set(upload.id, { ...upload, file: name });
        return HttpResponse.json(upload, { status: 201 });
      }),
    ),
    http.delete(
      "/api/uploads/:uploadId",
      guarded(({ params }) => {
        world.uploads.delete(Number(params["uploadId"]));
        return new HttpResponse(null, { status: 204 });
      }),
    ),

    http.get(
      "/api/presentations",
      guarded(({ request }) => {
        if (shouldFail("presentations")) {
          return failure(500, "internal", "Algo salió mal de nuestro lado. Intenta de nuevo en un momento.");
        }
        const query = new URL(request.url).searchParams.get("q")?.toLowerCase() ?? "";
        const items = world.records
          .filter((record) => query === "" || record.title.toLowerCase().includes(query))
          .sort((a, b) => b.updatedAt.localeCompare(a.updatedAt))
          .map((record) => summaryOf(record));
        return HttpResponse.json({ items, next_cursor: null });
      }),
    ),
    http.post(
      "/api/presentations",
      guarded(async ({ request }) => {
        const body = (await request.json()) as {
          prompt: string;
          template_id: number;
          uploads: Array<{ upload_id: number }>;
        };
        const template = world.templates.find((entry) => entry.id === body.template_id);
        if (template === undefined) {
          return failure(404, "template_not_found", "No encontramos esa plantilla.", "template_id");
        }
        world.nextId += 1;
        const first = decks[0] ?? fallbackDeck();
        const base = recordFromDeck({
          ...first,
          id: world.nextId,
          slides: [],
          sources: [],
          datasets: [],
          title: "Nueva presentación",
          prompt: body.prompt,
          theme: template.theme,
          daysAgo: 0,
        });
        base.templateId = template.id;
        base.messages = [
          { id: world.nextId * 10, role: "user", text: body.prompt, selection: null, run: null, created_at: stamp() },
        ];
        base.revision = 1;
        base.revisions = [
          {
            id: 1,
            number: 1,
            author: "system",
            summary: "Se creó la presentación",
            run_id: null,
            slide_ids: [],
            created_at: stamp(),
            undone_at: null,
            can_restore: false,
            can_revert: false,
          },
        ];
        base.sources = body.uploads.flatMap((ref) => {
          const upload = world.uploads.get(ref.upload_id);
          return upload === undefined || upload.kind !== "source"
            ? []
            : [
                {
                  id: ref.upload_id,
                  name: upload.name,
                  kind: "pdf" as const,
                  byte_size: upload.byte_size,
                  pages: 8,
                  summary: "Documento adjunto.",
                  outline: [],
                  status: "ready" as const,
                  failure: null,
                  slide_ids: [],
                  created_at: stamp(),
                } satisfies Source,
              ];
        });
        world.records.unshift(base);
        const run = emptyRun(world.nextId * 10 + 1, "generate");
        base.activeRun = {
          run,
          startedAt: Date.now(),
          script: [],
          cursor: 0,
          log: [],
          stopped: false,
          kind: "generate",
          failAt: null,
        };
        base.activeRun.script = generationScript(base, body.prompt, body.prompt.toLowerCase().includes("falla"));
        drive(base, state.speed);
        world.runs.set(run.id, { record: base.id });
        return HttpResponse.json({ ...presentationOf(base), active_run: run }, { status: 202 });
      }),
    ),
    http.get(
      "/api/presentations/:id",
      guarded(({ params }) => {
        const record = find(params["id"]);
        return record === undefined ? notFound() : HttpResponse.json(presentationOf(record));
      }),
    ),
    http.patch(
      "/api/presentations/:id",
      guarded(async ({ params, request }) => {
        const record = find(params["id"]);
        if (record === undefined) {
          return notFound();
        }
        const body = (await request.json()) as { title: string; revision: number };
        if (body.revision !== record.revision) {
          return failure(
            409,
            "revision_conflict",
            "La presentación cambió mientras la editabas. Mostramos la versión más reciente.",
          );
        }
        const before = structuredClone(record.slides);
        record.title = body.title;
        commit(record, "Cambió el título de la presentación", [], before);
        return HttpResponse.json(presentationOf(record));
      }),
    ),
    http.delete(
      "/api/presentations/:id",
      guarded(({ params }) => {
        world.records = world.records.filter((record) => record.id !== Number(params["id"]));
        return new HttpResponse(null, { status: 204 });
      }),
    ),
    http.post(
      "/api/presentations/:id/duplicate",
      guarded(({ params }) => {
        const record = find(params["id"]);
        if (record === undefined) {
          return notFound();
        }
        world.nextId += 1;
        const copy: Record = {
          ...structuredClone({ ...record, activeRun: null, snapshots: [] }),
          id: world.nextId,
          title: `${record.title} (copia)`,
          share: null,
          updatedAt: stamp(),
          createdAt: stamp(),
        };
        world.records.unshift(copy);
        return HttpResponse.json(presentationOf(copy), { status: 201 });
      }),
    ),
    http.put(
      "/api/presentations/:id/template",
      guarded(async ({ params, request }) => {
        const record = find(params["id"]);
        const body = (await request.json()) as { template_id: number; revision: number };
        const template = world.templates.find((entry) => entry.id === body.template_id);
        if (record === undefined) {
          return notFound();
        }
        if (template === undefined) {
          return failure(404, "template_not_found", "No encontramos esa plantilla.");
        }
        const before = structuredClone(record.slides);
        record.templateId = template.id;
        record.theme = template.theme;
        commit(record, `Cambió la plantilla a ${template.name}`, [], before);
        return HttpResponse.json(presentationOf(record));
      }),
    ),
    http.post(
      "/api/presentations/:id/template-copy",
      guarded(async ({ params, request }) => {
        const record = find(params["id"]);
        const body = (await request.json()) as { name: string };
        if (record === undefined) {
          return notFound();
        }
        world.nextId += 1;
        const template: Template = {
          id: world.nextId,
          name: body.name,
          origin: "presentation",
          builtin_key: null,
          own: true,
          theme: record.theme,
          import_report: null,
          created_at: stamp(),
          updated_at: stamp(),
        };
        world.templates.push(template);
        return HttpResponse.json(template, { status: 201 });
      }),
    ),
    http.put(
      "/api/presentations/:id/share",
      guarded(async ({ params, request }) => {
        const record = find(params["id"]);
        const body = (await request.json()) as { enabled: boolean };
        if (record === undefined) {
          return notFound();
        }
        record.share = body.enabled
          ? (record.share ?? `enlace-${record.id}-${Math.floor(Math.random() * 9000 + 1000)}`)
          : null;
        return HttpResponse.json({ enabled: record.share !== null, token: record.share });
      }),
    ),

    http.post(
      "/api/presentations/:id/slides/:slideId/edits",
      guarded(async ({ params, request }) => {
        const record = find(params["id"]);
        if (record === undefined) {
          return notFound();
        }
        const body = (await request.json()) as { revision: number; edits: SlideEdit[] };
        if (body.revision !== record.revision) {
          return failure(
            409,
            "revision_conflict",
            "La presentación cambió mientras la editabas. Mostramos la versión más reciente.",
          );
        }
        if (shouldFail("edits")) {
          return failure(500, "internal", "Algo salió mal de nuestro lado. Intenta de nuevo en un momento.");
        }
        const slideId = Number(params["slideId"]);
        const before = structuredClone(record.slides);
        record.slides = record.slides.map((slide) => (slide.id === slideId ? body.edits.reduce(apply, slide) : slide));
        const edited = record.slides.find((slide) => slide.id === slideId);
        commit(record, `Editó la diapositiva ${edited?.position ?? ""}`.trim(), [slideId], before);
        const presentation = presentationOf(record);
        return HttpResponse.json({
          slide: edited,
          revision: record.revision,
          can: presentation.can,
          undo_label: presentation.undo_label,
          redo_label: presentation.redo_label,
        });
      }),
    ),
    http.post(
      "/api/presentations/:id/slides/:slideId/duplicate",
      guarded(async ({ params }) => {
        const record = find(params["id"]);
        if (record === undefined) {
          return notFound();
        }
        const before = structuredClone(record.slides);
        const index = record.slides.findIndex((slide) => slide.id === Number(params["slideId"]));
        const source = record.slides[index];
        if (source === undefined) {
          return failure(404, "slide_not_found", "No encontramos esa diapositiva.");
        }
        record.nextSlideId += 1;
        record.slides.splice(index + 1, 0, { ...structuredClone(source), id: record.nextSlideId });
        renumber(record.slides);
        commit(record, `Duplicó la diapositiva ${source.position}`, [record.nextSlideId], before);
        return HttpResponse.json(presentationOf(record), { status: 201 });
      }),
    ),
    http.delete(
      "/api/presentations/:id/slides/:slideId",
      guarded(({ params }) => {
        const record = find(params["id"]);
        if (record === undefined) {
          return notFound();
        }
        if (record.slides.length <= 1) {
          return failure(409, "last_slide", "La presentación necesita al menos una diapositiva.");
        }
        const before = structuredClone(record.slides);
        const removed = record.slides.find((slide) => slide.id === Number(params["slideId"]));
        record.slides = record.slides.filter((slide) => slide.id !== Number(params["slideId"]));
        renumber(record.slides);
        commit(record, `Eliminó la diapositiva ${removed?.position ?? ""}`.trim(), [], before);
        return HttpResponse.json(presentationOf(record));
      }),
    ),
    http.put(
      "/api/presentations/:id/slides/order",
      guarded(async ({ params, request }) => {
        const record = find(params["id"]);
        if (record === undefined) {
          return notFound();
        }
        const body = (await request.json()) as { slide_ids: number[]; revision: number };
        if (body.revision !== record.revision) {
          return failure(
            409,
            "revision_conflict",
            "La presentación cambió mientras la editabas. Mostramos la versión más reciente.",
          );
        }
        const before = structuredClone(record.slides);
        record.slides = body.slide_ids
          .map((id) => record.slides.find((slide) => slide.id === id))
          .filter((slide): slide is Slide => slide !== undefined);
        renumber(record.slides);
        commit(record, "Reordenó las diapositivas", [], before);
        return HttpResponse.json(presentationOf(record));
      }),
    ),

    http.get(
      "/api/presentations/:id/revisions",
      guarded(({ params }) => {
        const record = find(params["id"]);
        return record === undefined ? notFound() : HttpResponse.json({ items: record.revisions, next_cursor: null });
      }),
    ),
    http.post(
      "/api/presentations/:id/undo",
      guarded(({ params }) => {
        const record = find(params["id"]);
        if (record === undefined) {
          return notFound();
        }
        const target = record.revisions.find(
          (entry) =>
            entry.undone_at === null && record.snapshots.some((snapshot) => snapshot.revision === entry.number),
        );
        const snapshot = record.snapshots.find((entry) => entry.revision === target?.number);
        if (target === undefined || snapshot === undefined) {
          return failure(409, "nothing_to_undo", "No hay nada que deshacer.");
        }
        record.slides = structuredClone(snapshot.before);
        target.undone_at = stamp();
        record.revision += 1;
        return HttpResponse.json(presentationOf(record));
      }),
    ),
    http.post(
      "/api/presentations/:id/redo",
      guarded(({ params }) => {
        const record = find(params["id"]);
        if (record === undefined) {
          return notFound();
        }
        const target = [...record.revisions].reverse().find((entry) => entry.undone_at !== null);
        const snapshot = record.snapshots.find((entry) => entry.revision === target?.number);
        if (target === undefined || snapshot === undefined) {
          return failure(409, "nothing_to_redo", "No hay nada que rehacer.");
        }
        record.slides = structuredClone(snapshot.after);
        target.undone_at = null;
        record.revision += 1;
        return HttpResponse.json(presentationOf(record));
      }),
    ),
    http.post(
      "/api/presentations/:id/revisions/:revisionId/restore",
      guarded(({ params }) => {
        const record = find(params["id"]);
        const snapshot = record?.snapshots.find((entry) => entry.revision === Number(params["revisionId"]));
        if (record === undefined) {
          return notFound();
        }
        if (snapshot !== undefined) {
          const before = structuredClone(record.slides);
          record.slides = structuredClone(snapshot.after);
          commit(record, `Restauró la versión ${params["revisionId"]}`, [], before);
        }
        return HttpResponse.json(presentationOf(record));
      }),
    ),
    http.post(
      "/api/presentations/:id/revisions/:revisionId/revert",
      guarded(({ params }) => {
        const record = find(params["id"]);
        const snapshot = record?.snapshots.find((entry) => entry.revision === Number(params["revisionId"]));
        if (record === undefined) {
          return notFound();
        }
        if (snapshot !== undefined) {
          const before = structuredClone(record.slides);
          record.slides = structuredClone(snapshot.before);
          commit(record, `Deshizo la versión ${params["revisionId"]}`, [], before);
        }
        return HttpResponse.json(presentationOf(record));
      }),
    ),

    http.get(
      "/api/presentations/:id/messages",
      guarded(({ params }) => {
        const record = find(params["id"]);
        return record === undefined ? notFound() : HttpResponse.json({ items: record.messages, next_cursor: null });
      }),
    ),
    http.post(
      "/api/presentations/:id/runs",
      guarded(async ({ params, request }) => {
        const record = find(params["id"]);
        if (record === undefined) {
          return notFound();
        }
        const body = (await request.json()) as {
          message: string;
          selection: { slide_id: number; element_id: string | null } | null;
        };
        world.nextId += 1;
        const run = emptyRun(world.nextId, "chat");
        record.messages.push({
          id: world.nextId * 10,
          role: "user",
          text: body.message,
          selection: body.selection as never,
          run: null,
          created_at: stamp(),
        });
        record.activeRun = {
          run,
          startedAt: Date.now(),
          script: [],
          cursor: 0,
          log: [],
          stopped: false,
          kind: "chat",
          failAt: null,
        };
        record.activeRun.script = chatScript(
          record,
          body.message,
          body.selection,
          body.message.toLowerCase().includes("falla"),
        );
        drive(record, state.speed);
        world.runs.set(run.id, { record: record.id });
        record.messages.push({
          id: world.nextId * 10 + 1,
          role: "assistant",
          text: "",
          selection: null,
          run,
          created_at: stamp(),
        });
        return HttpResponse.json(run, { status: 202 });
      }),
    ),
    http.get(
      "/api/presentations/:id/runs/:runId",
      guarded(({ params }) => {
        const record = find(params["id"]);
        return record?.activeRun === null || record === undefined
          ? notFound()
          : HttpResponse.json(record.activeRun.run);
      }),
    ),
    http.get("/api/presentations/:id/runs/:runId/events", ({ params, request }) => {
      const record = find(params["id"]);
      if (!state.signedIn || record === undefined) {
        return failure(401, "invalid_session", "Tu sesión terminó. Entra de nuevo.");
      }
      return new HttpResponse(sseBody(record, request.signal), {
        headers: { "Content-Type": "text/event-stream", "Cache-Control": "no-store" },
      });
    }),
    http.post(
      "/api/presentations/:id/runs/:runId/cancel",
      guarded(({ params }) => {
        const record = find(params["id"]);
        if (record?.activeRun === null || record === undefined) {
          return notFound();
        }
        record.activeRun.stopped = true;
        record.activeRun.run.status = "cancelled";
        record.activeRun.run.finished_at = stamp();
        const run = record.activeRun.run;
        record.activeRun.script = record.activeRun.script.slice(0, record.activeRun.cursor);
        return HttpResponse.json(run);
      }),
    ),
    http.post(
      "/api/presentations/:id/runs/:runId/retry",
      guarded(({ params }) => {
        const record = find(params["id"]);
        if (record === undefined) {
          return notFound();
        }
        world.nextId += 1;
        const run = emptyRun(world.nextId, record.activeRun?.kind === "generate" ? "generate" : "chat");
        record.slides = record.activeRun?.kind === "generate" ? [] : record.slides;
        record.activeRun = {
          run,
          startedAt: Date.now(),
          script: [],
          cursor: 0,
          log: [],
          stopped: false,
          kind: run.kind === "generate" ? "generate" : "chat",
          failAt: null,
        };
        record.activeRun.script =
          run.kind === "generate"
            ? generationScript(record, record.prompt, false)
            : chatScript(record, "reintento", null, false);
        drive(record, state.speed);
        return HttpResponse.json(run, { status: 202 });
      }),
    ),
    http.post(
      "/api/presentations/:id/runs/:runId/confirm",
      guarded(({ params }) => {
        const record = find(params["id"]);
        if (record === undefined) {
          return notFound();
        }
        world.nextId += 1;
        const run = emptyRun(world.nextId, "chat");
        record.activeRun = {
          run,
          startedAt: Date.now(),
          script: chatScript(record, "confirmado", null, false),
          cursor: 0,
          log: [],
          stopped: false,
          kind: "chat",
          failAt: null,
        };
        drive(record, state.speed);
        return HttpResponse.json(run, { status: 202 });
      }),
    ),
    http.post(
      "/api/presentations/:id/offers/:offerId/accept",
      guarded(({ params }) => {
        const offerId = Number(params["offerId"]);
        world.nextId += 1;
        world.preferences.push({
          id: world.nextId,
          category: "content",
          text: "Mantener este ajuste en mis próximas presentaciones.",
          origin: "offer",
          presentation: null,
          created_at: stamp(),
          updated_at: stamp(),
        });
        for (const record of world.records) {
          for (const message of record.messages) {
            if (message.run?.offer?.id === offerId) {
              message.run.offer.status = "accepted";
            }
          }
        }
        return HttpResponse.json({
          id: offerId,
          category: "content",
          text: "Mantener este ajuste en mis próximas presentaciones.",
          status: "accepted",
        });
      }),
    ),
    http.post(
      "/api/presentations/:id/offers/:offerId/dismiss",
      guarded(({ params }) => {
        const offerId = Number(params["offerId"]);
        for (const record of world.records) {
          for (const message of record.messages) {
            if (message.run?.offer?.id === offerId) {
              message.run.offer.status = "dismissed";
            }
          }
        }
        return new HttpResponse(null, { status: 204 });
      }),
    ),

    http.get(
      "/api/presentations/:id/sources",
      guarded(({ params }) => {
        const record = find(params["id"]);
        return record === undefined ? notFound() : HttpResponse.json({ items: record.sources, next_cursor: null });
      }),
    ),
    http.post(
      "/api/presentations/:id/sources",
      guarded(async ({ params, request }) => {
        const record = find(params["id"]);
        if (record === undefined) {
          return notFound();
        }
        const body = (await request.json()) as { upload_id: number };
        const upload = world.uploads.get(body.upload_id);
        const source: Source = {
          id: body.upload_id,
          name: upload?.name ?? "documento.pdf",
          kind: "pdf",
          byte_size: upload?.byte_size ?? 1000,
          pages: 8,
          summary: "Resumen del documento listo para consultar.",
          outline: [{ title: "Introducción", page: 1 }],
          status: "processing",
          failure: null,
          slide_ids: [],
          created_at: stamp(),
        };
        record.sources.push(source);
        setTimeout(() => {
          source.status = "ready";
        }, 2500);
        return HttpResponse.json(source, { status: 201 });
      }),
    ),
    http.delete(
      "/api/presentations/:id/sources/:sourceId",
      guarded(({ params }) => {
        const record = find(params["id"]);
        if (record !== undefined) {
          record.sources = record.sources.filter((source) => source.id !== Number(params["sourceId"]));
        }
        return new HttpResponse(null, { status: 204 });
      }),
    ),
    http.get(
      "/api/presentations/:id/datasets",
      guarded(({ params }) => {
        const record = find(params["id"]);
        return record === undefined ? notFound() : HttpResponse.json({ items: record.datasets, next_cursor: null });
      }),
    ),
    http.post(
      "/api/presentations/:id/datasets",
      guarded(async ({ params, request }) => {
        const record = find(params["id"]);
        if (record === undefined) {
          return notFound();
        }
        const body = (await request.json()) as { upload_id: number; sheet: string | null };
        const upload = world.uploads.get(body.upload_id);
        const base = decks[0]?.datasets[0];
        const dataset: Dataset = {
          ...(record.datasets[0] ?? ({} as Dataset)),
          id: world.nextId + 500,
          name: upload?.name ?? "datos.xlsx",
          file_name: upload?.name ?? "datos.xlsx",
          sheet: body.sheet,
          findings_status: "pending",
          findings: [],
          used_by: [],
          row_count: base?.rows ?? 240,
        };
        record.datasets.push(dataset);
        setTimeout(() => {
          dataset.findings_status = "ready";
        }, 3000);
        return HttpResponse.json(dataset, { status: 201 });
      }),
    ),
    http.patch(
      "/api/presentations/:id/datasets/:datasetId",
      guarded(async ({ params, request }) => {
        const record = find(params["id"]);
        const dataset = record?.datasets.find((entry) => entry.id === Number(params["datasetId"]));
        if (dataset === undefined) {
          return failure(404, "dataset_not_found", "No encontramos esa tabla.");
        }
        const body = (await request.json()) as {
          sheet: string | null;
          column_types: Array<{ key: string; type: "text" | "number" | "date" }>;
        };
        dataset.sheet = body.sheet ?? dataset.sheet;
        dataset.columns = dataset.columns.map((column) => ({
          ...column,
          type: body.column_types.find((entry) => entry.key === column.key)?.type ?? column.type,
        }));
        return HttpResponse.json(dataset);
      }),
    ),
    http.delete(
      "/api/presentations/:id/datasets/:datasetId",
      guarded(({ params }) => {
        const record = find(params["id"]);
        if (record !== undefined) {
          record.datasets = record.datasets.filter((dataset) => dataset.id !== Number(params["datasetId"]));
        }
        return new HttpResponse(null, { status: 204 });
      }),
    ),
    http.put(
      "/api/presentations/:id/datasets/:datasetId/file",
      guarded(({ params }) => {
        const record = find(params["id"]);
        const dataset = record?.datasets.find((entry) => entry.id === Number(params["datasetId"]));
        if (record === undefined || dataset === undefined) {
          return failure(404, "dataset_not_found", "No encontramos esa tabla.");
        }
        dataset.version += 1;
        record.revision += 1;
        return HttpResponse.json({
          dataset,
          recalculated: dataset.used_by.length,
          needs_review: [],
          revision: record.revision,
        });
      }),
    ),
    http.post(
      "/api/presentations/:id/datasets/:datasetId/findings/:findingId/slide",
      guarded(async ({ params }) => {
        const record = find(params["id"]);
        if (record === undefined) {
          return notFound();
        }
        const before = structuredClone(record.slides);
        record.nextSlideId += 1;
        const dataset = record.datasets.find((entry) => entry.id === Number(params["datasetId"]));
        const finding = dataset?.findings.find((entry) => entry.id === params["findingId"]);
        const slide: Slide = {
          id: record.nextSlideId,
          position: record.slides.length + 1,
          layout: "stat",
          elements: [
            {
              id: "e1",
              type: "title",
              slot: "title",
              text: finding?.text.replace(/\{\{f1\}\}/g, finding.figure.text) ?? "Hallazgo",
            },
            { id: "e2", type: "stat", slot: "stat", figure: "f1", label: "Cifra del hallazgo", comparison: null },
          ],
          figures: { f1: finding?.figure ?? ({} as never) },
          notes: "",
          citations: [],
          review: [],
        };
        record.slides.push(slide);
        commit(record, "Agregó una diapositiva desde un hallazgo", [slide.id], before);
        const presentation = presentationOf(record);
        return HttpResponse.json(
          {
            slide,
            revision: record.revision,
            can: presentation.can,
            undo_label: presentation.undo_label,
            redo_label: presentation.redo_label,
          },
          { status: 201 },
        );
      }),
    ),
    http.get(
      "/api/presentations/:id/images",
      guarded(({ params }) => {
        const record = find(params["id"]);
        return record === undefined ? notFound() : HttpResponse.json({ items: record.images, next_cursor: null });
      }),
    ),
    http.post(
      "/api/presentations/:id/images",
      guarded(async ({ params, request }) => {
        const record = find(params["id"]);
        if (record === undefined) {
          return notFound();
        }
        const body = (await request.json()) as { upload_id: number };
        const upload = world.uploads.get(body.upload_id);
        const asset = {
          id: body.upload_id,
          kind: "image" as const,
          name: upload?.name ?? "imagen.png",
          media_type: "image/png" as const,
          width: 1600,
          height: 900,
          byte_size: upload?.byte_size ?? 1000,
          created_at: stamp(),
        };
        record.images.push(asset);
        return HttpResponse.json(asset, { status: 201 });
      }),
    ),
    http.get(
      "/api/presentations/:id/images/:assetId",
      ({ params }) =>
        new HttpResponse(placeholderSvg(Number(params["assetId"])), { headers: { "Content-Type": "image/svg+xml" } }),
    ),

    http.post(
      "/api/presentations/:id/exports",
      guarded(async ({ params, request }) => {
        const record = find(params["id"]);
        if (record === undefined) {
          return notFound();
        }
        const body = (await request.json()) as { format: "pdf" | "pptx" };
        world.nextId += 1;
        const created: Presentation["created_at"] = stamp();
        const item = {
          id: world.nextId,
          format: body.format,
          status: "queued" as "queued" | "rendering" | "ready" | "failed",
          revision: record.revision,
          file_name: `${record.title.replace(/[^\p{L}\p{N}]+/gu, "-").toLowerCase()}.${body.format}`,
          byte_size: null as number | null,
          failure: null,
          created_at: created,
          finished_at: null as string | null,
          expires_at: null as string | null,
        };
        record.exports.push(item);
        setTimeout(() => (item.status = "rendering"), 700);
        setTimeout(() => {
          item.status = shouldFail("export") ? "failed" : "ready";
          item.byte_size = body.format === "pdf" ? 1_840_000 : 920_000;
          item.finished_at = stamp();
          item.expires_at = new Date(Date.now() + 86_400_000).toISOString();
        }, 2600);
        return HttpResponse.json(item, { status: 202 });
      }),
    ),
    http.get(
      "/api/presentations/:id/exports/:exportId",
      guarded(({ params }) => {
        const record = find(params["id"]);
        const item = record?.exports.find((entry) => entry.id === Number(params["exportId"]));
        if (item === undefined) {
          return failure(404, "not_found", "No encontramos esa exportación.");
        }
        return HttpResponse.json(
          item.status === "failed"
            ? { ...item, failure: { error: "No pudimos generar el archivo. Intenta de nuevo.", code: "export_failed" } }
            : item,
        );
      }),
    ),
    http.get(
      "/api/presentations/:id/exports/:exportId/file",
      () => new HttpResponse("%PDF-1.4\n%%EOF", { headers: { "Content-Type": "application/pdf" } }),
    ),

    http.get(
      "/api/templates",
      guarded(() => HttpResponse.json({ items: world.templates, next_cursor: null })),
    ),
    http.post(
      "/api/templates",
      guarded(async ({ request }) => {
        const body = (await request.json()) as { upload_id: number; name: string; family: Template["theme"]["family"] };
        if (body.name === "Repetida") {
          return failure(409, "name_taken", "Ya tienes una plantilla con ese nombre.", "name");
        }
        world.nextId += 1;
        const template: Template = {
          id: world.nextId,
          name: body.name,
          origin: "pptx",
          builtin_key: null,
          own: true,
          theme: { ...(themes[body.family] ?? instituteTheme), family: body.family },
          import_report: reportWithSubstitute,
          created_at: stamp(),
          updated_at: stamp(),
        };
        world.templates.push(template);
        return HttpResponse.json(template, { status: 201 });
      }),
    ),
    http.get(
      "/api/templates/:templateId",
      guarded(({ params }) => {
        const template = world.templates.find((entry) => entry.id === Number(params["templateId"]));
        return template === undefined
          ? failure(404, "template_not_found", "No encontramos esa plantilla.")
          : HttpResponse.json(template);
      }),
    ),
    http.patch(
      "/api/templates/:templateId",
      guarded(async ({ params, request }) => {
        const template = world.templates.find((entry) => entry.id === Number(params["templateId"]));
        if (template === undefined) {
          return failure(404, "template_not_found", "No encontramos esa plantilla.");
        }
        const body = (await request.json()) as { name: string };
        template.name = body.name;
        return HttpResponse.json(template);
      }),
    ),
    http.delete(
      "/api/templates/:templateId",
      guarded(({ params }) => {
        const id = Number(params["templateId"]);
        world.templates = world.templates.filter((entry) => entry.id !== id);
        if (world.favoriteTemplateId === id) {
          world.favoriteTemplateId = null;
        }
        return new HttpResponse(null, { status: 204 });
      }),
    ),
    http.get(
      "/api/templates/:templateId/logo",
      () => new HttpResponse(placeholderSvg(90), { headers: { "Content-Type": "image/svg+xml" } }),
    ),

    http.get(
      "/api/preferences",
      guarded(() => HttpResponse.json({ items: world.preferences, next_cursor: null })),
    ),
    http.post(
      "/api/preferences",
      guarded(async ({ request }) => {
        const body = (await request.json()) as {
          category: "language_tone" | "content" | "design" | "charts";
          text: string;
        };
        world.nextId += 1;
        const item = {
          id: world.nextId,
          category: body.category,
          text: body.text,
          origin: "manual" as const,
          presentation: null,
          created_at: stamp(),
          updated_at: stamp(),
        };
        world.preferences.unshift(item);
        return HttpResponse.json(item, { status: 201 });
      }),
    ),
    http.put(
      "/api/preferences/favorite-template",
      guarded(async ({ request }) => {
        const body = (await request.json()) as { template_id: number | null };
        world.favoriteTemplateId = body.template_id;
        return HttpResponse.json({ ...state.account, favorite_template_id: body.template_id });
      }),
    ),
    http.patch(
      "/api/preferences/:preferenceId",
      guarded(async ({ params, request }) => {
        const item = world.preferences.find((entry) => entry.id === Number(params["preferenceId"]));
        if (item === undefined) {
          return failure(404, "not_found", "No encontramos esa preferencia.");
        }
        const body = (await request.json()) as { category: typeof item.category; text: string };
        item.category = body.category;
        item.text = body.text;
        item.updated_at = stamp();
        return HttpResponse.json(item);
      }),
    ),
    http.delete(
      "/api/preferences/:preferenceId",
      guarded(({ params }) => {
        world.preferences = world.preferences.filter((entry) => entry.id !== Number(params["preferenceId"]));
        return new HttpResponse(null, { status: 204 });
      }),
    ),

    http.get(
      "/api/examples",
      guarded(() =>
        HttpResponse.json({
          items: [decks[0], decks[4], decks[1]]
            .filter((deck): deck is NonNullable<typeof deck> => deck !== undefined)
            .map((deck) => ({
              key: `ejemplo-${deck.id}`,
              title: deck.title,
              description: deck.description,
              audience: deck.audience,
              theme: deck.theme,
              cover: deck.slides[0],
              slide_count: deck.slides.length,
            })),
          next_cursor: null,
        }),
      ),
    ),
    http.get(
      "/api/examples/:key",
      guarded(({ params }) => {
        const deck = decks.find((entry) => `ejemplo-${entry.id}` === params["key"]);
        if (deck === undefined) {
          return failure(404, "not_found", "No encontramos ese ejemplo.");
        }
        return HttpResponse.json({
          key: params["key"],
          title: deck.title,
          theme: deck.theme,
          slides: deck.slides,
          images: Object.fromEntries(
            [60, 61, 62].map((id) => [String(id), `/api/presentations/${deck.id}/images/${id}`]),
          ),
        });
      }),
    ),
    http.post(
      "/api/examples/:key/copy",
      guarded(({ params }) => {
        const deck = decks.find((entry) => `ejemplo-${entry.id}` === params["key"]);
        if (deck === undefined) {
          return failure(404, "not_found", "No encontramos ese ejemplo.");
        }
        world.nextId += 1;
        const record = recordFromDeck({ ...deck, id: world.nextId, daysAgo: 0 });
        world.records.unshift(record);
        return HttpResponse.json(presentationOf(record), { status: 201 });
      }),
    ),

    http.get("/api/shared/:token", ({ params }) => {
      const record = world.records.find((entry) => entry.share === params["token"]);
      if (record === undefined) {
        return failure(
          404,
          "share_link_invalid",
          "Este enlace ya no está disponible. Pide uno nuevo a quien lo compartió.",
        );
      }
      return HttpResponse.json({
        title: record.title,
        theme: record.theme,
        slides: record.slides.map((slide) => ({
          ...slide,
          figures: Object.fromEntries(
            Object.entries(slide.figures).map(([key, figureValue]) => [key, { ...figureValue, explanation: null }]),
          ),
          citations: [],
          review: [],
          notes: "",
        })),
        updated_at: record.updatedAt,
      });
    }),
    http.get(
      "/api/shared/:token/images/:assetId",
      ({ params }) =>
        new HttpResponse(placeholderSvg(Number(params["assetId"])), { headers: { "Content-Type": "image/svg+xml" } }),
    ),
  ];
}
