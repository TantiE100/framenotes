import { describe, expect, it } from "vitest";
import { reportHeadline } from "@/features/templates/templates.model.ts";

const font = (match: "same" | "metric_clone" | "substitute") => ({
  role: "body" as const,
  original: "A",
  web: "B",
  office: "C",
  match,
});

describe("reportHeadline", () => {
  it("says it was clean when nothing was changed", () => {
    expect(
      reportHeadline({
        colors_from: "theme",
        fonts: [font("same")],
        logo_found: true,
        contrast_adjusted: false,
        notes: [],
      }),
    ).toBe("Se importó sin cambios relevantes.");
  });

  it("lists the substitutions, the contrast fix and the missing logo", () => {
    expect(
      reportHeadline({
        colors_from: "slides",
        fonts: [font("substitute"), font("substitute")],
        logo_found: false,
        contrast_adjusted: true,
        notes: [],
      }),
    ).toBe("2 tipografías sustituidas · contraste ajustado · sin logo");
  });
});
