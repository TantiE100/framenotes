import type { Element, Offer, Outline, Revision, Run, Slide, Step } from "@/lib/types.ts";
import { decks } from "@/test/decks.ts";
import { presentationOf, type Record, type RunState } from "@/test/world.ts";

type Event = { event: string; data: unknown };

export type ScriptEntry = RunState["script"][number];

const stepTools = {
  read: "read_source",
  query: "query_data",
  outline: "set_outline",
  create: "create_slide",
  update: "update_slide",
} as const;

export function emptyRun(id: number, kind: Run["kind"]): Run {
  return {
    id,
    kind,
    status: "running",
    text: "",
    steps: [],
    outline: null,
    slide_ids: [],
    applied_preferences: [],
    offer: null,
    confirmation: null,
    suggestions: [],
    failure: null,
    revision_id: null,
    can_undo: false,
    created_at: new Date().toISOString(),
    finished_at: null,
  };
}

function entry(at: number, event: Event, apply: (record: Record) => void = () => undefined): ScriptEntry {
  return { at, event, apply };
}

function positions(record: Record) {
  return record.slides.map((slide) => ({ slide_id: slide.id, position: slide.position }));
}

function pushRevision(
  record: Record,
  author: Revision["author"],
  summary: string,
  slideIds: number[],
  runId: number | null,
  before: Slide[],
) {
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
    author,
    summary,
    run_id: runId,
    slide_ids: slideIds,
    created_at: new Date().toISOString(),
    undone_at: null,
    can_restore: true,
    can_revert: author === "agent",
  });
  record.updatedAt = new Date().toISOString();
}

function step(run: Run, tool: Step["tool"], summary: string, status: Step["status"], slideIds: number[]): Step {
  const existing = run.steps.length + 1;
  return { id: run.id * 100 + existing, position: existing, tool, summary, status, slide_ids: slideIds, error: null };
}

function patchRun(record: Record, change: (run: Run) => void) {
  if (record.activeRun !== null) {
    change(record.activeRun.run);
  }
}

function finish(
  status: "completed" | "awaiting_confirmation",
  suggestions: string[],
  extra: (run: Run) => void = () => undefined,
): ScriptEntry {
  return entry(500, { event: "done", data: {} }, (current) => {
    patchRun(current, (run) => {
      run.status = status;
      run.suggestions = suggestions;
      run.can_undo = status === "completed";
      run.finished_at = new Date().toISOString();
      run.revision_id = current.revision;
      extra(run);
    });
    const active = current.activeRun;
    if (active !== null) {
      const last = active.script[active.script.length - 1];
      if (last !== undefined) {
        last.event.data = { status, revision: current.revision, can_undo: status === "completed" };
      }
    }
  });
}

function addStep(
  _record: Record,
  at: number,
  tool: Step["tool"],
  summary: string,
  slideIds: number[] = [],
): ScriptEntry[] {
  const holder: { value: Step | null } = { value: null };
  const begin = entry(at, { event: "step", data: null }, (current) => {
    patchRun(current, (run) => {
      holder.value = step(run, tool, summary, "running", slideIds);
      run.steps.push(holder.value);
    });
  });
  const end = entry(650, { event: "step", data: null }, (current) => {
    patchRun(current, (run) => {
      if (holder.value !== null) {
        holder.value.status = "done";
        run.slide_ids = [...new Set([...run.slide_ids, ...slideIds])];
      }
    });
  });
  const wire = (item: ScriptEntry) => {
    Object.defineProperty(item.event, "data", { get: () => holder.value, configurable: true, enumerable: true });
  };
  wire(begin);
  wire(end);
  return [begin, end];
}

function wordsOf(prompt: string): string {
  const cleaned = prompt
    .replace(/\s+/g, " ")
    .trim()
    .replace(/[.:;,]+$/, "");
  const head = cleaned.split(/[,.;:]/)[0] ?? cleaned;
  const text = head.length > 64 ? `${head.slice(0, 61).trimEnd()}…` : head;
  return text.charAt(0).toUpperCase() + text.slice(1);
}

