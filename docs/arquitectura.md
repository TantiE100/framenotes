# Framenotes · Arquitectura

Cómo se reparte el sistema, qué hace cada parte, cómo se procesan los videos, cómo interviene la IA y cómo se guardan los datos. Qué hace el producto está en [producto.md](producto.md); cómo está hecha la API por dentro, en [api.md](api.md); los pedidos y respuestas, en [`../contract/http.yaml`](../contract/http.yaml).

## Visión general

```
Navegador ──HTTP──▶ Caddy ──/api──▶ API (Go) ──▶ PostgreSQL
                      │                 ├──▶ ffmpeg / ffprobe
                 web (Angular)          ├──▶ whisper.cpp
                                        ├──▶ Claude (Anthropic)
                                        └──▶ archivos de video (volumen)
```

| Parte | Qué hace |
|---|---|
| Web (Angular) | Muestra la información y envía las acciones. No decide nada: lo que está permitido (subir, comentar, decidir, confirmar) lo devuelve la API en cada recurso. |
| API (Go) | Guarda todo, aplica las reglas del producto, procesa los videos, transcribe y llama a la IA. Es la única que toca la base, los archivos y Claude. |
| PostgreSQL | Proyectos, versiones, comentarios, tareas, verificaciones, transcripciones, editores y sesiones. |
| Volumen de archivos | Los videos subidos, los normalizados, las portadas y los cuadros extraídos para la verificación. |
| Caddy | Sirve la web y reenvía `/api` a la API. |

Todo corre en Docker con `compose.yaml`.

## Stack y por qué

| Pieza | Elección | Por qué |
|---|---|---|
| Frontend | Angular 22 (standalone, signals) | El framework de la materia desde el Hito 3; las signals encajan con un reproductor que cambia de estado cuadro a cuadro. |
| Backend | Go, arquitectura hexagonal | Un binario sin dependencias de ejecución, concurrencia simple para procesar videos en segundo plano y tipado estricto para las reglas. |
| Base de datos | PostgreSQL | Relaciones claras (proyecto → versión → comentario → tarea), transacciones para las decisiones y JSONB para dibujos y forma de onda. |
| Video | ffmpeg y ffprobe | El estándar para leer, normalizar y extraer cuadros y audio de cualquier video. |
| Transcripción | whisper.cpp, modelo `small` cuantizado | Corre en el servidor sin GPU y sin enviar el audio a terceros; detecta el idioma solo. |
| IA generativa | Claude Opus 5.5 (`claude-opus-5-5`) | Lee texto e imágenes en la misma llamada, devuelve JSON validado contra un esquema y responde en streaming. |

## Acceso

- **Editor:** inicia sesión con correo y contraseña. La sesión es una cookie `HttpOnly` con un token aleatorio cuyo hash se guarda en `session`. Dura 12 horas.
- **Cliente:** entra por `/r/{token}`, el link de revisión del proyecto. El token tiene 32 bytes aleatorios en base64url, se crea con el proyecto y no cambia. El nombre del cliente lo guarda la web en el navegador y viaja en cada acción que escribe (comentario, decisión, confirmación).
- La API expone los mismos recursos del proyecto por dos raíces: `/projects/{id}` para el editor y `/reviews/{token}` para el cliente. El acceso resuelve el proyecto y el actor (editor o cliente) y los casos de uso deciden qué puede hacer cada uno.
- Las cuentas de editor se crean con `api create-editor <correo> <nombre>`, que imprime una contraseña aleatoria de 20 caracteres.

## Procesamiento de una versión

Al subir, la API guarda el archivo, crea la versión en estado `processing` y responde de inmediato. Un trabajo en segundo plano hace, en orden:

