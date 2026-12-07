# Framenotes · Web

Cómo se ve y cómo está hecha la web. El producto está en [producto.md](producto.md), los criterios en [criterios.md](criterios.md) y el contrato con la API en [`../contract/http.yaml`](../contract/http.yaml).

## Principios

- **Interesante y útil, no genérica ni extravagante.** Cada pantalla tiene un carácter propio por cómo organiza la información, no por decoración. Simple en lo necesario: ningún elemento que no ayude a pedir, revisar o presentar.
- **Sin huecos.** El layout aprovecha todo el espacio en cada ancho, de 375 a 2560 px. No quedan columnas vacías, paneles a medio llenar, áreas muertas bajo el contenido ni contenido flotando en el centro de una pantalla grande. Si una zona puede quedar vacía (sin fuentes, sin datos, sin preferencias), la sección se reorganiza o se colapsa en vez de dejar el espacio en blanco. Se revisa en las capturas de cada pantalla con muchos datos, con pocos y sin datos.
- **Consistente.** Los mismos componentes, espaciados (escala de 4 px), alturas, alineaciones y patrones en toda la app: una diapositiva, una fuente, una tabla, un paso del agente o un estado se ven y se comportan igual en todas partes.
- **Lo más simple para el usuario.** Una sola caja para empezar; el agente hace el trabajo pesado y el usuario solo dice qué quiere. Todo lo demás (plantilla, fuentes, datos, preferencias) tiene un valor sugerido y se cambia solo si hace falta. Nada de asistentes de varios pasos ni formularios de configuración.
- **La diapositiva es la protagonista.** En el editor, la diapositiva ocupa todo el espacio disponible y la interfaz se retira alrededor. Lo que el agente cambia se ve sobre la diapositiva, no solo en el chat.
- **La IA se nota por lo que hace, no por adornos.** Sin brillos, degradados morados ni íconos de chispas. Cada respuesta del agente muestra sus pasos y lo que tocó; cada cifra muestra su origen.
- **La web no decide.** Permisos, límites y estados vienen de la API y del contrato; la web no repite reglas de [producto.md](producto.md).
- **Cada estado tiene diseño.** Carga con esqueletos con la forma del contenido, vacío con su siguiente paso, error con su motivo y la salida, y generación con las diapositivas apareciendo en su lugar.

## Stack

| Pieza | Elección |
|---|---|
| Framework | React 19 con Vite y TypeScript estricto |
| Componentes | `@ui-sdk/react` (comportamientos sin estilo: diálogo, menú, pestañas, popover, tooltip, toast, select, segmented control, scroll area, resizable, command, file input) con estilos propios; sus guías vienen en `node_modules/@ui-sdk/react/docs` |
| Rutas | React Router |
| Datos | TanStack Query con tipos generados del contrato (`openapi-typescript` y `openapi-fetch`) |
| Formularios | react-hook-form con zod; los límites salen del contrato |
| Diapositivas | Un renderizador propio en React que dibuja cada diapositiva a 1920 × 1080 y la escala; los gráficos en SVG con D3 (escalas y formas, sin su manejo del DOM) |
| Arrastrar | `@dnd-kit` para reordenar miniaturas |
| Íconos | Lucide, en trazo de 1,5 px (interfaz y diapositivas) |
| Tipografía | Geist (interfaz), Geist Mono (cifras y metadatos) y Newsreader (títulos de la app); las de las plantillas, con `@fontsource` |
| Pruebas | Vitest para la lógica pura y el renderizador; Playwright para los flujos en el navegador |
| Lint y formato | Biome |

## Marca

- **Nombre:** Framenotes, en Geist 600 con el interletrado algo cerrado.
- **Logo:** un cuadro 16:9 cuyas líneas inferiores son renglones de texto: una diapositiva con sus notas. Se dibuja en SVG, en un solo color, y funciona a 16 px (favicon) y a 40 px.
- **Tono:** claro, preciso y tranquilo. Los textos dicen qué pasó y qué hacer, sin exclamaciones.

## Sistema visual de la app

