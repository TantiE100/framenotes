import type { Theme } from "@/lib/types.ts";

type Entry = { family: string; load: () => Promise<unknown> };

const catalog: Record<string, Entry> = {
  "Source Serif 4": {
    family: '"Source Serif 4 Variable"',
    load: () =>
      Promise.all([
        import("@fontsource-variable/source-serif-4/wght.css"),
        import("@fontsource-variable/source-serif-4/wght-italic.css"),
      ]),
  },
  "Source Sans 3": {
    family: '"Source Sans 3 Variable"',
    load: () => import("@fontsource-variable/source-sans-3/wght.css"),
  },
  Inter: { family: '"Inter Variable"', load: () => import("@fontsource-variable/inter/wght.css") },
  Montserrat: { family: '"Montserrat Variable"', load: () => import("@fontsource-variable/montserrat/wght.css") },
  "Open Sans": { family: '"Open Sans Variable"', load: () => import("@fontsource-variable/open-sans/wght.css") },
  Roboto: { family: '"Roboto Variable"', load: () => import("@fontsource-variable/roboto/wght.css") },
  Nunito: {
    family: '"Nunito Variable"',
    load: () =>
      Promise.all([
        import("@fontsource-variable/nunito/wght.css"),
        import("@fontsource-variable/nunito/wght-italic.css"),
      ]),
  },
  Lato: {
    family: "Lato",
    load: () =>
      Promise.all([
        import("@fontsource/lato/latin-400.css"),
        import("@fontsource/lato/latin-700.css"),
        import("@fontsource/lato/latin-400-italic.css"),
      ]),
  },
  Poppins: {
    family: "Poppins",
    load: () =>
      Promise.all([
        import("@fontsource/poppins/latin-400.css"),
        import("@fontsource/poppins/latin-600.css"),
        import("@fontsource/poppins/latin-700.css"),
      ]),
  },
  Merriweather: {
    family: "Merriweather",
    load: () =>
      Promise.all([
        import("@fontsource/merriweather/latin-400.css"),
        import("@fontsource/merriweather/latin-700.css"),
        import("@fontsource/merriweather/latin-400-italic.css"),
      ]),
  },
  Carlito: {
    family: "Carlito",
    load: () =>
      Promise.all([
        import("@fontsource/carlito/latin-400.css"),
        import("@fontsource/carlito/latin-700.css"),
        import("@fontsource/carlito/latin-400-italic.css"),
      ]),
  },
  Caladea: {
    family: "Caladea",
    load: () =>
      Promise.all([
        import("@fontsource/caladea/latin-400.css"),
        import("@fontsource/caladea/latin-700.css"),
        import("@fontsource/caladea/latin-400-italic.css"),
      ]),
  },
  Arimo: {
    family: "Arimo",
    load: () =>
      Promise.all([
        import("@fontsource/arimo/latin-400.css"),
        import("@fontsource/arimo/latin-700.css"),
        import("@fontsource/arimo/latin-400-italic.css"),
      ]),
  },
  Tinos: {
    family: "Tinos",
    load: () =>
      Promise.all([
        import("@fontsource/tinos/latin-400.css"),
        import("@fontsource/tinos/latin-700.css"),
        import("@fontsource/tinos/latin-400-italic.css"),
      ]),
  },
  Cousine: {
    family: "Cousine",
    load: () => Promise.all([import("@fontsource/cousine/latin-400.css"), import("@fontsource/cousine/latin-700.css")]),
  },
  Gelasio: {
    family: "Gelasio",
    load: () =>
      Promise.all([
        import("@fontsource/gelasio/latin-400.css"),
        import("@fontsource/gelasio/latin-700.css"),
        import("@fontsource/gelasio/latin-400-italic.css"),
      ]),
  },
};

const generic = "ui-sans-serif, system-ui, sans-serif";

export function fontStack(name: string): string {
  const entry = catalog[name];
  return entry === undefined ? generic : `${entry.family}, ${generic}`;
}

const loaded = new Map<string, Promise<unknown>>();

export function loadFont(name: string): Promise<unknown> {
  const entry = catalog[name];
  if (entry === undefined) {
    return Promise.resolve();
  }
  let pending = loaded.get(name);
  if (pending === undefined) {
    pending = entry.load();
    loaded.set(name, pending);
  }
  return pending;
}

export async function loadThemeFonts(theme: Theme): Promise<void> {
  await Promise.all([loadFont(theme.fonts.heading.web), loadFont(theme.fonts.body.web)]);
  if (typeof document !== "undefined" && "fonts" in document) {
    await document.fonts.ready;
  }
}
