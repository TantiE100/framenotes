import type { Layout, Slide } from "@/lib/types.ts";
import { bullets, chart, figure, icon, image, quote, slide, stat, table, text, title } from "@/slides/build.ts";

export type Variant = "short" | "long" | "minimal";

export const layouts: Layout[] = [
  "cover",
  "section",
  "title_text",
  "two_columns",
  "chart",
  "stat",
  "table",
  "quote",
  "image",
  "closing",
];

export const variants: Variant[] = ["short", "long", "minimal"];

const longTitle = "Los resultados del año muestran un crecimiento sostenido en todas las regiones del país";
const longText =
  "El crecimiento se explica por tres factores que conviene revisar con calma antes de decidir: la apertura de nuevas rutas, la mejora del surtido en las tiendas pequeñas y una política de precios más estable durante todo el segundo semestre, que redujo las devoluciones y las quejas de los clientes.";
const longItems = [
  "Reabrir la ruta del valle en el Sur antes de marzo para recuperar a los clientes que dejaron de comprar",
  "Repetir en Occidente el modelo de ruta semanal que funcionó en el Norte durante todo el año pasado",
  "Capacitar a los vendedores nuevos en el manejo de la tableta y del catálogo de productos completo",
  "Revisar los precios de los cinco productos que más pesan en el margen cada trimestre sin excepción",
  "Medir cada mes la satisfacción de los clientes con la encuesta corta que ya está en la aplicación",
  "Compartir los resultados con todo el equipo comercial en una reunión corta el primer lunes del mes",
];
const longQuote =
  "No es que las personas no quieran cambiar; es que nadie les muestra con datos claros que el cambio vale la pena, y entonces siguen haciendo lo que siempre han hecho aunque ya no funcione para nadie.";

const regions = ["Centro", "Norte", "Occidente", "Sur"];
const longRegions = [
  "Distribuidora Central Norte",
  "Cooperativa Occidente Sur",
  "Región Amazónica Alta",
  "Valle Cochabambino Medio",
  "Chaco Boliviano Este",
  "Altiplano Central Sur",
];