| Token | Valor | Uso |
|---|---|---|
| Papel | `#FAF8F4` | Fondo de la app |
| Hoja | `#FFFFFF` | Superficies, diálogos y menús |
| Mesa | `#EFECE6` | Fondo alrededor de la diapositiva en el editor |
| Línea | `#E8E4DC` | Separadores y contornos |
| Tinta | `#1A1917` | Texto principal |
| Tinta suave | `#5F5B54` | Texto secundario |
| Tinta tenue | `#8F8A81` | Metadatos y textos de ayuda |
| Acento | `#2F4BD8` | Acción principal, foco y selección |
| Cambio | `#FFF1B8` | Resaltado breve de lo que el agente acaba de cambiar |
| Hecho | `#2E7D4F` | Pasos completados |
| Error | `#C2410C` | Errores y diapositivas para revisar |

- **Tipografía:** Geist 14 a 15 px para la interfaz; Newsreader para los títulos de pantalla y la pregunta del inicio; Geist Mono 12 px para cifras y metadatos. Escala corta: 12, 13, 15, 17, 22 y 32 px.
- **Forma:** radios de 8 px (controles) y 12 px (superficies). Sombras solo en lo que flota y en la diapositiva sobre la mesa. Bordes de 1 px.
- **Movimiento:** 160 a 220 ms con `cubic-bezier(.16, 1, .3, 1)`; las diapositivas generadas aparecen en su lugar con un fundido; lo que cambia el agente se resalta un segundo. Respeta `prefers-reduced-motion`.
- **Densidad:** controles de 36 px en escritorio y 44 px en táctil.

## Plantillas incluidas

Cada plantilla define colores, tipografías, fondo, tratamiento del título, estilo de gráficos y los diseños de diapositiva (portada, sección, título y texto, dos columnas, gráfico, cifra destacada, tabla, cita, imagen, cierre). Tienen que verse profesionales y distintas entre sí:

| Plantilla | Carácter |
|---|---|
| Académica | Sobria, para exposiciones y defensas: fondo blanco, títulos serif, una franja de color institucional y numeración visible |
| Ejecutiva | Informe de empresa: mucho aire, sans moderna, un acento fuerte y cifras grandes |
| Propuesta | Para vender una idea: portadas a sangre de color, títulos grandes y contraste alto |
| Informe de datos | Gráficos protagonistas, cuadrícula visible y tipografía técnica |
| Clase | Para enseñar: cálida, legible a distancia, viñetas amplias y espacio para ejemplos |

## Pantallas

| Ruta | Qué muestra |
|---|---|
| `/signup` y `/login` | Registro y acceso, con una presentación de ejemplo que se arma sola al lado |
| `/` | Inicio |
| `/p/:id` | Editor |
| `/p/:id/present` | Presentar (y modo presentador) |
| `/templates` | Plantillas |
| `/preferences` | Preferencias |
| `/s/:token` | Presentación compartida (invitado) |

### Marco

Barra lateral angosta en escritorio con la marca, Inicio, Plantillas, Preferencias y la cuenta abajo. En el editor la barra se colapsa a íconos para dejar todo el espacio a la diapositiva. En celular, barra inferior.

### Inicio

Arriba, la pregunta «¿Qué presentación necesitas?» en Newsreader y una caja grande donde se escribe el pedido, se sueltan archivos (fuentes y datos) y se elige la plantilla en un selector visual con miniaturas. Debajo de la caja, ejemplos de pedidos para estudiantes y para empresas. Abajo, las presentaciones recientes en una cuadrícula de miniaturas 16:9 con título, fecha y plantilla, con buscador. Sin presentaciones, la cuadrícula muestra ejemplos que se pueden abrir y copiar.

### Editor

