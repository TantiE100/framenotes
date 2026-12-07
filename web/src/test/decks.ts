import type { Citation, Family, Slide, Theme } from "@/lib/types.ts";
import {
  bullets,
  chart,
  figure,
  icon,
  image,
  quote,
  renumber,
  slide,
  stat,
  table,
  text,
  title,
} from "@/slides/build.ts";
import { instituteTheme, themes } from "@/test/themes.ts";

export type DeckSource = {
  name: string;
  kind: "pdf" | "docx" | "markdown" | "text";
  pages: number | null;
  summary: string;
  outline: Array<{ title: string; page: number | null }>;
  size: number;
};

export type DeckDataset = {
  name: string;
  file: string;
  sheet: string | null;
  rows: number;
  columns: Array<{
    key: string;
    label: string;
    type: "text" | "number" | "date";
    detected: "text" | "number" | "date";
    empty: number;
  }>;
  preview: Array<Array<string | number | null>>;
};

export type Deck = {
  id: number;
  title: string;
  prompt: string;
  family: Family;
  templateKey: Family | "institute";
  theme: Theme;
  slides: Slide[];
  sources: DeckSource[];
  datasets: DeckDataset[];
  description: string;
  audience: "student" | "business";
  daysAgo: number;
};

const cite = (
  id: string,
  sourceId: number,
  name: string,
  page: number | null,
  quoteText: string,
  claim: string,
  section: string | null = null,
): Citation => ({
  id,
  source_id: sourceId,
  source_name: name,
  page,
  section,
  quote: quoteText,
  claim,
});

const monthNames = ["Ene", "Feb", "Mar", "Abr", "May", "Jun", "Jul", "Ago", "Sep", "Oct", "Nov", "Dic"];
const salesSource = "ventas.xlsx · Ventas";

