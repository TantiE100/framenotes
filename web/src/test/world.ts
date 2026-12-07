import type {
  Asset,
  Dataset,
  Export,
  Finding,
  ImportReport,
  Message,
  Preference,
  Presentation,
  Revision,
  Run,
  Slide,
  Source,
  Template,
  Theme,
  Upload,
} from "@/lib/types.ts";
import { type Deck, decks } from "@/test/decks.ts";
import { families, familyNames, instituteTheme, themes } from "@/test/themes.ts";

export type Scenario = "rich" | "sparse" | "empty";

export type Snapshot = { revision: number; before: Slide[]; after: Slide[]; theme: Theme };

export type Record = {
  id: number;
  title: string;
  templateId: number | null;
  theme: Theme;
  slides: Slide[];
  revision: number;
  revisions: Revision[];
  snapshots: Snapshot[];
  messages: Message[];
  sources: Source[];
  datasets: Dataset[];
  images: Asset[];
  share: string | null;
  createdAt: string;
  updatedAt: string;
  prompt: string;
  activeRun: RunState | null;
  nextSlideId: number;
  exports: Export[];
};

export type RunState = {
  run: Run;
  startedAt: number;
  script: Array<{ at: number; apply: (record: Record) => void; event: { event: string; data: unknown } }>;
  cursor: number;
  log: Array<{ event: string; data: unknown }>;
  stopped: boolean;
  kind: "generate" | "chat";
  failAt: number | null;
};

export type World = {
  records: Record[];
  templates: Template[];
  preferences: Preference[];
  favoriteTemplateId: number | null;
  uploads: Map<number, Upload & { file: string }>;
  nextId: number;
  runs: Map<number, { record: number }>;
};

const ago = (days: number, hours = 0) => new Date(Date.now() - days * 86_400_000 - hours * 3_600_000).toISOString();

export function builtinTemplates(): Template[] {
  return families.map((family, position) => ({
    id: position + 1,
    name: familyNames[family],
    origin: "builtin",
    builtin_key: family,
    own: false,
    theme: themes[family],
    import_report: null,
    created_at: ago(120),
    updated_at: ago(120),
  }));
}

const importReport: ImportReport = {
  colors_from: "theme",
  fonts: [
    { role: "heading", original: "Montserrat", web: "Montserrat", office: "Montserrat", match: "same" },
    { role: "body", original: "Open Sans", web: "Open Sans", office: "Open Sans", match: "same" },
  ],
  logo_found: true,
  contrast_adjusted: false,
  notes: [
    "Se tomaron la paleta y las tipografías del tema del archivo.",
    "El logo se encontró repetido en las 6 diapositivas del archivo.",
  ],
};

export const reportWithSubstitute: ImportReport = {
  colors_from: "slides",
  fonts: [
    { role: "heading", original: "Georgia", web: "Gelasio", office: "Georgia", match: "metric_clone" },
    { role: "body", original: "Century Gothic", web: "Nunito", office: "Century Gothic", match: "substitute" },
  ],
  logo_found: false,
  contrast_adjusted: true,
  notes: [
    "El archivo usa el tema de Office por defecto: la paleta sale de los colores más usados en las diapositivas.",
    "Un color de texto se oscureció para llegar al contraste AA.",
  ],
};

function ownTemplates(): Template[] {
  return [
    {
      id: 6,
      name: "Instituto Ejemplo",
      origin: "pptx",
      builtin_key: null,
      own: true,
      theme: instituteTheme,
      import_report: importReport,
      created_at: ago(20),
      updated_at: ago(20),
    },
    {
      id: 7,
      name: "Ventas · directorio",
      origin: "presentation",
      builtin_key: null,
      own: true,
      theme: themes.executive,
      import_report: null,
      created_at: ago(9),
      updated_at: ago(9),
    },
  ];
}

