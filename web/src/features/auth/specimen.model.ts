import type { Slide, Theme } from "@/lib/types.ts";
import { bullets, chart, figure, slide, stat, text, title } from "@/slides/build.ts";

export const specimenTheme: Theme = {
  family: "executive",
  colors: {
    background: "#FFFFFF",
    surface: "#F4F5F7",
    text: "#0F172A",
    muted: "#64748B",
    primary: "#0F172A",
    on_primary: "#FFFFFF",
    accent: "#E8590C",
    grid: "#E2E8F0",
  },
  palette: ["#0F172A", "#E8590C", "#94A3B8", "#0E7490", "#CBD5E1", "#D97706"],
  fonts: { heading: { web: "Inter", office: "Inter" }, body: { web: "Inter", office: "Inter" } },
  logo_asset_id: null,
  transition: "fade",
};

export const specimenPrompt = "Resultados de ventas 2026 para el directorio";

export const specimenSteps = [
  "Leyó plan-comercial.pdf, páginas 2 a 4",
  "Consultó Ventas: total por región en 2026",
  "Calculó la variación del Norte",
  "Propuso un esquema de 4 diapositivas",
];

export const specimenSlides: Slide[] = [
  slide(1, 1, "cover", [
    title("e1", "Resultados de ventas 2026"),
    text("e2", "subtitle", "Distribuidora Ejemplo · Revisión para el directorio"),
  ]),
  slide(
    2,
    2,
    "stat",
    [
      title("e1", "Las ventas superaron al año anterior"),
      stat("e2", "f1", "Ventas totales de 2026", "{{f2}} más que en 2025."),
    ],
    {
      figures: {
        f1: figure("Bs 4 615 036", 4615036, "Suma de Total (Bs) en 2026", "currency"),
        f2: figure("6,2 %", 6.2, "Variación frente a 2025", "percent"),
      },
    },
  ),
  slide(3, 3, "chart", [
    title("e1", "Norte lidera el crecimiento"),
    chart(
      "e2",
      "bar",
      ["Centro", "Norte", "Occidente", "Sur"],
      [
        { name: "2025", values: [1067787, 1082418, 1107583, 1089467] },
        { name: "2026", values: [1161630, 1225417, 1187952, 1040035] },
      ],
      { unit: "Bs", measure: "Suma de Total (Bs)", source: "ventas.xlsx · suma de Total (Bs) por región y año" },
    ),
  ]),
  slide(4, 4, "title_text", [
    title("e1", "Tres prioridades para 2027"),
    bullets("e2", "body", [
      "Reabrir la ruta del valle en el Sur",
      "Repetir el modelo del Norte en Occidente",
      "Medir la satisfacción cada mes",
    ]),
  ]),
];
