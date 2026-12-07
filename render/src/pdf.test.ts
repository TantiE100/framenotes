import { PDFDocument } from "pdf-lib";
import { describe, expect, it } from "vitest";
import { stamp } from "./pdf.ts";

describe("stamp", () => {
  it("sets title, author and creator", async () => {
    const source = await PDFDocument.create();
    source.addPage([1920, 1080]);
    const result = await PDFDocument.load(await stamp(await source.save(), "Resultados 2026", "Ana Ejemplo"));
    expect(result.getTitle()).toBe("Resultados 2026");
    expect(result.getAuthor()).toBe("Ana Ejemplo");
    expect(result.getCreator()).toBe("Framenotes");
  });
});