const sales = (): Slide[] =>
  renumber([
    slide(
      101,
      1,
      "cover",
      [
        title("e1", "Resultados de ventas 2026"),
        text("e2", "subtitle", "Distribuidora Ejemplo · Revisión para el directorio"),
      ],
      {
        notes: "Saludar y presentar el objetivo: revisar cómo cerró 2026 frente a 2025 y frente al plan comercial.",
      },
    ),
    slide(
      102,
      2,
      "title_text",
      [
        title("e1", "Qué veremos hoy"),
        bullets("e2", "body", [
          "Cómo cerró el año por región",
          "Qué productos empujaron el crecimiento",
          "Dónde no llegamos a la meta",
          "Qué proponemos para 2027",
        ]),
        icon("e3", "list-checks"),
      ],
      {
        notes: "Agenda de cuatro puntos; cada uno tiene su diapositiva.",
      },
    ),
    slide(
      103,
      3,
      "stat",
      [
        title("e1", "Las ventas de 2026 superaron al año anterior"),
        stat("e2", "f1", "Ventas totales de 2026", "{{f2}} más que en 2025, que cerró en {{f3}}."),
      ],
      {
        figures: {
          f1: figure(
            "Bs 4 615 036",
            4615036.2,
            "Suma de Total (Bs) en ventas.xlsx · Ventas donde Fecha está en 2026",
            "currency",
          ),
          f2: figure("6,2 %", 6.17, "Variación de la suma de Total (Bs) entre 2025 y 2026", "percent"),
          f3: figure(
            "Bs 4 346 957",
            4346956.88,
            "Suma de Total (Bs) en ventas.xlsx · Ventas donde Fecha está en 2025",
            "currency",
          ),
        },
        notes: "La cifra sale directo de la tabla de ventas; el plan comercial pedía crecer 5 %.",
        citations: [
          cite(
            "c1",
            4,
            "plan-comercial.pdf",
            2,
            "La meta de crecimiento anual es del 5 % sobre 2025",
            "El plan pedía crecer 5 %",
          ),
        ],
      },
    ),
    slide(
      104,
      4,
      "chart",
      [
        title("e1", "Norte lidera el crecimiento"),
        chart(
          "e2",
          "bar",
          ["Centro", "Norte", "Occidente", "Sur"],
          [
            { name: "2025", values: [1067787.73, 1082418.31, 1107583.2, 1089467.64] },
            { name: "2026", values: [1161630.8, 1225417.71, 1187952.4, 1040035.55] },
          ],
          {
            unit: "Bs",
            measure: "Suma de Total (Bs)",
            source: `${salesSource} · suma de Total (Bs) por Región y año`,
            series: "fecha",
          },
        ),
        text("e3", "caption", "El Norte vendió {{f1}} en 2026, {{f2}} más que en 2025."),
      ],
      {
        figures: {
          f1: figure(
            "Bs 1 225 418",
            1225417.71,
            "Suma de Total (Bs) en ventas.xlsx · Ventas donde Región es Norte y Fecha está en 2026",
            "currency",
          ),
          f2: figure("13,2 %", 13.21, "Variación de la suma de Total (Bs) del Norte entre 2025 y 2026", "percent"),
        },
        notes: "El Norte creció por la ruta de Montero, abierta en marzo.",
        citations: [
          cite(
            "c1",
            4,
            "plan-comercial.pdf",
            3,
            "Se abrió una ruta semanal en Montero desde marzo",
            "La ruta de Montero se abrió en marzo",
          ),
        ],
      },
    ),
    slide(
      105,
      5,
      "two_columns",
      [
        title("e1", "Quién cumplió su meta y quién no"),
        bullets("e2", "left", ["Norte: 113 % de la meta", "Centro: 104 % de la meta"], "Cumplieron"),
        bullets(
          "e3",
          "right",
          ["Occidente: 97 % de la meta", "Sur: 89 % de la meta, por el cierre de la ruta del valle"],
          "No cumplieron",
        ),
      ],
      {
        notes: "Las metas por región vienen del plan comercial, página 4.",
        citations: [
          cite(
            "c1",
            4,
            "plan-comercial.pdf",
            4,
            "Metas por región: Norte Bs 1 084 000, Centro Bs 1 117 000",
            "Metas por región",
          ),
        ],
      },
    ),
    slide(
      106,
      6,
      "chart",
      [
        title("e1", "Las ventas suben desde el segundo trimestre"),
        chart(
          "e2",
          "line",
          monthNames,
          [
            {
              name: "2025",
              values: [301200, 288400, 312900, 329800, 351000, 342700, 365400, 372100, 358300, 361500, 398800, 464800],
            },
            {
              name: "2026",
              values: [318900, 301500, 340200, 361800, 389900, 381400, 392700, 405300, 399000, 412800, 431600, 480000],
            },
          ],
          {
            unit: "Bs",
            measure: "Suma de Total (Bs)",
            source: `${salesSource} · suma de Total (Bs) por mes y año`,
            series: "fecha",
          },
        ),
        text("e3", "caption", "Diciembre sigue siendo el mejor mes del año en los dos periodos."),
      ],
      { notes: "La curva de 2026 va por encima de 2025 desde enero." },
    ),
    slide(
      107,
      7,
      "chart",
      [
        title("e1", "Cinco productos explican la mitad del crecimiento"),
        chart(
          "e2",
          "bar_horizontal",
          [
            "Café molido 500 g",
            "Yerba mate 1 kg",
            "Aceite de girasol 900 ml",
            "Harina de trigo 1 kg",
            "Arroz grano largo 1 kg",
          ],
          [{ name: "2026", values: [612400, 548900, 497300, 455100, 402800] }],
          {
            unit: "Bs",
            measure: "Suma de Total (Bs)",
            source: `${salesSource} · suma de Total (Bs) por producto, los cinco mayores`,
          },
        ),
      ],
      { notes: "Se muestran solo los cinco primeros del ranking." },
    ),
    slide(
      108,
      8,
      "table",
      [
        title("e1", "Resumen por región"),
        table(
          "e2",
          ["Región", "2025 (Bs)", "2026 (Bs)", "Variación", "Meta"],
          [
            ["Centro", "1 067 788", "1 161 631", "8,8 %", "Cumplida"],
            ["Norte", "1 082 418", "1 225 418", "13,2 %", "Cumplida"],
            ["Occidente", "1 107 583", "1 187 952", "7,3 %", "No cumplida"],
            ["Sur", "1 089 468", "1 040 036", "-4,5 %", "No cumplida"],
          ],
          true,
        ),
        text("e3", "caption", "Fuente: ventas.xlsx · Ventas; metas del plan comercial."),
      ],
      { notes: "La tabla se recalcula si se reemplaza el archivo de ventas." },
    ),
    slide(
      109,
      9,
      "section",
      [
        title("e1", "Qué hacemos en 2027"),
        text("e2", "subtitle", "Tres prioridades para sostener el crecimiento"),
        icon("e3", "flag"),
      ],
      {
        notes: "Cambio de bloque: de los resultados a las propuestas.",
      },
    ),
    slide(
      110,
      10,
      "title_text",
      [
        title("e1", "Tres prioridades comerciales"),
        bullets("e2", "body", [
          "Reabrir la ruta del valle en el Sur antes de marzo",
          "Repetir en Occidente el modelo de ruta semanal del Norte",
          "[Pendiente: metas numéricas 2027]",
        ]),
        icon("e3", "target"),
      ],
      {
        notes: "Faltan las metas numéricas de 2027; se completan con finanzas.",
        review: [{ code: "pending_info", message: "Falta completar las metas numéricas de 2027.", element_id: "e2" }],
      },
    ),
    slide(111, 11, "closing", [title("e1", "Gracias"), text("e2", "subtitle", "Preguntas y comentarios")], {
      notes: "Abrir el espacio de preguntas.",
    }),
  ]);

