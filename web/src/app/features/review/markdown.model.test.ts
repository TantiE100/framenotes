import { describe, expect, it } from "vitest";
import { parseInline, parseMarkdown } from "./markdown.model";

describe("parseInline", () => {
  it("returns plain text as is", () => {
    expect(parseInline("Hola mundo")).toEqual([{ kind: "text", text: "Hola mundo" }]);
  });

  it("finds bold between text", () => {
    expect(parseInline("Falta **una tarea** por cerrar")).toEqual([
      { kind: "text", text: "Falta " },
      { kind: "bold", text: "una tarea" },
      { kind: "text", text: " por cerrar" },
    ]);
  });

  it("turns a citation into its version and milliseconds", () => {
    expect(parseInline("Se dice en [v2 · 01:23] claramente")).toEqual([
      { kind: "text", text: "Se dice en " },
      { kind: "cite", version: 2, ms: 83000, label: "v2 · 01:23" },
      { kind: "text", text: " claramente" },
    ]);
  });

  it("accepts a citation with frames and several citations", () => {
    const result = parseInline("[v1 · 00:05:12] y [v10 · 12:00]");
    expect(result.filter((part) => part.kind === "cite")).toEqual([
      { kind: "cite", version: 1, ms: 5000, label: "v1 · 00:05:12" },
      { kind: "cite", version: 10, ms: 720000, label: "v10 · 12:00" },
    ]);
  });

  it("leaves an unclosed bold marker and a malformed citation as text", () => {
    expect(parseInline("**sin cerrar")).toEqual([{ kind: "text", text: "**sin cerrar" }]);
    expect(parseInline("[v2 - 1:2]")).toEqual([{ kind: "text", text: "[v2 - 1:2]" }]);
  });

  it("turns a citation inside bold into a citation", () => {
    expect(parseInline("**[v1 · 00:03]**: dijo esto")).toEqual([
      { kind: "cite", version: 1, ms: 3000, label: "v1 · 00:03" },
      { kind: "text", text: ": dijo esto" },
    ]);
  });

  it("reads italic and keeps a lone asterisk as text", () => {
    expect(parseInline("Dijo *«más grande»* y 2 * 3")).toEqual([
      { kind: "text", text: "Dijo " },
      { kind: "italic", text: "«más grande»" },
      { kind: "text", text: " y 2 * 3" },
    ]);
  });

  it("never produces markup from angle brackets", () => {
    expect(parseInline("<b>x</b>")).toEqual([{ kind: "text", text: "<b>x</b>" }]);
  });
});

describe("parseMarkdown", () => {
  it("splits paragraphs on blank lines", () => {
    const blocks = parseMarkdown("Uno\ndos\n\nTres");
    expect(blocks).toHaveLength(2);
    expect(blocks[0]).toEqual({ kind: "paragraph", inlines: [{ kind: "text", text: "Uno dos" }] });
  });

  it("builds bullet and numbered lists", () => {
    const blocks = parseMarkdown("Pendiente:\n- **Logo** más grande\n- Subtítulos\n\n1. Primero\n2. Segundo");
    expect(blocks.map((block) => block.kind)).toEqual(["paragraph", "list", "list"]);
    const bullets = blocks[1];
    expect(bullets?.kind === "list" && bullets.ordered).toBe(false);
    expect(bullets?.kind === "list" && bullets.items).toHaveLength(2);
    const numbers = blocks[2];
    expect(numbers?.kind === "list" && numbers.ordered).toBe(true);
  });

  it("starts a new list when the kind changes", () => {
    const blocks = parseMarkdown("- a\n1. b");
    expect(blocks.map((block) => block.kind === "list" && block.ordered)).toEqual([false, true]);
  });

  it("shows a heading as bold", () => {
    expect(parseMarkdown("## Resumen")).toEqual([{ kind: "paragraph", inlines: [{ kind: "bold", text: "Resumen" }] }]);
  });

  it("keeps quoted lines apart from the paragraph around them", () => {
    const blocks = parseMarkdown("Dijo:\n> «Más grande»\n> y azul\nFin");
    expect(blocks).toEqual([
      { kind: "paragraph", inlines: [{ kind: "text", text: "Dijo:" }] },
      { kind: "quote", inlines: [{ kind: "text", text: "«Más grande» y azul" }] },
      { kind: "paragraph", inlines: [{ kind: "text", text: "Fin" }] },
    ]);
  });

  it("returns nothing for an empty text", () => {
    expect(parseMarkdown("")).toEqual([]);
  });
});
