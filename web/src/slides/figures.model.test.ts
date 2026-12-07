import { describe, expect, it } from "vitest";
import type { Figure } from "@/lib/types.ts";
import { keysIn, resolveText, splitFigures } from "@/slides/figures.model.ts";

const figure = (text: string): Figure => ({
  text,
  value: 1,
  explanation: "Suma",
  formula: null,
  format: { style: "number", decimals: 0, scale: "one", unit: null },
  status: "ok",
});

describe("splitFigures", () => {
  it("splits text and markers in order", () => {
    expect(splitFigures("El Norte vendió {{f1}}, {{f2}} más.")).toEqual([
      { type: "text", text: "El Norte vendió " },
      { type: "figure", key: "f1" },
      { type: "text", text: ", " },
      { type: "figure", key: "f2" },
      { type: "text", text: " más." },
    ]);
  });

  it("returns one text piece when there are no markers", () => {
    expect(splitFigures("Sin cifras")).toEqual([{ type: "text", text: "Sin cifras" }]);
    expect(splitFigures("")).toEqual([]);
  });
});

describe("resolveText", () => {
  it("writes the text of each figure and a dash for a missing one", () => {
    const figures = { f1: figure("Bs 1 225 418") };
    expect(resolveText("Ventas {{f1}} y {{f9}}", figures)).toBe("Ventas Bs 1 225 418 y —");
  });
});

describe("keysIn", () => {
  it("lists the figure keys of a text", () => {
    expect(keysIn("{{f1}} y {{f12}}")).toEqual(["f1", "f12"]);
  });
});