const thesis = (): Slide[] =>
  renumber([
    slide(
      201,
      1,
      "cover",
      [
        title("e1", "Sistema de turnos para consultorios barriales"),
        text("e2", "subtitle", "Defensa del proyecto de grado · Ingeniería de Sistemas"),
      ],
      {
        notes: "Presentar al tribunal el título, la autora y el tutor.",
      },
    ),
    slide(
      202,
      2,
      "title_text",
      [
        title("e1", "Planteamiento del problema"),
        bullets("e2", "body", [
          "Los pacientes esperan en promedio 74 minutos sin saber su turno",
          "El registro en cuaderno genera duplicados y pérdidas",
          "No hay forma de avisar demoras por mensaje",
        ]),
        icon("e3", "clock"),
      ],
      {
        notes: "Los datos vienen del diagnóstico en tres consultorios.",
        citations: [
          cite(
            "c1",
            3,
            "perfil-proyecto.docx",
            4,
            "El tiempo medio de espera observado fue de 74 minutos",
            "Espera promedio de 74 minutos",
          ),
        ],
      },
    ),
    slide(
      203,
      3,
      "two_columns",
      [
        title("e1", "Objetivos de la investigación"),
        bullets(
          "e2",
          "left",
          ["Diseñar un sistema que asigne turnos por orden de llegada y prioridad"],
          "Objetivo general",
        ),
        bullets(
          "e3",
          "right",
          [
            "Relevar el proceso actual de atención",
            "Construir el módulo de turnos y avisos",
            "Medir el tiempo de espera antes y después",
          ],
          "Objetivos específicos",
        ),
      ],
      {
        notes: "Cada objetivo específico se corresponde con un capítulo.",
        citations: [cite("c1", 3, "perfil-proyecto.docx", 6, "Objetivo general", "Objetivos")],
      },
    ),
    slide(
      204,
      4,
      "section",
      [
        title("e1", "Marco metodológico"),
        text("e2", "subtitle", "Diseño cuasi experimental con mediciones antes y después"),
      ],
      { notes: "Describir brevemente la metodología." },
    ),
    slide(
      205,
      5,
      "chart",
      [
        title("e1", "El tiempo de espera bajó en los tres consultorios"),
        chart(
          "e2",
          "bar",
          ["Consultorio A", "Consultorio B", "Consultorio C"],
          [
            { name: "Antes", values: [81, 74, 68] },
            { name: "Después", values: [29, 33, 27] },
          ],
          {
            unit: "min",
            measure: "Promedio de minutos de espera",
            source: "mediciones.xlsx · Espera · promedio de minutos por consultorio y etapa",
            series: "etapa",
          },
        ),
        text("e3", "caption", "Promedio de minutos entre la llegada y la atención, con 40 pacientes por etapa."),
      ],
      { notes: "La diferencia es significativa en los tres casos." },
    ),
    slide(
      206,
      6,
      "stat",
      [
        title("e1", "La reducción global del tiempo de espera"),
        stat("e2", "f1", "Menos tiempo de espera", "De 74 a {{f2}} minutos de promedio."),
        bullets("e3", "body", ["40 pacientes por etapa", "Tres consultorios", "Dos semanas por medición"]),
      ],
      {
        figures: {
          f1: figure("60 %", 60.3, "Variación del promedio de espera entre antes y después", "percent"),
          f2: figure("29", 29.4, "Promedio de minutos de espera después de la implementación"),
        },
        notes: "El 60 % sale de comparar los promedios globales.",
      },
    ),
    slide(
      207,
      7,
      "table",
      [
        title("e1", "Resultados de las pruebas de aceptación"),
        table(
          "e2",
          ["Prueba", "Casos", "Aprobados", "Observaciones"],
          [
            ["Asignación de turnos", "24", "24", "Sin observaciones"],
            ["Aviso por mensaje", "18", "17", "Un retraso de 40 s"],
            ["Cierre de jornada", "12", "12", "Sin observaciones"],
            ["Carga con 200 pacientes", "5", "5", "Respuesta bajo 1 s"],
          ],
        ),
        text("e3", "caption", "Pruebas ejecutadas en el consultorio B durante la semana del piloto."),
      ],
      { notes: "Mencionar el único caso con observación." },
    ),
    slide(
      208,
      8,
      "quote",
      [
        quote(
          "e1",
          "Ya no tengo que preguntar cuánto falta: el mensaje me avisa cuando es mi turno.",
          "Paciente del consultorio B, encuesta de cierre",
        ),
        icon("e2", "message-square-quote"),
      ],
      {
        notes: "Testimonio recogido en la encuesta de cierre.",
      },
    ),
    slide(
      209,
      9,
      "title_text",
      [
        title("e1", "Conclusiones"),
        bullets("e2", "body", [
          "El sistema redujo la espera en un 60 %",
          "Los consultorios lo adoptaron sin capacitación formal",
          "El costo de operación es menor al de un cuaderno de turnos impreso",
        ]),
        icon("e3", "circle-check"),
      ],
      {
        notes: "Cada conclusión responde a un objetivo específico.",
      },
    ),
    slide(
      210,
      10,
      "title_text",
      [
        title("e1", "Trabajo futuro"),
        bullets("e2", "body", [
          "Integrar historias clínicas básicas",
          "Agregar turnos por especialidad",
          "Probar el sistema en cinco consultorios más",
        ]),
        icon("e3", "route"),
      ],
      { notes: "Cierre de la exposición técnica." },
    ),
    slide(
      211,
      11,
      "closing",
      [title("e1", "Gracias"), text("e2", "subtitle", "Quedo atenta a las preguntas del tribunal")],
      { notes: "Agradecer y abrir preguntas." },
    ),
  ]);

