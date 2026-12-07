import { describe, expect, it } from "vitest";
import { type Attachment, canSubmit, checkFile, uploadRefs } from "@/features/home/home.model.ts";
import { limitsBody } from "@/test/handlers.ts";

const done = (name: string): Attachment => ({
  key: name,
  name,
  size: 10,
  status: "done",
  upload: { id: 7 } as never,
  error: null,
});

describe("checkFile", () => {
  it("accepts a supported file and rejects unknown extensions", () => {
    expect(checkFile({ name: "ventas.xlsx", size: 1000 }, [], limitsBody as never)).toBeNull();
    expect(checkFile({ name: "virus.exe", size: 1000 }, [], limitsBody as never)).toMatch(/no se puede usar/);
  });

  it("rejects files over the size and the count of their group", () => {
    expect(checkFile({ name: "grande.pdf", size: limitsBody.sources.max_bytes + 1 }, [], limitsBody as never)).toMatch(
      /Pesa más/,
    );
    const full = Array.from({ length: limitsBody.sources.max_count }, (_, index) => done(`doc${index}.pdf`));
    expect(checkFile({ name: "otro.pdf", size: 10 }, full, limitsBody as never)).toMatch(/máximo/);
    expect(checkFile({ name: "otro.xlsx", size: 10 }, full, limitsBody as never)).toBeNull();
  });
});

describe("canSubmit", () => {
  it("needs text within the limit and no upload in progress", () => {
    expect(canSubmit("   ", [], false)).toBe(false);
    expect(canSubmit("Ventas", [], false)).toBe(true);
    expect(canSubmit("Ventas", [], true)).toBe(false);
    expect(canSubmit("a".repeat(4001), [], false)).toBe(false);
    expect(canSubmit("a".repeat(4000), [], false)).toBe(true);
    expect(canSubmit("Ventas", [{ ...done("a.pdf"), status: "uploading" }], false)).toBe(false);
  });

  it("builds the upload refs from finished attachments", () => {
    expect(uploadRefs([done("a.pdf")])).toEqual([{ upload_id: 7, sheet: null }]);
  });
});
