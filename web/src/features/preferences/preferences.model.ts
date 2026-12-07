import { limits } from "@/lib/limits.gen.ts";
import type { Preference, PreferenceCategory } from "@/lib/types.ts";

export const categories: Array<{ id: PreferenceCategory; label: string; hint: string }> = [
  { id: "language_tone", label: "Idioma y tono", hint: "Cómo se escribe: registro, voz, vocabulario" },
  { id: "content", label: "Contenido", hint: "Qué se incluye y cuánto" },
  { id: "design", label: "Diseño", hint: "Cómo se ve: íconos, énfasis, composición" },
  { id: "charts", label: "Gráficos", hint: "Tipos, fuentes y formato de cifras" },
];

export function groupPreferences(
  items: Preference[],
): Array<{ category: (typeof categories)[number]; items: Preference[] }> {
  return categories.map((category) => ({ category, items: items.filter((item) => item.category === category.id) }));
}

export function validateText(text: string): string | null {
  const length = text.trim().length;
  if (length < limits.PreferenceInput.text.minLength) {
    return `Escríbela con al menos ${limits.PreferenceInput.text.minLength} caracteres.`;
  }
  if (length > limits.PreferenceInput.text.maxLength) {
    return `Usa hasta ${limits.PreferenceInput.text.maxLength} caracteres.`;
  }
  return null;
}