const proposalDeck = (): Slide[] =>
  renumber([
    slide(
      301,
      1,
      "cover",
      [
        title("e1", "Reserva tu cancha en 30 segundos"),
        text("e2", "subtitle", "Propuesta de app para canchas de fútbol 5 · Santa Cruz"),
        image("e3", "image", 60, "Cancha de fútbol 5 de noche"),
      ],
      {
        notes: "Abrir con la promesa: reservar sin llamar por teléfono.",
      },
    ),
    slide(
      302,
      2,
      "title_text",
      [
        title("e1", "Hoy reservar es una llamada y una espera"),
        bullets("e2", "body", [
          "El dueño anota en un cuaderno y confunde horarios",
          "Los jugadores llaman a tres canchas para encontrar libre",
          "Las cancelaciones de último momento dejan horas vacías",
        ]),
        icon("e3", "phone-call"),
      ],
      {
        notes: "El problema que vive cada dueño de cancha.",
      },
    ),
    slide(
      303,
      3,
      "stat",
      [
        title("e1", "Cada semana se pierden horas pagadas"),
        stat("e2", "f1", "de las reservas se cancelan sin aviso", "Una hora vacía cuesta {{f2}} a la cancha."),
        bullets("e3", "body", ["Recordatorio automático", "Seña por transferencia", "Lista de espera"]),
      ],
      {
        figures: {
          f1: figure("1 de cada 4", 25, "Dato aportado por los dueños entrevistados"),
          f2: figure("Bs 120", 120, "Precio medio de una hora de cancha según las entrevistas", "currency"),
        },
        notes: "Cifras de las entrevistas a ocho dueños de cancha.",
      },
    ),
    slide(
      304,
      4,
      "two_columns",
      [
        title("e1", "Qué ganan los jugadores y qué gana la cancha"),
        bullets(
          "e2",
          "left",
          [
            "Ven horarios libres en tiempo real",
            "Reservan con seña desde el celular",
            "Invitan al equipo con un enlace",
          ],
          "Jugadores",
        ),
        bullets(
          "e3",
          "right",
          ["Agenda ordenada sin cuaderno", "Menos horas vacías con lista de espera", "Cobro de la seña automático"],
          "Canchas",
        ),
      ],
      { notes: "Dos beneficios simétricos." },
    ),
    slide(
      305,
      5,
      "image",
      [
        title("e1", "Así se ve la reserva en el celular"),
        image("e2", "image", 61, "Pantalla de reserva de la app"),
        text("e3", "caption", "Pantalla de reserva con horarios libres y seña por transferencia."),
      ],
      { notes: "Mostrar el prototipo navegable." },
    ),
    slide(
      306,
      6,
      "chart",
      [
        title("e1", "De dónde vendrán los ingresos"),
        chart(
          "e2",
          "pie",
          ["Comisión por reserva", "Plan mensual de la cancha", "Publicidad local"],
          [{ name: "Ingresos", values: [58, 32, 10] }],
          {
            unit: "%",
            measure: "Participación en los ingresos",
            source: "modelo-financiero.xlsx · Ingresos · participación del tercer año",
          },
        ),
        text("e3", "caption", "Proyección del tercer año con 40 canchas activas."),
      ],
      { notes: "La comisión será la principal fuente de ingresos." },
    ),
    slide(
      307,
      7,
      "table",
      [
        title("e1", "Planes para las canchas"),
        table(
          "e2",
          ["Plan", "Precio al mes", "Reservas", "Incluye"],
          [
            ["Inicial", "Bs 0", "Hasta 40", "Agenda y seña"],
            ["Cancha", "Bs 150", "Ilimitadas", "Lista de espera y avisos"],
            ["Complejo", "Bs 420", "Ilimitadas", "Varias canchas y reportes"],
          ],
        ),
        text("e3", "caption", "Precios de lanzamiento, sujetos a validación con los primeros diez clientes."),
      ],
      { notes: "El plan inicial permite probar sin costo." },
    ),
    slide(
      308,
      8,
      "quote",
      [
        quote(
          "e1",
          "Si me ordenan la agenda y me cobran la seña, pago la mensualidad sin pensarlo.",
          "Dueño de una cancha en el Plan Tres Mil",
        ),
        icon("e2", "quote"),
      ],
      { notes: "Entrevista número cuatro." },
    ),
    slide(
      309,
      9,
      "closing",
      [
        title("e1", "Probemos con tres canchas este mes"),
        text("e2", "subtitle", "Escríbenos para activar tu cancha sin costo"),
      ],
      { notes: "Cierre con llamada a la acción." },
    ),
  ]);