const preferenceRows = (): Preference[] => [
  {
    id: 1,
    category: "language_tone",
    text: "Escribe en español neutro, sin voseo y con tono formal.",
    origin: "manual",
    presentation: null,
    created_at: ago(40),
    updated_at: ago(40),
  },
  {
    id: 2,
    category: "content",
    text: "Máximo cuatro viñetas por diapositiva.",
    origin: "offer",
    presentation: { id: 1, title: "Resultados de ventas 2026" },
    created_at: ago(12),
    updated_at: ago(12),
  },
  {
    id: 3,
    category: "content",
    text: "Cierra siempre con una diapositiva de próximos pasos.",
    origin: "manual",
    presentation: null,
    created_at: ago(30),
    updated_at: ago(30),
  },
  {
    id: 4,
    category: "design",
    text: "Sin emojis ni íconos decorativos en los títulos.",
    origin: "offer",
    presentation: { id: 2, title: "Defensa del proyecto de grado" },
    created_at: ago(8),
    updated_at: ago(8),
  },
  {
    id: 5,
    category: "charts",
    text: "Muestra la fuente al pie de cada gráfico.",
    origin: "manual",
    presentation: null,
    created_at: ago(25),
    updated_at: ago(25),
  },
  {
    id: 6,
    category: "charts",
    text: "Prefiere barras horizontales cuando los nombres son largos.",
    origin: "manual",
    presentation: null,
    created_at: ago(14),
    updated_at: ago(14),
  },
];

function sourceRows(deck: Deck): Source[] {
  return deck.sources.map((entry, position) => {
    const id = deck.id * 10 + position + 1;
    return {
      id,
      name: entry.name,
      kind: entry.kind,
      byte_size: entry.size,
      pages: entry.pages,
      summary: entry.summary,
      outline: entry.outline,
      status: "ready",
      failure: null,
      slide_ids: deck.slides
        .filter((slide) => slide.citations.some((citation) => citation.source_name === entry.name))
        .map((slide) => slide.id),
      created_at: ago(deck.daysAgo + 1),
    };
  });
}

function findingsFor(deck: Deck): Finding[] {
  if (deck.datasets.length === 0) {
    return [];
  }
  const figure = (text: string, explanation: string) => ({
    text,
    value: 1,
    explanation,
    formula: null,
    format: { style: "number" as const, decimals: 0, scale: "one" as const, unit: null },
    status: "ok" as const,
  });
  if (deck.id === 1) {
    return [
      {
        id: "h1",
        text: "El Norte vendió {{f1}} en 2026, la región con más ventas.",
        figure: figure("Bs 1 225 418", "Suma de Total (Bs) donde Región es Norte y Fecha está en 2026"),
        query: null,
        layout: "stat",
      },
      {
        id: "h2",
        text: "Diciembre concentra {{f1}} de las ventas del año.",
        figure: figure("10,4 %", "Participación de diciembre en la suma de Total (Bs) de 2026"),
        query: null,
        layout: "stat",
      },
      {
        id: "h3",
        text: "El producto más vendido fue Café molido 500 g.",
        figure: figure("Bs 612 400", "Suma de Total (Bs) del producto Café molido 500 g"),
        query: {
          dataset_id: 7,
          filters: [],
          group_by: [{ column: "producto", bucket: null }],
          measures: [{ column: "total_bs", aggregate: "sum" }],
          order_by: [{ output: 1, direction: "desc" }],
          limit: 5,
        },
        layout: "chart",
      },
    ];
  }
  return [
    {
      id: "h1",
      text: "La nota promedio es {{f1}} sobre 5.",
      figure: figure("4,3", "Promedio de Nota"),
      query: null,
      layout: "stat",
    },
  ];
}

function datasetRows(deck: Deck): Dataset[] {
  return deck.datasets.map((entry, position) => ({
    id: deck.id * 10 + position + 7,
    name: entry.name,
    file_name: entry.file,
    sheet: entry.sheet,
    sheets:
      entry.sheet === null
        ? [{ name: entry.file, rows: entry.rows, columns: entry.columns.length }]
        : [
            { name: entry.sheet, rows: entry.rows, columns: entry.columns.length },
            { name: "Metas", rows: 12, columns: 3 },
            { name: "Productos", rows: 48, columns: 4 },
          ],
    columns: entry.columns.map((column) => ({
      key: column.key,
      label: column.label,
      type: column.type,
      detected_type: column.detected,
      empty_count: column.empty,
    })),
    row_count: entry.rows,
    preview: entry.preview,
    version: 1,
    findings_status: "ready",
    findings: position === 0 ? findingsFor(deck) : [],
    used_by: (position === 0 ? deck.slides : []).flatMap((slide) =>
      slide.elements
        .filter((element) => (element.type === "chart" || element.type === "table") && element.query !== null)
        .map((element) => ({ slide_id: slide.id, element_id: element.id })),
    ),
    created_at: ago(deck.daysAgo + 1),
    updated_at: ago(deck.daysAgo + 1),
  }));
}

