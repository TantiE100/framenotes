# Framenotes · Web

Cómo está hecha la web y qué hace cada pantalla. El producto está en [producto.md](producto.md), los criterios en [criterios.md](criterios.md) y el contrato con la API en [`../contract/http.yaml`](../contract/http.yaml).

## Principios

- **La web no decide.** Lo que se puede hacer lo dice `can` de cada versión y `permissions` del proyecto; los límites de subida, el detalle del proyecto; los límites de los campos, el contrato. La web no repite ninguna regla de [producto.md](producto.md).
- **Interfaz limpia.** Fondo claro, una sola tipografía, un color de acento y el video sobre un escenario gris oscuro neutro para juzgar bien el color. Sin decoración que no informe.
- **Cada estado tiene pantalla.** Carga con esqueletos, vacío con su siguiente paso, error con su motivo y la salida. Nunca un «no hay datos» mientras carga.
- **Del celular al escritorio.** El cliente suele revisar desde el celular: todo se usa con el dedo, incluido dibujar.

## Stack

| Pieza | Elección |
|---|---|
| Framework | Angular 22: componentes standalone, signals, control de flujo nativo, sin zone.js |
| Datos | `HttpClient` y `httpResource`; tipos generados desde el contrato con `openapi-typescript` |
| Primitivas | Angular CDK (diálogo, overlay, portapapeles, a11y). Sin librería de componentes visual |
| Íconos | `lucide-angular` |
| Tipografía | Geist y Geist Mono (`@fontsource-variable`) |
| Pruebas | Vitest para la lógica pura; Playwright para el flujo en el navegador |
| Formato y lint | Biome para TypeScript; plantillas con chequeo estricto de Angular |

## Rutas

| Ruta | Quién | Qué muestra |
|---|---|---|
| `/login` | Editor | Formulario de acceso; `?next=` vuelve a la ruta pedida |
| `/projects` | Editor | Lista de proyectos y «Nuevo proyecto» |
| `/projects/:id` | Editor | Redirige a la última versión, o al espacio vacío si no hay ninguna |
| `/projects/:id/v/:number` | Editor | Espacio de revisión |
| `/r/:token` | Cliente | Pide el nombre si falta y redirige a la última versión |
| `/r/:token/v/:number` | Cliente | Espacio de revisión |
| `**` | Ambos | Página no encontrada |

`/` redirige a `/projects`. Una sesión vencida (`401`) lleva a `/login?next=<ruta actual>`. Un token inválido muestra «Este link de revisión no es válido» sin datos de ningún proyecto.

## Pantallas

### Acceso

Tarjeta centrada con el nombre del producto, correo y contraseña con el ojo para mostrarla. Los errores van bajo cada campo con borde rojo; el de credenciales, bajo el formulario.

### Proyectos

Cuadrícula de tarjetas: portada 16:9 de la última versión, nombre, cliente, versión actual y una etiqueta de estado. «Nuevo proyecto» abre un diálogo con nombre y cliente; al crear entra al proyecto. Sin proyectos, una invitación a crear el primero. Arriba a la derecha, el editor y «Cerrar sesión».

### Espacio de revisión

```
┌──────────────────────────────────────────────────────────────────────────┐
│ ← Proyectos   Spot de verano · Andina Films   [En revisión]   v1 v2      │
│                                     editor: Copiar link · Subir versión  │
│                                     cliente: Pedir cambios · Aprobar     │
├───────────────────────────────────────────────┬──────────────────────────┤
│                                               │ Comentarios │ Cambios │  │
│                 escenario                     │ Transcripción │ Asist.   │
│           video + capa de dibujo              │                          │
│                                               │   contenido de la        │
├───────────────────────────────────────────────┤   pestaña                │
│ ▶  ◀▮ ▮▶  01:23:12 / 02:10:00   CC   Comentar │                          │
├───────────────────────────────────────────────┤                          │
│ ▁▃▅▇▅▃▁▂▄▆▇▆▄▂▁  forma de onda · marcas · ▏   │                          │
└───────────────────────────────────────────────┴──────────────────────────┘
```

- **Encabezado:** volver, nombre y cliente, estado del proyecto, selector de versión (las anteriores, de solo lectura, con un aviso para volver a la última) y las acciones del actor según `can` y `permissions`. El cliente ve su nombre con «No soy {nombre}».
- **Escenario:** el video centrado respetando su proporción (horizontal, vertical o cuadrado) y la capa de dibujo encima, del mismo tamaño que la imagen visible.
- **Controles:** reproducir, cuadro anterior y siguiente, tiempo `mm:ss:ff` con los cuadros por segundo de la versión, subtítulos y «Comentar» si `can.comment`. Teclado en escritorio: espacio, flechas y `C`, salvo mientras se escribe.
- **Línea de tiempo:** forma de onda dibujada en canvas con los 1000 picos, una marca por comentario y el cabezal. Se arrastra para saltar.
- **Panel:** cuatro pestañas. En celular pasa debajo del reproductor y las decisiones del cliente quedan en una barra fija abajo.
- **Versión procesando:** el escenario muestra «Preparando la versión» y la web consulta cada 2 segundos hasta que cambie. Una versión fallida (solo la ve el editor) muestra su motivo y la opción de subir otra vez.