const surveyDeck = (): Slide[] => {
  const source = "encuesta.csv · Respuestas";
  return renumber([
    slide(
      401,
      1,
      "cover",
      [
        title("e1", "Encuesta de satisfacción 2026"),
        text("e2", "subtitle", "1 200 respuestas · Atención al cliente · Enero a noviembre"),
      ],
      { notes: "Resumen de los resultados de la encuesta anual." },
    ),
    slide(
      402,
      2,
      "stat",
      [
        title("e1", "La satisfacción global mejoró frente a 2025"),
        stat("e2", "f1", "Nota promedio sobre 5", "{{f2}} más que el año anterior, con {{f3}} respuestas."),
      ],
      {
        figures: {
          f1: figure("4,3", 4.31, "Promedio de Nota en encuesta.csv · Respuestas"),
          f2: figure("0,2 puntos", 0.2, "Diferencia entre el promedio de 2026 y el de 2025"),
          f3: figure("1 200", 1200, "Cantidad de filas en encuesta.csv · Respuestas"),
        },
        notes: "Escala de 1 a 5.",
      },
    ),
    slide(
      403,
      3,
      "chart",
      [
        title("e1", "La atención en sucursal es la mejor valorada"),
        chart(
          "e2",
          "bar",
          ["Sucursal", "Teléfono", "Web", "Aplicación", "Correo"],
          [{ name: "Nota promedio", values: [4.6, 4.1, 4.2, 4.4, 3.7] }],
          { measure: "Promedio de Nota", source: `${source} · promedio de Nota por canal` },
        ),
        text("e3", "caption", "Correo es el único canal por debajo de 4 puntos."),
      ],
      { notes: "Priorizar el canal de correo." },
    ),
    slide(
      404,
      4,
      "chart",
      [
        title("e1", "Seis de cada diez clientes puntúan 5 o 4"),
        chart(
          "e2",
          "pie",
          ["5 estrellas", "4 estrellas", "3 estrellas", "2 estrellas", "1 estrella"],
          [{ name: "Respuestas", values: [41, 29, 17, 8, 5] }],
          {
            unit: "%",
            measure: "Participación de respuestas",
            source: `${source} · participación de respuestas por nota`,
          },
        ),
        text("e3", "caption", "Distribución de las 1 200 respuestas por nota."),
      ],
      { notes: "La nota 5 concentra el 41 %." },
    ),
    slide(
      405,
      5,
      "chart",
      [
        title("e1", "La nota sube mes a mes desde abril"),
        chart(
          "e2",
          "line",
          monthNames.slice(0, 11),
          [{ name: "Nota promedio", values: [4.0, 4.0, 3.9, 4.1, 4.2, 4.2, 4.3, 4.4, 4.4, 4.5, 4.5] }],
          { measure: "Promedio de Nota", source: `${source} · promedio de Nota por mes` },
        ),
        text("e3", "caption", "Noviembre tiene la nota más alta del periodo."),
      ],
      { notes: "Coincide con el nuevo guion de atención." },
    ),
    slide(
      406,
      6,
      "chart",
      [
        title("e1", "Más tiempo de espera, menos satisfacción"),
        chart(
          "e2",
          "scatter",
          [
            "Sucursal A",
            "Sucursal B",
            "Sucursal C",
            "Sucursal D",
            "Sucursal E",
            "Sucursal F",
            "Sucursal G",
            "Sucursal H",
          ],
          [
            { name: "Minutos de espera", values: [4, 6, 9, 12, 15, 18, 22, 27] },
            { name: "Nota promedio", values: [4.8, 4.7, 4.5, 4.4, 4.1, 3.9, 3.6, 3.2] },
          ],
          { measure: "Espera y nota por sucursal", source: `${source} · promedio de espera y de Nota por sucursal` },
        ),
        text("e3", "caption", "Cada punto es una sucursal; la relación es negativa."),
      ],
      { notes: "Cada minuto extra de espera baja la nota unos 0,06 puntos." },
    ),
    slide(
      407,
      7,
      "chart",
      [
        title("e1", "Las quejas por demora bajan trimestre a trimestre"),
        chart("e2", "area", ["T1", "T2", "T3", "T4"], [{ name: "Quejas por demora", values: [212, 174, 133, 96] }], {
          measure: "Conteo de quejas por demora",
          source: `${source} · cantidad de quejas por trimestre`,
        }),
        text("e3", "caption", "Cayeron un 55 % entre el primer y el cuarto trimestre."),
      ],
      { notes: "La baja de quejas es la mejora más clara." },
    ),
    slide(
      408,
      8,
      "table",
      [
        title("e1", "Resumen por canal"),
        table(
          "e2",
          ["Canal", "Respuestas", "Nota", "Recomendaría"],
          [
            ["Sucursal", "412", "4,6", "92 %"],
            ["Teléfono", "233", "4,1", "81 %"],
            ["Web", "198", "4,2", "84 %"],
            ["Aplicación", "246", "4,4", "88 %"],
            ["Correo", "111", "3,7", "69 %"],
          ],
          true,
        ),
        text("e3", "caption", "Fuente: encuesta.csv · Respuestas."),
      ],
      { notes: "El porcentaje es la proporción que recomendaría el servicio." },
    ),
    slide(
      409,
      9,
      "two_columns",
      [
        title("e1", "Qué valoran y qué reclaman"),
        bullets(
          "e2",
          "left",
          ["Trato amable del personal", "Rapidez al resolver el trámite", "Claridad de la información"],
          "Lo más valorado",
        ),
        bullets(
          "e3",
          "right",
          ["Esperas largas en horas pico", "Respuestas tardías por correo", "Falta de seguimiento del reclamo"],
          "Lo más reclamado",
        ),
      ],
      { notes: "Resumen de los comentarios abiertos." },
    ),
    slide(
      410,
      10,
      "closing",
      [
        title("e1", "Próximos pasos"),
        text("e2", "subtitle", "Reforzar el correo y repetir la encuesta en 2027"),
        bullets("e3", "body", ["Responder correos en menos de 24 horas", "Ampliar el horario de la sucursal central"]),
      ],
      { notes: "Cierre con dos acciones." },
    ),
  ]);
};

