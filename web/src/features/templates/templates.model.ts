import type { Family, FontMatch, ImportReport } from "@/lib/types.ts";

export const familyOptions: Array<{ id: Family; label: string; hint: string }> = [
  { id: "academic", label: "Académica", hint: "Serif, sobria, con pie de página" },
  { id: "executive", label: "Ejecutiva", hint: "Aireada, con cifras grandes" },
  { id: "proposal", label: "Propuesta", hint: "Audaz, de bloques de color" },
  { id: "data", label: "Informe de datos", hint: "Paneles y cuadrículas" },
  { id: "class", label: "Clase", hint: "Cálida, redondeada, didáctica" },
];

export const matchLabels: Record<FontMatch["match"], string> = {
  same: "Misma tipografía",
  metric_clone: "Equivalente de igual medida",
  substitute: "Sustituta",
};

export function reportHeadline(report: ImportReport): string {
  const substituted = report.fonts.filter((font) => font.match === "substitute").length;
  if (substituted === 0 && !report.contrast_adjusted && report.logo_found) {
    return "Se importó sin cambios relevantes.";
  }
  const parts: string[] = [];
  if (substituted > 0) {
    parts.push(substituted === 1 ? "1 tipografía sustituida" : `${substituted} tipografías sustituidas`);
  }
  if (report.contrast_adjusted) {
    parts.push("contraste ajustado");
  }
  if (!report.logo_found) {
    parts.push("sin logo");
  }
  return parts.join(" · ");
}