export function generationScript(record: Record, prompt: string, fail: boolean): ScriptEntry[] {
  const source = decks[1 + (record.id % 4)] ?? decks[0];
  const deck = source ?? decks[0];
  if (deck === undefined) {
    return [];
  }
  const picked = deck.slides.slice(0, 7).map((slide) => structuredClone(slide));
  const headline = wordsOf(prompt);
  const entries: ScriptEntry[] = [];
  entries.push(
    entry(400, { event: "text", data: { text: "Voy a armar la presentación con lo que adjuntaste. " } }, (current) =>
      patchRun(current, (run) => (run.text += "Voy a armar la presentación con lo que adjuntaste. ")),
    ),
  );
  entries.push(...addStep(record, 600, stepTools.read, "Leyó los archivos adjuntos"));
  entries.push(...addStep(record, 300, stepTools.query, "Consultó los datos y calculó las cifras clave"));
  const outline: Outline = {
    title: headline,
    slides: picked.map((slide, position) => ({
      position: position + 1,
      title: slide.elements.find((element) => element.type === "title")?.text ?? `Diapositiva ${position + 1}`,
      layout: slide.layout,
    })),
    applied_preferences: [{ id: 1, text: "Escribe en español neutro, sin voseo y con tono formal." }],
  };
  entries.push(
    entry(500, { event: "outline", data: outline }, (current) =>
      patchRun(current, (run) => {
        run.outline = outline;
        run.applied_preferences = outline.applied_preferences;
      }),
    ),
  );
  entries.push(
    entry(
      300,
      {
        event: "presentation",
        data: {
          title: headline,
          template: presentationOf(record).template,
          theme: record.theme,
          revision: record.revision,
        },
      },
      (current) => {
        current.title = headline;
      },
    ),
  );
  picked.forEach((slide, position) => {
    const id = record.id * 100 + 60 + position;
    slide.id = id;
    slide.position = position + 1;
    entries.push(...addStep(record, 500, stepTools.create, `Creó la diapositiva ${position + 1}`, [id]));
    const slideEntry = entry(0, { event: "slide", data: null }, (current) => {
      current.slides.push(slide);
      current.revision += 1;
    });
    Object.defineProperty(slideEntry.event, "data", {
      get: () => ({
        change: "created",
        slide_id: id,
        slide,
        positions: [...record.slides.map((entryItem) => ({ slide_id: entryItem.id, position: entryItem.position }))],
        revision: record.revision,
      }),
      configurable: true,
      enumerable: true,
    });
    entries.push(slideEntry);
  });
  const failing = fail ? entries.length - 3 : null;
  if (failing !== null) {
    const kept = entries.slice(0, failing);
    kept.push(
      entry(
        600,
        {
          event: "error",
          data: {
            error: "La IA no respondió a tiempo. Puedes reintentar y se conserva lo que ya se armó.",
            code: "ai_unavailable",
          },
        },
        (current) =>
          patchRun(current, (run) => {
            run.status = "failed";
            run.failure = {
              error: "La IA no respondió a tiempo. Puedes reintentar y se conserva lo que ya se armó.",
              code: "ai_unavailable",
            };
            run.finished_at = new Date().toISOString();
          }),
      ),
    );
    return kept;
  }
  const text =
    "Armé 7 diapositivas con la plantilla elegida. Las cifras vienen de tus datos y cada una muestra su origen al pasar el cursor.";
  entries.push(
    entry(500, { event: "text", data: { text } }, (current) => patchRun(current, (run) => (run.text += text))),
  );
  entries.push(
    finish("completed", ["Agrega una diapositiva con los riesgos", "Hazla más corta, de 5 diapositivas"], () => {
      pushRevision(
        record,
        "agent",
        prompt,
        picked.map((slide) => slide.id),
        record.activeRun?.run.id ?? null,
        [],
      );
    }),
  );
  return entries;
}

function firstEditable(slide: Slide): Element | undefined {
  return (
    slide.elements.find((element) => element.type === "bullets") ??
    slide.elements.find((element) => element.type === "text") ??
    slide.elements.find((element) => element.type === "title")
  );
}

