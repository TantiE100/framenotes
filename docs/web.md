# Framenotes · Web

Cómo se ve y cómo está hecha la web. El producto está en [producto.md](producto.md), los criterios en [criterios.md](criterios.md) y el contrato con la API en [`../contract/http.yaml`](../contract/http.yaml).

## Principios

- **Interesante y útil, no genérica ni extravagante.** Cada pantalla tiene un carácter propio por cómo organiza la información, no por decoración. Simple en lo necesario: ningún elemento que no ayude a leer, encontrar o actuar.
- **Sin huecos.** El layout aprovecha todo el espacio en cada ancho, de 375 a 2560 px. No quedan columnas vacías, paneles a medio llenar, áreas muertas bajo el contenido ni contenido flotando en el centro de una pantalla grande. Si una zona puede quedar vacía (sin escenas, sin tareas, sin clips), la sección se reorganiza o se colapsa en vez de dejar el espacio en blanco. Se revisa en las capturas de cada pantalla con datos reales, con pocos datos y sin datos.
- **Consistente.** Los mismos componentes, espaciados (escala de 4 px), alturas, alineaciones y patrones en toda la app: un tiempo, un hablante, una acción o un estado se ven y se comportan igual en todas partes.
- **Se lee como un documento, no como un panel.** Una reunión es un texto bien compuesto (resumen, capítulos, transcripción) con el video al lado. Tipografía cuidada, columnas de lectura de 60 a 72 caracteres, aire y jerarquía; nada de tarjetas dentro de tarjetas ni grillas de widgets.
- **El tiempo es el hilo.** Todo lo que se muestra (palabra, capítulo, escena, decisión, tarea, cita) lleva su momento en monoespaciada y, al tocarlo, el video va ahí. Es la interacción central y tiene que sentirse inmediata.
- **La IA se nota por lo que hace, no por adornos.** Sin brillos, degradados morados ni íconos de chispas. Lo generado por IA se distingue con una marca discreta y siempre muestra su fuente.
- **La web no decide.** Permisos, límites y estados vienen de la API y del contrato; la web no repite reglas de [producto.md](producto.md).
- **Cada estado tiene diseño.** Carga con esqueletos con la forma del contenido, vacío con su siguiente paso, error con su motivo y la salida, y procesamiento con sus etapas.

## Stack

| Pieza | Elección |
|---|---|
| Framework | React 19 con Vite y TypeScript estricto |
| Componentes | `@ui-sdk/react` (comportamientos sin estilo: diálogo, menú, pestañas, popover, tooltip, toast, slider, select, segmented control, scroll area, resizable, command) con estilos propios; sus guías vienen en `node_modules/@ui-sdk/react/docs` |
| Rutas | React Router |
| Datos | TanStack Query con tipos generados del contrato (`openapi-typescript` y `openapi-fetch`) |
| Formularios | react-hook-form con zod; los límites salen del contrato |
| Íconos | Lucide, en trazo de 1,5 px |
| Tipografía | Newsreader (títulos y resumen), Geist (interfaz) y Geist Mono (tiempos), con `@fontsource` |
| Pruebas | Vitest para la lógica pura; Playwright para los flujos en el navegador |
| Lint y formato | Biome |

## Marca

- **Nombre:** Framenotes, en Geist 600 con el interletrado algo cerrado.
- **Logo:** un cuadro de película cuyas tres líneas inferiores son renglones de texto: un fotograma que se vuelve nota. Se dibuja en SVG, en un solo color, y funciona a 16 px (favicon) y a 40 px.
- **Tono:** claro, preciso y tranquilo. Los textos dicen qué pasó y qué hacer, sin exclamaciones.

## Sistema visual

| Token | Valor | Uso |
|---|---|---|
| Papel | `#FAF8F4` | Fondo de la app |
| Hoja | `#FFFFFF` | Superficies de lectura, diálogos y menús |
| Línea | `#E8E4DC` | Separadores y contornos |
| Tinta | `#1A1917` | Texto principal |
| Tinta suave | `#5F5B54` | Texto secundario |
| Tinta tenue | `#8F8A81` | Tiempos, metadatos y textos de ayuda |
| Acento | `#2F4BD8` | Acción principal, foco, selección y palabra actual |
| Resaltado | `#FFF1B8` | Coincidencias de búsqueda y tramo seleccionado |
| Hecho | `#2E7D4F` | Tareas hechas |
| Error | `#C2410C` | Errores |
| Escenario | `#141414` | Fondo del video |

- **Hablantes:** ocho tonos apagados y distinguibles (`#3B6EA8`, `#B4543A`, `#4E8A5B`, `#8A5DB0`, `#B08A2E`, `#2E8A8A`, `#A64D79`, `#6B7280`), usados en la inicial del hablante, en su nombre y en sus tramos de la línea de tiempo, nunca de fondo de texto.
- **Tipografía:** Newsreader para el título de la reunión, los títulos de capítulo y el resumen; Geist 14 a 15 px para la interfaz; Geist Mono 12 px para los tiempos. Escala corta: 12, 13, 15, 17, 22 y 32 px.
- **Forma:** radios de 8 px (controles) y 12 px (superficies). Sombras solo en lo que flota (menús, diálogos, toasts). Bordes de 1 px.
- **Movimiento:** 160 a 220 ms con `cubic-bezier(.16, 1, .3, 1)`; los paneles entran deslizándose 8 px, las listas aparecen de forma escalonada y el cambio de palabra actual no tiene animación. Respeta `prefers-reduced-motion`.
- **Densidad:** controles de 36 px en escritorio y 44 px en táctil.