```
┌────┬──────────────────────────────────────────────────────────────┬──────────────────────┐
│    │ Título · plantilla ▾      ↶ ↷  Historial   Presentar  Compartir Descargar ▾        │
│ ▢  ├──────┬───────────────────────────────────────────────────────┤ Agente│Fuentes│Datos │
│ ▢  │ [1]  │                                                       │                      │
│ ▢  │ [2]  │                                                       │  conversación con    │
│    │ [3]  │                diapositiva 16:9                       │  pasos y diapositivas│
│    │ [4]  │              (toda el área disponible)                │  tocadas             │
│    │ [5]  │                                                       │                      │
│    │  …   ├───────────────────────────────────────────────────────┤                      │
│    │      │ Notas del presentador (plegables)                     │ [pedido + elemento ] │
└────┴──────┴───────────────────────────────────────────────────────┴──────────────────────┘
```

- **Miniaturas:** columna izquierda con todas las diapositivas; se reordenan arrastrando y tienen menú (duplicar, cambiar diseño, borrar). Durante la generación, las que faltan aparecen como esqueletos con su título.
- **Diapositiva:** ocupa todo el espacio; un clic selecciona un elemento (con su contorno y una barra breve: editar, pedir al agente, propiedades del gráfico); doble clic edita el texto en el lugar.
- **Panel derecho** con tres pestañas:
  - **Agente:** la conversación; cada respuesta muestra sus pasos plegables («Consultó Ventas 2026», «Cambió la diapositiva 4») y las miniaturas de lo que tocó, con «Deshacer». Si hay un elemento seleccionado, aparece como ficha en la caja del pedido. Sugerencias de próximos pedidos según la presentación.
  - **Fuentes:** los documentos con su resumen y qué diapositivas los usan; soltar archivos agrega más.
  - **Datos:** las tablas con sus columnas y tipos, sus primeras filas, los hallazgos del agente y qué gráficos las usan; reemplazar una tabla por una versión nueva.
- **Ofrecer una preferencia:** aparece como una ficha en la conversación con el texto exacto, «Recordar» y «No».
- **Historial:** un panel con cada cambio, su autor (tú o el agente) y la opción de volver a él.

### Presentar

Pantalla completa negra con la diapositiva centrada, avance con teclado, clic o toque y transiciones de la plantilla. El modo presentador (en otra ventana o en la misma con una tecla) muestra la actual, la siguiente, las notas, el número y el tiempo.

### Plantillas

Galería con las incluidas y las propias, cada una con su portada y una tira de sus diseños. «Crear desde PPTX» abre la subida y muestra lo que se tomó (colores, tipografías, logo) y lo que se reemplazó.

### Preferencias

Una lista editable de reglas en lenguaje natural, agrupadas (idioma y tono, contenido, diseño, gráficos), con la plantilla favorita arriba. Cada una dice cuándo y en qué presentación se aceptó. Sin preferencias, ejemplos que se pueden agregar con un toque.

### Vista del invitado

La presentación a ancho completo con sus miniaturas y «Presentar», con la marca de Framenotes discreta. En celular, las diapositivas una debajo de otra.

## Estructura

```
web/src/
├── app/         arranque, rutas, proveedores, marco y estilos globales
├── features/    auth, home, editor, agent, sources, data, templates, preferences, present, share, export
├── slides/      renderizador de diapositivas, diseños, gráficos y temas de las plantillas, compartido por editor, presentar, compartir y exportar
├── components/  primitivas sobre @ui-sdk/react (botón, campo, diálogo, menú, pestañas, toast, esqueleto) y la marca
├── lib/         cliente HTTP, errores, tipos y límites generados del contrato, flujo SSE y formato
└── test/        datos y utilidades de prueba
```

- Cada feature separa sus componentes de su lógica pura (`*.model.ts`), que no importa React y tiene pruebas.
- Archivos con nombres de una palabra, salvo los componentes en PascalCase (`Slide.tsx`) y los hooks `useFoo.ts`.
- Textos de la interfaz en español; código en inglés y sin comentarios.

## Pruebas

- **Lógica pura y renderizador:** Vitest, con los límites por los dos lados y cada diseño de cada plantilla renderizado con textos cortos, largos y vacíos.
- **Navegador:** Playwright contra el stack levantado con `make up`, con capturas de cada pantalla a 375, 1440 y 2560 px (el editor a 1280, 1440 y 2560), con muchos datos, pocos y ninguno.
- `make check` corre los tipos, el lint, las pruebas y la compilación de la web.