export function chatScript(
  record: Record,
  message: string,
  selection: { slide_id: number; element_id: string | null } | null,
  fail: boolean,
): ScriptEntry[] {
  const target = record.slides.find((slide) => slide.id === selection?.slide_id) ?? record.slides[0];
  const entries: ScriptEntry[] = [];
  const confirmWords = /elimina|borra|quita todo|rehaz/i.test(message);
  entries.push(...addStep(record, 500, stepTools.read, "Revisó la diapositiva y las fuentes"));
  if (fail) {
    entries.push(
      entry(
        600,
        {
          event: "error",
          data: { error: "La IA no respondió a tiempo. Reintenta para continuar.", code: "ai_unavailable" },
        },
        (current) =>
          patchRun(current, (run) => {
            run.status = "failed";
            run.failure = { error: "La IA no respondió a tiempo. Reintenta para continuar.", code: "ai_unavailable" };
            run.finished_at = new Date().toISOString();
          }),
      ),
    );
    return entries;
  }
  if (confirmWords && target !== undefined) {
    entries.push(
      entry(
        500,
        {
          event: "confirmation",
          data: {
            summary: `Reharía las diapositivas ${target.position} a ${Math.min(target.position + 2, record.slides.length)}: cambiaría sus textos y su diseño.`,
            slide_ids: record.slides.slice(target.position - 1, target.position + 2).map((slide) => slide.id),
          },
        },
        (current) =>
          patchRun(current, (run) => {
            run.confirmation = {
              summary: `Reharía las diapositivas ${target.position} a ${Math.min(target.position + 2, record.slides.length)}: cambiaría sus textos y su diseño.`,
              slide_ids: current.slides.slice(target.position - 1, target.position + 2).map((slide) => slide.id),
            };
          }),
      ),
    );
    entries.push(finish("awaiting_confirmation", []));
    return entries;
  }
  if (target !== undefined) {
    const before = structuredClone(record.slides);
    entries.push(...addStep(record, 400, stepTools.update, `Cambió la diapositiva ${target.position}`, [target.id]));
    const slideEntry = entry(0, { event: "slide", data: null }, (current) => {
      const slide = current.slides.find((entryItem) => entryItem.id === target.id);
      const element = slide === undefined ? undefined : firstEditable(slide);
      if (slide !== undefined && element !== undefined) {
        if (element.type === "bullets") {
          element.items = [...element.items.slice(0, 3), `Ajustado según lo pedido: ${message.slice(0, 60)}`];
        } else if (element.type === "text" || element.type === "title") {
          element.text = `${element.text.replace(/ \(ajustado\)$/, "")} (ajustado)`;
        }
      }
      current.revision += 1;
    });
    Object.defineProperty(slideEntry.event, "data", {
      get: () => ({
        change: "updated",
        slide_id: target.id,
        slide: record.slides.find((entryItem) => entryItem.id === target.id) ?? null,
        positions: positions(record),
        revision: record.revision,
      }),
      configurable: true,
      enumerable: true,
    });
    entries.push(slideEntry);
    const text = `Listo: ajusté la diapositiva ${target.position}. Las demás quedaron igual.`;
    entries.push(
      entry(400, { event: "text", data: { text } }, (current) => patchRun(current, (run) => (run.text += text))),
    );
    const offer: Offer = {
      id: record.id * 1000 + record.revision,
      category: "content",
      text: "Mantener este ajuste en mis próximas presentaciones.",
      status: "pending",
    };
    entries.push(
      entry(300, { event: "offer", data: offer }, (current) => patchRun(current, (run) => (run.offer = offer))),
    );
    entries.push(
      finish("completed", ["Compara solo dos regiones en el gráfico", "Agrega una diapositiva de cierre"], () => {
        pushRevision(
          record,
          "agent",
          `Cambió la diapositiva ${target.position}`,
          [target.id],
          record.activeRun?.run.id ?? null,
          before,
        );
      }),
    );
  }
  return entries;
}

export { presentationOf };