function messagesFor(deck: Deck, runBase: number): Message[] {
  if (deck.id !== 1) {
    return [];
  }
  const run = (
    id: number,
    text: string,
    steps: Array<[string, Run["steps"][number]["tool"], number[]]>,
    extra: Partial<Run> = {},
  ): Run => ({
    id,
    kind: id === runBase ? "generate" : "chat",
    status: "completed",
    text,
    steps: steps.map(([summary, tool, slideIds], position) => ({
      id: id * 10 + position,
      position: position + 1,
      tool,
      summary,
      status: "done",
      slide_ids: slideIds,
      error: null,
    })),
    outline: null,
    slide_ids: [...new Set(steps.flatMap(([, , ids]) => ids))],
    applied_preferences: [],
    offer: null,
    confirmation: null,
    suggestions: [],
    failure: null,
    revision_id: id,
    can_undo: false,
    created_at: ago(0, 3),
    finished_at: ago(0, 3),
    ...extra,
  });
  const message = (
    id: number,
    role: "user" | "assistant",
    text: string,
    runValue: Run | null,
    selection: Message["selection"] = null,
  ): Message => ({ id, role, text, selection, run: runValue, created_at: ago(0, 3 - id * 0.1) });
  return [
    message(1, "user", deck.prompt, null),
    message(
      2,
      "assistant",
      "Armé 11 diapositivas con la plantilla Ejecutiva. Apliqué tu preferencia de máximo cuatro viñetas y marqué como pendientes las metas de 2027, que no están en tus fuentes.",
      run(
        runBase,
        "Armé 11 diapositivas con la plantilla Ejecutiva. Apliqué tu preferencia de máximo cuatro viñetas y marqué como pendientes las metas de 2027, que no están en tus fuentes.",
        [
          ["Leyó plan-comercial.pdf, páginas 2 a 4", "read_source", []],
          ["Consultó Ventas: total por región en 2026", "query_data", []],
          ["Calculó la variación del Norte", "calculate", []],
          ["Propuso un esquema de 11 diapositivas", "set_outline", []],
          ["Creó la diapositiva 3", "create_slide", [103]],
          ["Creó la diapositiva 4", "create_slide", [104]],
        ],
        {
          applied_preferences: [{ id: 2, text: "Máximo cuatro viñetas por diapositiva." }],
          suggestions: ["Agrega una diapositiva con los riesgos", "Compara solo el Norte y el Sur en el gráfico 4"],
        },
      ),
    ),
    message(3, "user", "En el gráfico de la diapositiva 4 compara solo el Norte y el Sur", null, {
      slide_id: 104,
      element_id: "e2",
    }),
    message(
      4,
      "assistant",
      "Dejé el gráfico con el Norte y el Sur. Las demás diapositivas no cambiaron.",
      run(
        runBase + 1,
        "Dejé el gráfico con el Norte y el Sur. Las demás diapositivas no cambiaron.",
        [
          ["Consultó Ventas: total del Norte y el Sur por año", "query_data", []],
          ["Cambió la diapositiva 4", "update_slide", [104]],
        ],
        { can_undo: true },
      ),
    ),
    message(5, "user", "Máximo cuatro viñetas por diapositiva", null),
    message(
      6,
      "assistant",
      "Listo: dejé cuatro viñetas en la diapositiva 2. ¿Quieres que lo recuerde para tus próximas presentaciones?",
      run(
        runBase + 2,
        "Listo: dejé cuatro viñetas en la diapositiva 2. ¿Quieres que lo recuerde para tus próximas presentaciones?",
        [["Cambió la diapositiva 2", "update_slide", [102]]],
        { offer: { id: 9, category: "content", text: "Máximo cuatro viñetas por diapositiva.", status: "pending" } },
      ),
    ),
  ];
}

function revisionRows(deck: Deck): Revision[] {
  if (deck.id !== 1) {
    return [
      {
        id: 1,
        number: 1,
        author: "system",
        summary: "Se creó la presentación",
        run_id: null,
        slide_ids: [],
        created_at: ago(deck.daysAgo, 2),
        undone_at: null,
        can_restore: false,
        can_revert: false,
      },
    ];
  }
  const rows: Array<[Revision["author"], string, number[], number | null]> = [
    ["agent", deck.prompt, deck.slides.map((slide) => slide.id), 1],
    ["user", "Editó el título de la diapositiva 3", [103], null],
    ["agent", "Cambió la diapositiva 4", [104], 2],
    ["user", "Cambió las notas de la diapositiva 6", [106], null],
    ["agent", "Cambió la diapositiva 2", [102], 3],
    ["user", "Reordenó las diapositivas", [], null],
    ["system", "Se recalcularon 3 gráficos al reemplazar ventas.xlsx", [104, 106, 107], null],
    ["user", "Editó el título de la diapositiva 7", [107], null],
    ["user", "Cambió el diseño de la diapositiva 10", [110], null],
  ];
  return rows
    .map(([author, summary, slideIds, runId], position) => ({
      id: position + 1,
      number: position + 1,
      author,
      summary,
      run_id: runId,
      slide_ids: slideIds,
      created_at: ago(0, 9 - position),
      undone_at: null,
      can_restore: position < rows.length - 1,
      can_revert: author === "agent" && position > 0,
    }))
    .reverse();
}