export function labSlide(layout: Layout, variant: Variant, id: number): Slide {
  const long = variant === "long";
  const minimal = variant === "minimal";
  const heading = long ? longTitle : minimal ? "Ventas" : "Norte lidera el crecimiento";
  const sub = long ? longText.slice(0, 120) : "Distribuidora Ejemplo · Revisión anual";
  const items = long
    ? longItems
    : minimal
      ? ["Una sola viñeta"]
      : ["Cómo cerró el año por región", "Qué productos empujaron el crecimiento", "Dónde no llegamos a la meta"];
  const figures = {
    f1: figure(
      long ? "Bs 4 615 036 000" : "Bs 4 615 036",
      4615036,
      "Suma de Total (Bs) en ventas.xlsx · Ventas donde Fecha está en 2026",
      "currency",
    ),
    f2: figure("6,2 %", 6.2, "Variación entre 2025 y 2026", "percent"),
  };
  const cats = long ? longRegions : regions;
  const values = long ? [1.1, 1.4, 0.9, 1.2, 1.0, 1.3] : [1067787, 1225417, 1107583, 1040035];
  switch (layout) {
    case "cover":
      return slide(
        id,
        1,
        "cover",
        minimal ? [title("e1", heading)] : [title("e1", heading), text("e2", "subtitle", sub)],
      );
    case "section":
      return slide(
        id,
        1,
        "section",
        minimal ? [title("e1", heading)] : [title("e1", heading), text("e2", "subtitle", sub), icon("e3", "flag")],
      );
    case "title_text":
      return slide(
        id,
        1,
        "title_text",
        minimal
          ? [title("e1", heading), bullets("e2", "body", items)]
          : [
              title("e1", heading),
              bullets("e2", "body", items, long ? "Prioridades para el próximo año" : null),
              icon("e3", "target"),
            ],
      );
    case "two_columns":
      return slide(
        id,
        1,
        "two_columns",
        minimal
          ? [title("e1", heading), bullets("e2", "left", items), bullets("e3", "right", items)]
          : [
              title("e1", heading),
              bullets("e2", "left", items.slice(0, long ? 6 : 2), "Cumplieron"),
              bullets("e3", "right", items.slice(0, long ? 6 : 3), "No cumplieron"),
            ],
      );
    case "chart":
      return slide(
        id,
        1,
        "chart",
        minimal
          ? [
              title("e1", heading),
              chart("e2", "bar", regions, [{ name: "2026", values: [3, 5, 4, 2] }], {
                measure: "Suma",
                source: "datos.xlsx",
              }),
            ]
          : [
              title("e1", heading),
              chart(
                "e2",
                "bar",
                cats,
                [
                  { name: "2025", values },
                  { name: "2026", values: values.map((value) => value * 1.08) },
                ],
                {
                  unit: long ? null : "Bs",
                  measure: "Suma de Total",
                  source: "ventas.xlsx · Ventas · suma de Total (Bs) por Región y año",
                },
              ),
              text(
                "e3",
                "caption",
                long ? longText.slice(0, 160) : "El Norte vendió {{f1}} en 2026, {{f2}} más que en 2025.",
              ),
            ],
        { figures },
      );
    case "stat":
      return slide(
        id,
        1,
        "stat",
        minimal
          ? [title("e1", heading), stat("e2", "f2", "Crecimiento")]
          : [
              title("e1", heading),
              stat(
                "e2",
                "f1",
                long ? longTitle.slice(0, 80) : "Ventas totales de 2026",
                long ? longText.slice(0, 120) : "{{f2}} más que en 2025.",
              ),
              bullets("e3", "body", items.slice(0, long ? 6 : 3)),
            ],
        { figures },
      );
    case "table":
      return slide(
        id,
        1,
        "table",
        minimal
          ? [title("e1", heading), table("e2", ["Región", "Total"], [["Norte", "1 225 418"]])]
          : [
              title("e1", heading),
              table(
                "e2",
                long
                  ? ["Región administrativa", "Ventas 2025 (Bs)", "Ventas 2026 (Bs)", "Variación", "Meta", "Estado"]
                  : ["Región", "2025 (Bs)", "2026 (Bs)", "Variación"],
                (long ? 12 : 4) === 12
                  ? Array.from({ length: 12 }, (_, row) =>
                      long
                        ? [`${longRegions[row % 6]}`, "1 082 418", "1 225 418", "13,2 %", "Cumplida", "En revisión"]
                        : [],
                    )
                  : [
                      ["Centro", "1 067 788", "1 161 631", "8,8 %"],
                      ["Norte", "1 082 418", "1 225 418", "13,2 %"],
                      ["Occidente", "1 107 583", "1 187 952", "7,3 %"],
                      ["Sur", "1 089 468", "1 040 036", "-4,5 %"],
                    ],
              ),
              text("e3", "caption", "Fuente: ventas.xlsx · Ventas."),
            ],
      );
    case "quote":
      return slide(
        id,
        1,
        "quote",
        minimal
          ? [quote("e1", "Una frase corta.", null)]
          : [
              quote(
                "e1",
                long ? longQuote : "Sin datos, solo eres otra persona con una opinión.",
                long ? "Una autora con un nombre bastante largo, Universidad Ejemplo" : "W. Edwards Deming",
              ),
              icon("e2", "quote"),
            ],
      );
    case "image":
      return slide(
        id,
        1,
        "image",
        minimal
          ? [title("e1", heading), image("e2", "image", 62, "Gráfico")]
          : [
              title("e1", heading),
              image("e2", "image", 62, "Gráfico de barras"),
              text(
                "e3",
                "caption",
                long ? longText.slice(0, 160) : "Ejes con nombre, unidades y una sola idea por gráfico.",
              ),
            ],
      );
    case "closing":
      return slide(
        id,
        1,
        "closing",
        minimal
          ? [title("e1", "Gracias")]
          : [
              title("e1", long ? longTitle : "Gracias"),
              text("e2", "subtitle", long ? longText.slice(0, 100) : "Preguntas y comentarios"),
              bullets("e3", "body", ["Escríbenos a hola@example.com"]),
            ],
      );
    default:
      return slide(id, 1, layout, []);
  }
}