## Pantallas

| Ruta | Qué muestra |
|---|---|
| `/signup` y `/login` | Registro y acceso: columna centrada con la marca, el formulario y una línea de qué es Framenotes |
| `/` | Biblioteca |
| `/m/:id` | Reunión |
| `/tasks` | Pendientes |
| `/ask` | Preguntar sobre toda la biblioteca |
| `/record` | Grabar |
| `/s/:token` | Reunión compartida (invitado) |
| `/c/:token` | Clip compartido (invitado) |

### Marco

Barra lateral angosta en escritorio con la marca, Biblioteca, Pendientes, Preguntar, «Nueva reunión» (subir o grabar) y la cuenta abajo. En celular pasa a una barra inferior con cuatro destinos y el botón de nueva reunión. `⌘K` abre una paleta para buscar en la biblioteca y saltar a cualquier reunión.

### Biblioteca

Encabezado con el buscador grande. Lista de reuniones agrupadas por fecha (Hoy, Esta semana, Antes): miniatura 16:9, título en Newsreader, fecha, duración, iniciales de colores de los hablantes y, si se está procesando, la etapa con una barra fina. Al buscar, la lista cambia a resultados por fragmento con la coincidencia resaltada, y por escena con su miniatura bajo «En pantalla». Soltar un archivo en cualquier parte de la biblioteca lo sube.

### Reunión

Dos columnas en escritorio, una en celular:

- **Izquierda, fija:** el video (o la forma de onda si es solo audio), los controles y la línea de tiempo con los tramos de cada hablante y las marcas de los capítulos. Debajo, la tira de escenas.
- **Derecha, de lectura:** el título editable en Newsreader y los metadatos; pestañas Notas, Transcripción, Preguntar y Clips.
  - **Notas:** el resumen en Newsreader 17 px; los capítulos como una lista con miniatura, tiempo, título y resumen corto; las decisiones y las tareas con su responsable, su tiempo y la marca de IA.
  - **Transcripción:** fragmentos con la inicial y el nombre del hablante, el tiempo y el texto palabra por palabra. Buscador fijo arriba, «Volver al momento actual» cuando el usuario se desplaza, selección de texto con una barra flotante («Crear clip», «Copiar con el tiempo»), y edición del fragmento al hacer doble clic.
  - **Preguntar:** el chat sobre la reunión con preguntas sugeridas a partir de las notas.
  - **Clips:** los clips de la reunión con su estado.
- **Hablantes:** un popover desde cualquier nombre para renombrarlo, ver sus sugerencias y reasignar el fragmento.
- **Procesando:** las etapas en una lista vertical que se completa en vivo; lo que ya está listo (el video, la transcripción) se muestra en cuanto existe.

### Pendientes

Lista por responsable con su inicial de color. Cada tarea muestra su texto, su reunión, su tiempo, el seguimiento con la cita (avanzada, terminada o bloqueada) y una casilla para marcarla hecha con una animación breve. Filtros por responsable y por reunión arriba.

### Preguntar

Conversación a ancho de lectura. Las respuestas llegan en streaming con el texto ya formateado, y las citas son fichas con la miniatura y el tiempo que abren la reunión en ese momento. Con la conversación vacía, sugerencias que salen de las reuniones recientes.

### Grabar

Elección entre Pantalla y Cámara como dos opciones grandes; la vista previa, el tiempo y el nivel del micrófono mientras graba; y la subida automática con su avance al detener.

### Vistas del invitado

La reunión compartida es la misma vista de lectura, sin edición, sin Preguntar y con la marca de Framenotes discreta. El clip compartido es el video centrado con su título, la reunión de origen y el momento.

## Estructura

```
web/src/
├── app/         arranque, rutas, proveedores, marco y estilos globales
├── features/    auth, library, meeting, transcript, notes, speakers, tasks, ask, clips, record, share
├── components/  primitivas sobre @ui-sdk/react (botón, campo, diálogo, menú, pestañas, toast, esqueleto) y la marca
├── lib/         cliente HTTP, errores, tipos y límites generados del contrato, flujo SSE y formato de tiempos
└── test/        datos y utilidades de prueba
```

- Cada feature separa sus componentes de su lógica pura (`*.model.ts`), que no importa React y tiene pruebas.
- Archivos con nombres de una palabra, salvo los componentes en PascalCase (`Player.tsx`) y los hooks `useFoo.ts`.
- Textos de la interfaz en español; código en inglés y sin comentarios.

## Pruebas

- **Lógica pura:** Vitest, con los límites por los dos lados.
- **Navegador:** Playwright contra el stack levantado con `make up`, con capturas a 375 y 1440 px de cada pantalla.
- `make check` corre los tipos, el lint, las pruebas y la compilación de la web.