export function recordFromDeck(deck: Deck): Record {
  const slides = deck.slides.map((slide) => structuredClone(slide));
  const revisions = revisionRows(deck);
  return {
    id: deck.id,
    title: deck.title,
    templateId: deck.templateKey === "institute" ? 6 : families.indexOf(deck.templateKey) + 1,
    theme: deck.theme,
    slides,
    revision: revisions.length,
    revisions,
    snapshots: [],
    messages: messagesFor(deck, 1),
    sources: sourceRows(deck),
    datasets: datasetRows(deck),
    images: Object.entries({ 60: "cancha.png", 61: "reserva.png", 62: "grafico.png", 90: "logo-instituto.png" })
      .filter(
        ([id]) =>
          slides.some((slide) =>
            slide.elements.some((element) => element.type === "image" && element.asset_id === Number(id)),
          ) ||
          (deck.id === 6 && id === "90"),
      )
      .map(([id, name]) => ({
        id: Number(id),
        kind: Number(id) === 90 ? ("logo" as const) : ("image" as const),
        name,
        media_type: "image/png" as const,
        width: 1600,
        height: 900,
        byte_size: 184_000,
        created_at: ago(deck.daysAgo + 1),
      })),
    share: deck.id === 1 ? "revision-demo" : null,
    createdAt: ago(deck.daysAgo + 1),
    updatedAt: ago(deck.daysAgo),
    prompt: deck.prompt,
    activeRun: null,
    nextSlideId: deck.id * 100 + 50,
    exports: [],
  };
}

export function createWorld(scenario: Scenario): World {
  const chosen = scenario === "rich" ? decks : scenario === "sparse" ? decks.slice(4, 5) : [];
  const records = chosen.map(recordFromDeck);
  if (scenario === "sparse") {
    const only = records[0];
    if (only !== undefined) {
      only.messages = [];
      only.sources = [];
      only.datasets = [];
    }
  }
  return {
    records,
    templates: scenario === "rich" ? [...builtinTemplates(), ...ownTemplates()] : builtinTemplates(),
    preferences: scenario === "rich" ? preferenceRows() : scenario === "sparse" ? preferenceRows().slice(0, 1) : [],
    favoriteTemplateId: scenario === "empty" ? null : 2,
    uploads: new Map(),
    nextId: 1000,
    runs: new Map(),
  };
}

export function presentationOf(record: Record): Presentation {
  const canUndo = record.revisions.some((entry) => entry.undone_at === null && entry.number > 1);
  const canRedo = record.revisions.some((entry) => entry.undone_at !== null);
  const active = record.activeRun?.run ?? null;
  const running = active !== null && active.status === "running";
  const latest = record.revisions.find((entry) => entry.undone_at === null);
  return {
    id: record.id,
    title: record.title,
    template:
      record.templateId === null
        ? null
        : {
            id: record.templateId,
            name:
              record.templateId <= 5
                ? familyNames[families[record.templateId - 1] ?? "executive"]
                : record.templateId === 6
                  ? "Instituto Ejemplo"
                  : "Ventas · directorio",
          },
    theme: record.theme,
    revision: record.revision,
    slides: record.slides,
    can: { edit: !running, undo: canUndo && !running, redo: canRedo && !running, start_run: !running, export: true },
    undo_label: canUndo ? (latest?.summary ?? null) : null,
    redo_label: canRedo ? (record.revisions.find((entry) => entry.undone_at !== null)?.summary ?? null) : null,
    active_run:
      active !== null && (active.status === "running" || active.status === "awaiting_confirmation") ? active : null,
    share: { enabled: record.share !== null, token: record.share },
    created_at: record.createdAt,
    updated_at: record.updatedAt,
  };
}