### Pestaña Comentarios

- Lista ordenada por cuadro: tiempo, autor, texto y una miniatura con el dibujo sobre un recuadro con la proporción del video. Al tocar uno, el video salta a su cuadro, se pausa y muestra el dibujo.
- **Componer** (cliente, `can.comment`): «Comentar» pausa el video y abre el compositor arriba de la lista con el tiempo fijado; sobre el escenario aparecen lápiz, rectángulo, flecha y deshacer. Guardar exige texto. El cliente puede editar o borrar los suyos mientras la ronda está abierta.
- Los comentarios marcados «sin cambio pedido» llevan esa etiqueta después de la ronda.

### Pestaña Cambios

- Según `tasks_status`: nada (ronda abierta), «Generando las tareas…», la lista, o el error con «Reintentar» para el editor.
- Cada tarea: título, tiempo, «arrastrada» si viene de antes, estado y sus comentarios de origen. Al tocarla, el video salta a su tiempo y se resaltan sus comentarios.
- Con verificación: el veredicto (resuelta, no resuelta, sin confirmar, verificando, sin verificar), la explicación y los cuadros antes y después lado a lado, que se amplían al tocarlos. El cliente cierra o deja pendiente según `can.confirm`; el editor solo ve.

### Pestaña Transcripción

Fragmentos con su tiempo; el actual se resalta y se mantiene a la vista mientras reproduce. Al tocar uno, el video salta. El buscador filtra sin distinguir mayúsculas ni tildes, resalta la coincidencia y dice cuántas hay. Sin voz, lo dice.

### Pestaña Asistente

Vacía, muestra tres preguntas de ejemplo. Las respuestas llegan en streaming. Las citas `[v2 · 01:23]` son botones que cambian a esa versión y saltan a ese tiempo. Un error permite reenviar. La conversación vive mientras la página está abierta.

### Diálogos

- **Subir versión:** zona para soltar o elegir el archivo, validación de formato y tamaño con los límites del detalle del proyecto antes de subir, y barra de progreso.
- **Pedir cambios y aprobar:** resumen de lo que se envía (comentarios nuevos, tareas abiertas) y confirmación.
- **Nombre del cliente:** la primera vez que abre el link; se guarda en el navegador.

## Sistema visual

| Token | Valor | Uso |
|---|---|---|
| Fondo | `#F6F5F2` | Página |
| Superficie | `#FFFFFF` | Tarjetas, panel, diálogos |
| Borde | `#E6E3DD` | Separadores y contornos |
| Tinta | `#1C1B19` | Texto principal |
| Tinta suave | `#6E6A63` | Texto secundario y tiempos |
| Escenario | `#161616` | Fondo del video |
| Acento | `#E8590C` | Acción principal, selección, marcas, dibujos y cabezal |
| Resuelta | `#2F9E44` | Veredicto y tarea cerrada |
| No resuelta | `#E03131` | Veredicto y errores |
| Sin confirmar | `#868E96` | Veredicto sin evidencia |

Geist para el texto y Geist Mono para tiempos y números. Radios de 10 px, sombras suaves y transiciones de 150 a 200 ms en todo lo que aparece, cambia o se va.

## Estructura

```
web/src/app/
├── app.ts · app.config.ts · app.routes.ts
├── core/        cliente HTTP, errores, sesión y guardas, tipos y límites generados del contrato, consulta periódica
├── shared/      primitivas de interfaz (botón, campo, pestañas, diálogo, esqueleto, etiqueta, aviso) y formato
└── features/
    ├── auth/      acceso
    ├── projects/  lista, tarjeta y nuevo proyecto
    └── review/    espacio de revisión: encabezado, reproductor, dibujo, línea de tiempo, pestañas, diálogos y nombre del cliente
```

- Cada feature separa sus componentes de su lógica pura (`*.model.ts`: tiempo, dibujo, citas, búsqueda, flujo SSE), que no importa Angular y tiene pruebas.
- Los tipos del contrato se generan con `pnpm api:types` en `core/contract/`; nada escribe a mano un tipo que ya está en el contrato.
- Archivos con nombres de una palabra (`player.ts`, `timeline.ts`, `composer.ts`).
- Textos de la interfaz en español; código en inglés y sin comentarios.

## Pruebas

- **Lógica pura:** Vitest, con los límites por los dos lados.
- **Navegador:** Playwright contra el stack levantado con `make up`: el flujo principal completo (crear proyecto, subir v1, comentar con dibujo desde un celular de 375 px, pedir cambios, ver tareas, subir v2, ver la verificación, confirmar, preguntar al asistente y aprobar), con capturas a 375 y 1440 px.
- `make check` corre además los tipos, el lint, las pruebas y la compilación de la web.