const classDeck = (): Slide[] =>
  renumber([
    slide(
      501,
      1,
      "cover",
      [title("e1", "Introducción a la estadística"), text("e2", "subtitle", "Clase 1 · Datos, tablas y promedios")],
      { notes: "Presentar el objetivo de la clase." },
    ),
    slide(
      502,
      2,
      "title_text",
      [
        title("e1", "Qué aprenderemos hoy"),
        bullets("e2", "body", [
          "Qué es un dato y qué es una variable",
          "Cómo ordenar datos en una tabla",
          "Cómo calcular la media y la mediana",
        ]),
        icon("e3", "lightbulb"),
      ],
      { notes: "Escribir los tres objetivos en la pizarra." },
    ),
    slide(
      503,
      3,
      "section",
      [
        title("e1", "Parte 1: los datos"),
        text("e2", "subtitle", "Qué medimos y cómo lo anotamos"),
        icon("e3", "ruler"),
      ],
      { notes: "Inicio del primer bloque." },
    ),
    slide(
      504,
      4,
      "two_columns",
      [
        title("e1", "Dos tipos de variables"),
        bullets(
          "e2",
          "left",
          ["Se describen con palabras", "Ejemplo: color de ojos", "Ejemplo: carrera que estudias"],
          "Cualitativas",
        ),
        bullets(
          "e3",
          "right",
          ["Se miden con números", "Ejemplo: estatura en metros", "Ejemplo: horas de sueño"],
          "Cuantitativas",
        ),
      ],
      { notes: "Pedir un ejemplo a cada estudiante." },
    ),
    slide(
      505,
      5,
      "table",
      [
        title("e1", "Ejemplo: horas de sueño de cinco compañeros"),
        table(
          "e2",
          ["Estudiante", "Lunes", "Martes", "Miércoles"],
          [
            ["Ana", "7", "6", "8"],
            ["Bruno", "5", "6", "6"],
            ["Camila", "8", "8", "7"],
            ["Diego", "6", "5", "7"],
            ["Elena", "7", "7", "9"],
          ],
        ),
        text("e3", "caption", "Datos inventados para practicar; cada fila es un estudiante."),
      ],
      { notes: "Los alumnos calculan el promedio de cada columna." },
    ),
    slide(
      506,
      6,
      "chart",
      [
        title("e1", "Promedio de horas de sueño por día"),
        chart("e2", "bar", ["Lunes", "Martes", "Miércoles"], [{ name: "Horas", values: [6.6, 6.4, 7.4] }], {
          measure: "Promedio de horas",
          source: "Tabla de ejemplo · promedio por día",
        }),
        text("e3", "caption", "El miércoles es el día con más horas de sueño."),
      ],
      { notes: "Comparar con el cálculo hecho a mano." },
    ),
    slide(
      507,
      7,
      "stat",
      [
        title("e1", "La media de sueño del grupo"),
        stat("e2", "f1", "horas por noche", "Con una mediana de {{f2}} horas."),
        bullets("e3", "body", ["Suma de todos los valores", "Dividida entre la cantidad", "Un valor extremo la mueve"]),
      ],
      {
        figures: {
          f1: figure("6,8", 6.8, "Promedio de las 15 observaciones de la tabla"),
          f2: figure("7", 7, "Valor central de las 15 observaciones ordenadas"),
        },
        notes: "Explicar por qué media y mediana pueden diferir.",
      },
    ),
    slide(
      508,
      8,
      "quote",
      [quote("e1", "Sin datos, solo eres otra persona con una opinión.", "W. Edwards Deming"), icon("e2", "quote")],
      { notes: "Frase para cerrar el bloque." },
    ),
    slide(
      509,
      9,
      "title_text",
      [
        title("e1", "Para practicar en casa"),
        bullets("e2", "body", [
          "Anota las horas que duermes durante una semana",
          "Calcula la media y la mediana",
          "Dibuja un gráfico de barras con tus datos",
        ]),
        icon("e3", "pencil"),
      ],
      { notes: "Entregar en la próxima clase." },
    ),
    slide(
      510,
      10,
      "image",
      [
        title("e1", "Así se ve un gráfico de barras bien hecho"),
        image("e2", "image", 62, "Gráfico de barras con ejes rotulados"),
        text("e3", "caption", "Ejes con nombre, unidades y una sola idea por gráfico."),
      ],
      { notes: "Mostrar el ejemplo en la pantalla." },
    ),
    slide(
      511,
      11,
      "closing",
      [title("e1", "¡Hasta la próxima clase!"), text("e2", "subtitle", "Dudas por el foro de la materia")],
      { notes: "Recordar la fecha del examen." },
    ),
  ]);