1. **Leer** el archivo con ffprobe: contenedor, duración, cuadros por segundo, tamaño y si tiene audio. Si no es MP4 ni MOV, no tiene video o supera los 10 minutos, la versión pasa a `failed` con el motivo.
2. **Normalizar** a MP4 H.264 con audio AAC, a cuadros por segundo constantes y con el índice al inicio para reproducir mientras descarga. Si el original ya es H.264 en `yuv420p` y no pasa de 1080 de alto, solo se reempaqueta, sin recodificar; si no, se recodifica a 1080 de alto como máximo.
3. **Portada:** un cuadro al 10 % de la duración, en JPEG.
4. **Forma de onda:** 1000 picos normalizados entre 0 y 1; plana si no hay audio.
5. **Transcripción:** audio a 16 kHz mono y whisper.cpp; se guardan los fragmentos con su inicio y fin en milisegundos. Sin audio, se salta.
6. La versión pasa a `ready`. Si es la v2 o posterior y hay tareas abiertas, se encolan sus verificaciones.

Los trabajos de video corren de a uno (usan toda la CPU); los de IA, en paralelo. Al arrancar, la API vuelve a encolar lo que quedó a medias: versiones en `processing`, tareas en `generating` y verificaciones en `pending`.

La web se entera de los cambios consultando el recurso cada 2 segundos mientras haya algo en proceso; no hay conexión en vivo.

## IA

Las tres funciones usan Claude Opus 5.5 con pensamiento adaptativo. Si Claude rechaza un pedido por sus políticas, la API reintenta con el modelo de respaldo por defecto (`fallbacks: "default"`).

### Tareas

- **Cuándo:** al pedir cambios. La versión pasa a `tasks: generating`.
- **Entrada:** los comentarios de la ronda (id, tiempo, texto, autor y el dibujo como figuras con coordenadas relativas) y, por cada comentario, el cuadro del video en JPEG.
- **Salida (JSON validado):** `tasks: [{title, comment_ids}]` y `no_change: [comment_id]`.
- **Validación del dominio:** cada comentario aparece en al menos una tarea o en `no_change`, nunca en ambos; ningún id ajeno a la ronda; títulos de 1 a 120 caracteres. Si no cumple, cuenta como fallo.
- **Tiempo de la tarea:** el del primero de sus comentarios.
- **Resultado:** `tasks: ready` o `tasks: failed`; el editor reintenta.

### Verificación

- **Cuándo:** al quedar lista una versión nueva, una por cada tarea abierta.
- **Antes de la IA:** si el tiempo de la tarea no existe en la versión anterior o en la nueva, el veredicto es `unconfirmed` sin llamar a Claude.
- **Entrada:** el título de la tarea, sus comentarios, el cuadro de la versión anterior y el de la nueva en ese tiempo (JPEG de hasta 1280 de ancho) y la transcripción de ambas versiones 5 segundos antes y después.
- **Salida (JSON validado):** `verdict` (`resolved`, `unresolved` o `unconfirmed`) y `explanation` de una o dos oraciones en español.
- **Instrucción clave:** si lo pedido no se ve en el cuadro ni se escucha en la transcripción (música, efectos de sonido, un recorte que movió el plano), el veredicto es `unconfirmed`.
- Los cuadros se guardan para mostrarlos lado a lado.

### Asistente

- **Cuándo:** cada pregunta del editor o del cliente. La web envía la conversación completa; la API no la guarda.
- **Contexto:** el proyecto entero como texto: versiones, comentarios con tiempo, tareas con su estado y veredicto, y las transcripciones. Va en el mensaje de sistema con caché, así las preguntas siguientes no lo pagan entero.
- **Reglas del mensaje de sistema:** responde en español; cita cada momento como `[v2 · 01:23]`; si el dato no está en el contexto, lo dice; solo consulta, nunca cambia nada; si la pregunta es ajena al proyecto, declina en una oración.
- **Respuesta:** streaming por Server-Sent Events.

## Datos

Esquema en PostgreSQL, con las mismas convenciones en todas las tablas:

- Nombres en singular y en inglés; claves `BIGINT GENERATED ALWAYS AS IDENTITY`.
- Fechas en `TIMESTAMPTZ` con `created_at` y `updated_at` donde la fila cambia.
- La base solo impone la estructura: claves foráneas, `NOT NULL` y unicidad. Los rangos y los estados válidos los decide el dominio, no un `CHECK`.
- Cada clave foránea tiene su índice.
- Migraciones en `api/migrations/` con fecha en el nombre; la API las aplica al arrancar.

```
editor ─┐
      └─< session

project ─< version ─< comment >─┐
   │          │                 task_comment
   │          ├─< transcript_segment
   │          └─< verification >─ task
   └─< task ────────────────────────┘
```

| Tabla | Columnas |
|---|---|
| `editor` | `id`, `name`, `email` (único sin distinguir mayúsculas), `password_hash`, `created_at`, `updated_at` |
| `session` | `token_hash` (clave), `editor_id`, `created_at`, `expires_at`, `revoked_at` |
| `project` | `id`, `name`, `client`, `review_token` (único), `created_by` → `editor`, `created_at`, `updated_at` (última actividad) |
| `version` | `id`, `project_id`, `number`, `status` (`processing`, `ready`, `failed`), `failure`, `duration_ms`, `frame_rate_num`, `frame_rate_den`, `width`, `height`, `has_audio`, `waveform` (JSONB), `decision` (`changes_requested`, `approved` o nulo), `decided_by`, `decided_at`, `tasks_status` (`generating`, `ready`, `failed` o nulo), `created_at`, `ready_at` |
| `comment` | `id`, `version_id`, `frame`, `author`, `body`, `drawing` (JSONB), `no_change`, `created_at`, `updated_at` |
| `task` | `id`, `project_id`, `version_id` (la ronda que la generó), `title`, `at_ms`, `created_at` |
| `task_comment` | `task_id`, `comment_id` (clave compuesta) |
| `verification` | `id`, `task_id`, `version_id` (la versión verificada), `status` (`pending`, `done`, `failed`), `verdict`, `explanation`, `confirmation` (`closed`, `reopened` o nulo), `confirmed_by`, `confirmed_at`, `created_at`, `updated_at`; única por tarea y versión |
| `transcript_segment` | `id`, `version_id`, `start_ms`, `end_ms`, `text` |

Detalles:

- El número de versión es único por proyecto entre las versiones que no fallaron (índice parcial), así una versión fallida no consume su número.
- El estado de una tarea no se guarda: está cerrada si su última verificación tiene `confirmation = closed`; si no, está abierta. Una tarea está arrastrada si viene de una ronda anterior a la última que pidió cambios.
- La última versión de un proyecto es la de mayor número que no falló. El estado del proyecto se deriva de ella.
- El dibujo es una lista de trazos `{tool: pen|rect|arrow, points: [{x, y}]}` con coordenadas relativas al cuadro, de 0 a 1.

## Archivos

Viven en el volumen montado en `MEDIA_DIR`:

```
versions/{id}/source          el archivo subido, tal cual
versions/{id}/video.mp4       el normalizado, el que se reproduce
versions/{id}/poster.jpg
versions/{id}/frames/{ms}.jpg cuadros extraídos para la IA
```

Una versión fallida borra su carpeta. La API sirve los videos con soporte de rangos para poder saltar a cualquier punto.

## Límites técnicos

Son constantes con nombre en el adaptador que los usa, no variables de entorno:

| Límite | Valor | Dónde |
|---|---|---|
| Tamaño de la subida | 1 GB | `domain` (regla del producto) |
| Duración del video | 10 minutos | `domain` (regla del producto) |
| Sesión del editor | 12 horas | `platform/session` |
| Consultas mientras procesa | cada 2 segundos | web |
| Mensajes por conversación del asistente | 40, de hasta 2000 caracteres | `inbound/rest` |
| Pedidos al asistente | 10 por minuto por proyecto | `inbound/rest` |
| Intentos de login | 5 fallidos por correo y por IP bloquean 15 minutos | `platform/ratelimit` |