const instituteDeck = (): Slide[] =>
  renumber([
    slide(
      601,
      1,
      "cover",
      [title("e1", "Inducción para nuevos docentes"), text("e2", "subtitle", "Instituto Ejemplo · Gestión 2027")],
      { notes: "Bienvenida a los nuevos docentes." },
    ),
    slide(
      602,
      2,
      "title_text",
      [
        title("e1", "Cómo trabajamos en el instituto"),
        bullets("e2", "body", [
          "Clases de lunes a sábado en tres turnos",
          "Evaluación por competencias en cada módulo",
          "Reunión de docentes el primer viernes del mes",
        ]),
        icon("e3", "building-2"),
      ],
      { notes: "Resumen del calendario." },
    ),
    slide(
      603,
      3,
      "section",
      [title("e1", "Tu primera semana"), text("e2", "subtitle", "Qué pasa del lunes al viernes")],
      { notes: "Inicio del bloque de la primera semana." },
    ),
    slide(
      604,
      4,
      "table",
      [
        title("e1", "Agenda de la primera semana"),
        table(
          "e2",
          ["Día", "Actividad", "Responsable"],
          [
            ["Lunes", "Bienvenida y recorrido", "Dirección"],
            ["Martes", "Plataforma virtual", "Soporte"],
            ["Miércoles", "Planes de módulo", "Coordinación"],
            ["Jueves", "Clase de práctica", "Tutor"],
            ["Viernes", "Reunión de docentes", "Dirección"],
          ],
        ),
        text("e3", "caption", "Los horarios se confirman por correo institucional."),
      ],
      { notes: "Confirmar horarios por correo." },
    ),
    slide(
      605,
      5,
      "two_columns",
      [
        title("e1", "Lo que esperamos y lo que ofrecemos"),
        bullets(
          "e2",
          "left",
          ["Puntualidad en el inicio de clases", "Planes de módulo al día", "Evaluaciones entregadas en plazo"],
          "Esperamos",
        ),
        bullets(
          "e3",
          "right",
          ["Acompañamiento de un tutor", "Capacitación pedagógica trimestral", "Acceso a la biblioteca virtual"],
          "Ofrecemos",
        ),
      ],
      { notes: "Compromisos de las dos partes." },
    ),
    slide(
      606,
      6,
      "chart",
      [
        title("e1", "Estudiantes por turno en 2026"),
        chart("e2", "bar", ["Mañana", "Tarde", "Noche"], [{ name: "Estudiantes", values: [312, 268, 190] }], {
          measure: "Cantidad de estudiantes",
          source: "matricula.xlsx · Turnos · cantidad por turno",
        }),
        text("e3", "caption", "El turno de la mañana concentra el 40 % de la matrícula."),
      ],
      { notes: "Datos de la matrícula de 2026." },
    ),
    slide(607, 7, "quote", [quote("e1", "Enseñar es aprender dos veces.", "Joseph Joubert"), icon("e2", "quote")], {
      notes: "Mensaje de cierre.",
    }),
    slide(608, 8, "closing", [title("e1", "Bienvenidos"), text("e2", "subtitle", "Estamos para acompañarte")], {
      notes: "Presentar los contactos.",
    }),
  ]);

const salesSources: DeckSource[] = [
  {
    name: "plan-comercial.pdf",
    kind: "pdf",
    pages: 5,
    size: 482_000,
    summary: "Plan comercial 2026 con metas por región, rutas y presupuesto de ventas.",
    outline: [
      { title: "Resumen ejecutivo", page: 1 },
      { title: "Metas de crecimiento", page: 2 },
      { title: "Rutas y cobertura", page: 3 },
      { title: "Metas por región", page: 4 },
      { title: "Presupuesto", page: 5 },
    ],
  },
  {
    name: "informe-2025.pdf",
    kind: "pdf",
    pages: 18,
    size: 1_240_000,
    summary: "Cierre comercial de 2025 con ventas por región y la lista de clientes que dejaron de comprar.",
    outline: [
      { title: "Resultados por región", page: 4 },
      { title: "Clientes perdidos", page: 9 },
      { title: "Lecciones del año", page: 15 },
    ],
  },
  {
    name: "notas-directorio.md",
    kind: "markdown",
    pages: null,
    size: 6_800,
    summary: "Notas de la reunión previa con el directorio: qué cifras quieren ver y qué decisiones esperan tomar.",
    outline: [
      { title: "Qué quiere ver el directorio", page: null },
      { title: "Decisiones pendientes", page: null },
    ],
  },
];

const salesDatasets: DeckDataset[] = [
  {
    name: "ventas.xlsx · Ventas",
    file: "ventas.xlsx",
    sheet: "Ventas",
    rows: 12000,
    columns: [
      { key: "fecha", label: "Fecha", type: "date", detected: "date", empty: 0 },
      { key: "region", label: "Región", type: "text", detected: "text", empty: 0 },
      { key: "producto", label: "Producto", type: "text", detected: "text", empty: 0 },
      { key: "cantidad", label: "Cantidad", type: "number", detected: "number", empty: 0 },
      { key: "total_bs", label: "Total (Bs)", type: "number", detected: "number", empty: 3 },
    ],
    preview: [
      ["2026-01-02", "Norte", "Café molido 500 g", 24, 1224.5],
      ["2026-01-02", "Centro", "Yerba mate 1 kg", 18, 1006.2],
      ["2026-01-03", "Sur", "Aceite de girasol 900 ml", 30, 1560],
      ["2026-01-03", "Occidente", "Harina de trigo 1 kg", 42, 987.4],
      ["2026-01-04", "Norte", "Arroz grano largo 1 kg", 36, 842.8],
      ["2026-01-04", "Centro", "Café molido 500 g", 15, 765.3],
    ],
  },
  {
    name: "metas.xlsx · Metas",
    file: "metas.xlsx",
    sheet: "Metas",
    rows: 16,
    columns: [
      { key: "region", label: "Región", type: "text", detected: "text", empty: 0 },
      { key: "trimestre", label: "Trimestre", type: "text", detected: "text", empty: 0 },
      { key: "meta_bs", label: "Meta (Bs)", type: "number", detected: "number", empty: 0 },
    ],
    preview: [
      ["Norte", "T1", 1050000],
      ["Norte", "T2", 1100000],
      ["Sur", "T1", 1100000],
      ["Sur", "T2", 1150000],
    ],
  },
];

export const decks: Deck[] = [
  {
    id: 1,
    title: "Resultados de ventas 2026",
    prompt: "Resultados de ventas de 2026 frente a 2025 y al plan comercial para el directorio, unas 10 diapositivas",
    family: "executive",
    templateKey: "executive",
    theme: themes.executive,
    slides: sales(),
    sources: salesSources,
    datasets: salesDatasets,
    description: "Ventas por región, mes y producto frente al plan comercial",
    audience: "business",
    daysAgo: 0,
  },
  {
    id: 2,
    title: "Defensa del proyecto de grado",
    prompt: "Defensa de mi proyecto de grado sobre un sistema de turnos para consultorios, con el perfil adjunto",
    family: "academic",
    templateKey: "academic",
    theme: themes.academic,
    slides: thesis(),
    sources: [
      {
        name: "perfil-proyecto.docx",
        kind: "docx",
        pages: 12,
        size: 318_000,
        summary: "Perfil del proyecto de grado con problema, objetivos y metodología.",
        outline: [
          { title: "Planteamiento", page: 3 },
          { title: "Objetivos", page: 6 },
          { title: "Metodología", page: 8 },
        ],
      },
    ],
    datasets: [],
    description: "Exposición de grado con citas del perfil del proyecto",
    audience: "student",
    daysAgo: 1,
  },
  {
    id: 3,
    title: "Propuesta: app de reservas para canchas",
    prompt: "Propuesta para vender una app de reservas de canchas de fútbol 5 a dueños de canchas",
    family: "proposal",
    templateKey: "proposal",
    theme: themes.proposal,
    slides: proposalDeck(),
    sources: [],
    datasets: [],
    description: "Propuesta comercial con problema, beneficios y planes",
    audience: "business",
    daysAgo: 2,
  },
  {
    id: 4,
    title: "Encuesta de satisfacción 2026",
    prompt: "Informe con los resultados de la encuesta de satisfacción 2026 por canal y mes",
    family: "data",
    templateKey: "data",
    theme: themes.data,
    slides: surveyDeck(),
    sources: [],
    datasets: [
      {
        name: "encuesta.csv",
        file: "encuesta.csv",
        sheet: null,
        rows: 1200,
        columns: [
          { key: "fecha", label: "Fecha", type: "date", detected: "date", empty: 0 },
          { key: "canal", label: "Canal", type: "text", detected: "text", empty: 0 },
          { key: "nota", label: "Nota", type: "number", detected: "number", empty: 0 },
          { key: "espera_min", label: "Espera (min)", type: "number", detected: "number", empty: 12 },
        ],
        preview: [
          ["2026-01-05", "Sucursal", 5, 4],
          ["2026-01-05", "Web", 4, 6],
          ["2026-01-06", "Teléfono", 4, 9],
          ["2026-01-06", "Correo", 3, 22],
        ],
      },
    ],
    description: "Satisfacción por canal con barras, torta, línea y dispersión",
    audience: "business",
    daysAgo: 4,
  },
  {
    id: 5,
    title: "Clase: introducción a la estadística",
    prompt: "Clase de introducción a la estadística para primer semestre, con ejemplos y práctica",
    family: "class",
    templateKey: "class",
    theme: themes.class,
    slides: classDeck(),
    sources: [],
    datasets: [],
    description: "Clase con secciones, ejemplos, una tabla y práctica",
    audience: "student",
    daysAgo: 6,
  },
  {
    id: 6,
    title: "Inducción Instituto Ejemplo",
    prompt: "Inducción para nuevos docentes del Instituto Ejemplo con la plantilla del instituto",
    family: "academic",
    templateKey: "institute",
    theme: instituteTheme,
    slides: instituteDeck(),
    sources: [],
    datasets: [],
    description: "Plantilla propia importada del instituto",
    audience: "business",
    daysAgo: 9,
  },
];

export const deckImages: Record<number, { label: string; hue: number }> = {
  60: { label: "Cancha", hue: 150 },
  61: { label: "Reserva", hue: 20 },
  62: { label: "Gráfico", hue: 210 },
  90: { label: "Instituto", hue: 340 },
};
