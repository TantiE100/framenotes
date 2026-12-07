# Framenotes · Arquitectura

Cómo se reparte el sistema, cómo se procesa una grabación, cómo interviene la IA, cómo se busca y cómo se guardan los datos. Qué hace el producto está en [producto.md](producto.md); cómo está hecha la API por dentro, en [api.md](api.md); los pedidos y respuestas, en [`../contract/http.yaml`](../contract/http.yaml).

## Visión general

```
Navegador ──HTTP──▶ Caddy ──/api──▶ API (Go) ──▶ PostgreSQL
                      │                 ├──▶ ffmpeg / ffprobe
                 web (React)            ├──▶ sherpa-onnx (en el proceso, por cgo)
                                        ├──▶ whisper.cpp
                                        ├──▶ Claude (Anthropic)
                                        └──▶ archivos (volumen)
```

| Parte | Qué hace |
|---|---|
| Web (React) | Muestra la información, graba pantalla o cámara y envía las acciones. No decide nada: lo que se puede hacer con una reunión lo devuelve la API en `can`, y los límites en `GET /limits`. Está en [web.md](web.md). |
| API (Go) | Guarda todo, aplica las reglas del producto, procesa las grabaciones, separa hablantes, transcribe, detecta escenas, llama a la IA y renderiza clips. Es la única que toca la base, los archivos y Claude. |
| PostgreSQL | Cuentas, sesiones, reuniones, hablantes, transcripción, escenas, notas, tareas, seguimientos y clips, con los índices de búsqueda. |
| Volumen de archivos | La grabación normalizada, el póster, los cuadros de las escenas, los clips y, mientras se procesa, el original y el audio de 16 kHz. |
| Caddy | Sirve la web y reenvía `/api` a la API. |

Todo corre en Docker con `compose.yaml`.

## Stack y por qué

| Pieza | Elección | Por qué |
|---|---|---|
| Frontend | React 19 con `@ui-sdk/react` | Lo decide [web.md](web.md). |
| Backend | Go, arquitectura hexagonal | Un binario, concurrencia simple para procesar en segundo plano y tipado estricto para las reglas. |
| Base de datos | PostgreSQL 17 con `unaccent` y `pg_trgm` | Relaciones claras (reunión → hablante → fragmento), transacciones por etapa, búsqueda sin tildes por subcadena y búsqueda de texto completo en español, sin un servicio aparte. |
| Video | ffmpeg y ffprobe | Leer, normalizar, medir cambios de escena, extraer cuadros y audio, y quemar subtítulos con libass. |
| Separación de hablantes | sherpa-onnx con pyannote segmentation 3.0 y CAM++ de 3D-Speaker | Corre local, sin GPU y sin enviar el audio a terceros, dentro del proceso de la API por cgo. De paso detecta dónde hay voz, lo que filtra lo que whisper inventa en el silencio. |
| Transcripción | whisper.cpp, modelo `small` cuantizado, con tiempos por token (DTW) | Local y sin GPU; detecta el idioma solo; da el tiempo de cada palabra. |
| IA generativa | Claude Opus 5.5 (`claude-opus-5-5`) | Lee texto e imágenes en la misma llamada, devuelve JSON contra un esquema y responde en streaming. |

## Acceso

- **Cuenta:** cualquiera se registra con nombre, correo y contraseña (de 8 caracteres a 72 bytes, el límite de bcrypt). El correo es único sin distinguir mayúsculas.
- **Sesión:** una cookie `HttpOnly` y `SameSite=Lax` con un token aleatorio de 32 bytes cuyo hash SHA-256 se guarda en `session`. Dura 30 días y cerrar sesión la revoca.
- **Dueño:** cada reunión pertenece a una cuenta y cada consulta del usuario filtra por esa cuenta en SQL. Pedir algo de otra cuenta da el mismo `404` que algo que no existe (`meeting_not_found`, `task_not_found`...), así no se puede saber si existe.
- **Invitado:** entra por `/shared/meetings/{token}` o `/shared/clips/{token}`. El token tiene 32 bytes aleatorios en base64url y vive en `meeting.share_token` o `clip.share_token`. Desactivar el link pone el token en `null`; activarlo de nuevo crea otro, así el anterior deja de servir. Un token resuelve solo su reunión (lista) o su clip (listo) y nunca abre otra cosa: el link de una reunión no muestra sus clips ni los seguimientos de sus tareas (que nombran otras reuniones del dueño), y el de un clip no abre su reunión. Todo lo del invitado es `GET`.

## Procesamiento de una reunión

### Subida

La subida llega en `multipart/form-data` y se escribe en `uploads/` mientras se cuentan los bytes (más de 2 GB corta la subida). Al terminar, ffprobe la lee **antes** de crear la reunión: si la extensión o el contenedor no son de los permitidos, si no tiene audio ni video, si no se puede leer o si dura más de 60 minutos, la API responde `400` con el motivo, borra el archivo y no queda ninguna reunión. Si la subida se cancela, el archivo a medio escribir se borra y tampoco queda nada.

- **Formatos:** la extensión del archivo tiene que ser `mp4`, `mov`, `webm`, `mp3`, `m4a` o `wav`, y el contenedor que ve ffprobe tiene que ser de la misma familia (`mov,mp4,m4a,...`, `matroska,webm`, `mp3` o `wav`).
- **Duración:** la del contenedor. Si no la declara, como pasa con el WebM que graba Chrome con `MediaRecorder`, se mide con el último paquete del primer flujo, sin decodificar.
- **Fecha (`recorded_at`):** la etiqueta `creation_time` del archivo si existe y no está en el futuro; si no, el momento de la subida.
- **Título:** el que envía el usuario o, vacío, el nombre del archivo sin la extensión.

Con la grabación válida, la API crea la reunión en `processing`, mueve el archivo a `meetings/{id}/source.{ext}`, encola la primera etapa y responde `201`.

### Etapas

La reunión guarda en `stage` el paso en curso o el que falló. Cada paso es un trabajo de la cola que lee lo que dejó el anterior, hace lo suyo y, en una sola transacción, guarda su resultado y avanza `stage` al paso siguiente. Así un reinicio en medio de un paso solo repite ese paso, y lo que ya se guardó no se vuelve a calcular.

| Etapa pública | Paso (`stage`) | Carril | Hace | Guarda |
|---|---|---|---|---|
| `prepare` | `prepare` | media | Normaliza, póster, forma de onda y audio de 16 kHz | Dimensiones, `has_video`, `has_audio`, `waveform` y los archivos |
| `diarize` | `diarize` | media | Separa hablantes con sherpa-onnx | Los turnos de voz en `meeting.speech_turns` y `has_speech` |
| `transcribe` | `transcribe` | media | whisper.cpp, palabras con tiempo y armado de fragmentos | `speaker` y `transcript_segment` |
| `scenes` | `detect_scenes` | media | Mide los cambios de pantalla y elige las escenas | `scene` y sus cuadros |
| `scenes` | `describe_scenes` | ai | Claude describe cada escena | `scene.description` y `scene.visible_text` |
| `notes` | `write_notes` | ai | Claude redacta las notas y sugiere nombres | Resumen, capítulos, decisiones, tareas y sugerencias |
| `notes` | `follow_up` | ai | Claude busca menciones de tareas abiertas de reuniones anteriores | `follow_up`; la reunión pasa a `ready` |

- **Pasos que no aplican:** sin audio se saltan `diarize`, `transcribe` y `notes` y `has_speech` queda en `false`. Si `diarize` no encuentra voz, también se saltan `transcribe` y `notes`. Sin video se salta `scenes`. La API informa cada etapa pública como `skipped`.
- **Separar antes de transcribir:** los turnos de voz de `diarize` sirven de detector de voz para `transcribe`. whisper inventa texto en el silencio y en el ruido (en la prueba, «you» sobre un minuto de silencio y «ᴍᴍᴍ» sobre ruido marrón), y pyannote no encontró voz en ninguno de los dos. Por eso las palabras fuera de un turno de voz se descartan y una grabación sin turnos queda sin voz sin pasar por whisper.
- **Lo que ya sirve se muestra:** el video desde que termina `prepare` y la transcripción, ya con sus hablantes, desde que termina `transcribe`.
- **Fallo:** si un paso falla, la reunión pasa a `failed` con el paso y el motivo en español. «Reintentar» la vuelve a `processing` en ese mismo paso. Una IA que falla en `write_notes` o `follow_up` deja la reunión fallida en `notes`, pero el video, la transcripción y las escenas siguen visibles.
- **Reanudación:** al arrancar, la API encola el paso de cada reunión en `processing` y cada clip en `processing`, y borra lo que haya quedado en `uploads/`.
- **Regenerar las notas:** vuelve la reunión a `processing` en `write_notes`.
- **Borrar mientras procesa:** el paso en curso nota que la reunión ya no existe al guardar, no guarda nada y borra lo que haya escrito en su carpeta.

### Preparar

1. **Normalizar** a `media.mp4`:
   - Con video: H.264 `yuv420p` de hasta 1080 de alto y 30 cuadros por segundo constantes, con audio AAC de 128 kb/s y el índice al inicio para reproducir mientras descarga. Si el original ya es H.264 `yuv420p`, de hasta 1080 de alto, constante y de hasta 30 cuadros por segundo, el video se copia sin recodificar. La rotación del celular se aplica, así que `width` y `height` son los que se ven.
   - Solo audio: AAC de 128 kb/s en MP4.
   - Probado con WebM VP8 y VP9 con Opus (también sin duración en el contenedor), WebM de solo audio, MP4 fragmentado con H.264 y AAC como el de Safari, y MP4 de solo audio: todos salen en MP4 reproducible con la duración correcta.
2. **Póster** (solo video): un cuadro de 640 px de ancho al 10 % de la duración.
3. **Forma de onda:** 1000 picos normalizados entre 0 y 1; plana sin audio.
4. **Audio para el análisis:** WAV mono de 16 kHz en `audio.wav`, que usan `diarize` y `transcribe` y se borra cuando la reunión queda lista.
5. Se borra el original.

### Separar hablantes

sherpa-onnx corre dentro de la API por sus bindings de Go (`github.com/k2-fsa/sherpa-onnx-go`, cgo). Usa dos modelos ONNX y un agrupamiento por umbral, sin fijar la cantidad de hablantes:

| Pieza | Modelo | Licencia |
|---|---|---|
| Segmentación (dónde hay voz y cuántas voces hay en cada ventana) | [pyannote segmentation 3.0](https://github.com/k2-fsa/sherpa-onnx/releases/download/speaker-segmentation-models/sherpa-onnx-pyannote-segmentation-3-0.tar.bz2), `model.onnx` de 5,9 MB | MIT (CNRS) |
| Huellas de voz | [CAM++ de 3D-Speaker, `zh_en` avanzado](https://github.com/k2-fsa/sherpa-onnx/releases/download/speaker-recongition-models/3dspeaker_speech_campplus_sv_zh_en_16k-common_advanced.onnx), 28 MB | Apache 2.0 |

El resultado son turnos `(inicio, fin, grupo)`; se guardan en `meeting.speech_turns` para el paso siguiente. `has_speech` es `true` si hay al menos un turno.

### Transcribir

1. **whisper.cpp:** `whisper-cli` con el modelo `ggml-small-q5_1.bin`, idioma automático, salida JSON completa (`-ojf`), tiempos por token con DTW (`-dtw small`, que exige `-nfa` porque DTW no funciona con flash attention) y tantos hilos como núcleos.
2. **Palabras:** cada token que empieza con espacio abre una palabra; los demás (sílabas y puntuación) se pegan a la anterior. Los tokens especiales (`[_BEG_]`, `[_TT_…]`) y los marcados como no voz (`[Música]`, `(risas)`, `♪`) se descartan. El inicio de la palabra es el `t_dtw` de su primer token menos 150 ms; su fin, el inicio de la palabra siguiente, con un tope de 1,5 s.
3. **Filtro de voz:** se descarta la palabra cuyo centro no cae dentro de un turno de voz (con 300 ms de margen).
4. **Hablante:** cada palabra va al turno con el que más se solapa, o al más cercano dentro del margen. Los grupos se numeran por orden de aparición: «Hablante 1», «Hablante 2»... Un grupo que se queda sin palabras no crea hablante.
5. **Fragmentos:** palabras seguidas del mismo hablante. Uno nuevo empieza cuando cambia el hablante, cuando hay una pausa de 2 s o más, cuando el fragmento ya dura 20 s y la palabra anterior cierra una oración, o al llegar a 40 s.
6. Si no queda ninguna palabra, `has_speech` pasa a `false` y se salta `notes`.

**Por qué DTW y el ajuste de 150 ms** (medido sobre voz sintética en español, con el inicio real de cada frase calculado de las muestras):

| Tiempo de la palabra | Error al inicio de 13 frases | Error en 10 palabras sueltas |
|---|---|---|
| `offsets.from` del token (sin DTW) | de −1164 a 0 ms; 9 de 13 pasan de 300 ms | de −7 a +672 ms |
| `t_dtw` del token | de −38 a +288 ms, mediana +173 ms | de +120 a +307 ms |
| `t_dtw` − 150 ms | de −188 a +138 ms | de −30 a +157 ms |

Sin DTW, la primera palabra de cada fragmento hereda el inicio del fragmento, que incluye el silencio previo. DTW cuesta 7 % más de tiempo (113 s contra 106 s para 10 minutos) y deja la palabra resaltada dentro de los 300 ms que pide el [DoD](dod.md).

### Escenas

1. **Medir cambios:** ffmpeg decodifica `media.mp4` a 2 cuadros por segundo y 480 px de ancho y calcula el puntaje de escena de cada cuadro contra el anterior (`select='gte(scene,0)',metadata=print`). El dominio recibe la serie `(tiempo, puntaje)`.
2. **Elegir:** un cuadro con puntaje de 0,01 o más es un cambio. La primera escena empieza en 0. Un cambio a 10 s o más del inicio de la escena actual abre una escena nueva; uno más cercano no abre escena, pero mueve el cuadro de la escena actual a ese momento, así la miniatura muestra cómo quedó la pantalla. El cuadro se toma 500 ms después del cambio, para saltar la transición. Si quedan más de 120 escenas, se conservan la primera y las 119 de mayor puntaje.
3. **Cuadros:** uno de hasta 1280 px de ancho para Claude y la vista de la escena, y otro de 320 px para las tiras y las listas.
4. **Describir:** las escenas sin descripción van a Claude en lotes de 8, uno tras otro; cada lote se guarda al volver, así un reintento sigue con las que faltan.

Puntajes medidos sobre un video de diapositivas de 1080p con un cursor que se mueve todo el tiempo: cambio de diapositiva, 0,15; misma diapositiva con solo el renglón de abajo cambiado, 0,0125; cambio a 3 s del anterior, 0,04; el cursor, menos de 0,003. En un video de cámara sintético con una persona que se mueve y ruido de sensor, el percentil 95 fue 0,0004. Las escenas resultantes fueron 0, 15, 30 (con el cuadro de la diapositiva que quedó en 33) y 50 s.

### Clips

- **Rango:** del inicio de una palabra al fin de otra, de 5 s a 3 min. Se guarda en `start_ms` y `end_ms`.
- **Subtítulos:** un archivo ASS con las palabras del rango en renglones de hasta 32 caracteres que cortan en el fin de cada oración, con los tiempos relativos al inicio del clip. Letra DejaVu Sans en negrita, blanca sobre un recuadro negro, del 5,5 % del lado menor del video, abajo y centrada; libass parte los renglones largos, así que un video vertical queda en dos renglones sin salirse del cuadro.
- **Render:** `ffmpeg -ss inicio -to fin -i media.mp4 -vf ass=…` a H.264 y AAC con el índice al inicio, manteniendo el ancho y el alto de la grabación. Una reunión de solo audio se renderiza a 1280×720 sobre el color Papel de la web con la forma de onda en el color Acento.
- **Carril:** `clips`, de a uno, aparte de `media`, para que un clip no espere a que termine de procesarse una reunión de una hora.
- **Probado** con un video horizontal de 1920×1080, uno vertical de 1080×1920 y uno de solo audio, en la imagen Docker de linux/arm64.

### Tiempos medidos

En la imagen Docker linux/arm64 con 6 núcleos (OrbStack en un Apple M5 Pro):

| Paso | 10 minutos de audio con dos voces | 62 minutos |
|---|---|---|
| Separar hablantes | 37 s (2 hablantes y 117 turnos, los correctos) | 5 min 5 s (2 hablantes y 702 turnos, los correctos), con 668 MB de memoria pico |
| Transcribir con DTW | 113 s | unos 11 min, estimado: whisper crece en línea con la duración |
| Medir escenas | menos de 1 s por minuto de video 1080p | |

Sumando la normalización, las escenas y las llamadas a Claude, una reunión de 10 minutos queda lista en unos 5 minutos y una de una hora en unos 25 a 30; el video y la transcripción se ven antes.

La imagen linux/amd64 también compila y separa bien (68,8 s de audio en 6,9 s bajo emulación); sus tiempos reales dependen de la máquina donde se presente.

## IA

Todas las llamadas usan Claude Opus 5.5 con pensamiento adaptativo y `fallbacks: "default"` (beta `server-side-fallback-2026-07-01`): si Claude rechaza un pedido por sus políticas, la API lo reintenta con el modelo de respaldo. Las llamadas estructuradas usan `output_config.format` con un esquema JSON; como esos esquemas no admiten `minLength`, `maxLength`, `minimum` ni límites de arreglos, los tamaños los valida el dominio después.

| Llamada | Cuándo | Entrada | Salida | Esfuerzo |
|---|---|---|---|---|
| Describir escenas | `describe_scenes`, por lote de 8 | Título de la reunión y, por escena, su id, su momento, lo que se dice entre 10 s antes y 30 s después, y su cuadro en JPEG | `scenes: [{scene_id, description, visible_text}]` | medio |
| Redactar notas | `write_notes` | El resumen de la reunión (abajo) y, al regenerar, las tareas ya hechas para no repetirlas y los nombres descartados por hablante | `summary`, `chapters`, `decisions`, `tasks`, `speaker_suggestions`, `suggested_questions` | medio |
| Seguimiento | `follow_up`, si hay tareas abiertas en reuniones anteriores | El resumen de la reunión y hasta 100 tareas abiertas de reuniones de la misma cuenta con fecha anterior, las más recientes, cada una con id, texto, responsable, reunión y fecha | `follow_ups: [{task_id, status, quote, segment_id}]` | medio |
| Preguntar | Cada pregunta | El contexto de la reunión o de la biblioteca y la conversación | Texto en streaming con citas | bajo |

### El resumen de una reunión para Claude

Un texto armado por `outbound/anthropic` a partir de los datos actuales:

```
# Reunión
Título: Revisión trimestral
Fecha: lunes 7 de diciembre de 2026
Duración: 10:12

# Hablantes
- {{speaker:21}}: Lucía
- {{speaker:22}}: Hablante 2

# Escenas
[e31 · 00:15] Diapositiva de resultados... Texto visible: Ventas +12 por ciento / ...

# Transcripción
[s303 · 00:13] {{speaker:21}}: Sí. Como ven en pantalla, las ventas crecieron un 12 %...
```

- Cada fragmento y cada escena lleva su id (`s303`, `e31`), y la IA responde con esos ids, nunca con tiempos: el tiempo lo pone la API desde el fragmento o la escena.
- Los hablantes van como marcadores `{{speaker:ID}}`. La IA los escribe también en lo que redacta, y la API los cambia por el nombre actual cada vez que lee. Así renombrar a un hablante cambia de inmediato las notas y las tareas, sin regenerarlas.
- La fecha va con el día de la semana para que la IA pueda ubicar «el viernes» en `due_on`.

### Validación y respaldo

La salida se valida en dos capas:

1. **Forma** (`outbound/anthropic`): el JSON se decodifica con campos estrictos. Si no cumple el esquema, si la respuesta se cortó por `max_tokens` o si Claude la rechazó, es un fallo y el paso queda fallido para reintentar.
2. **Reglas** (`domain`):
   - **Tamaños:** resumen de 1 a 1500 caracteres; hasta 20 capítulos con título de hasta 80 y resumen de hasta 300; hasta 30 decisiones de hasta 300; hasta 30 tareas de hasta 200, responsable con nombre de hasta 60 y `due_text` de hasta 60; nombres sugeridos de hasta 60; tres preguntas sugeridas de hasta 120; descripción de una escena de hasta 600 y texto visible de hasta 4000. Fuera de esto, la respuesta entera es un fallo.
   - **Respaldo:** cada capítulo apunta a un fragmento que existe; cada decisión y cada tarea, a un fragmento o a una escena que existen; cada sugerencia, a un hablante y un fragmento que existen; cada seguimiento, a una tarea de la lista enviada y a un fragmento de esta reunión, y su cita, normalizada sin tildes ni mayúsculas, tiene que estar dentro del texto de ese fragmento. Lo que no cumple se descarta antes de guardar y queda en el log como advertencia.
   - **Marcadores:** un `{{speaker:ID}}` que no es de la reunión descarta su elemento; en el resumen, es un fallo.
   - **Capítulos:** se ordenan por el inicio de su fragmento y, si dos empiezan en el mismo, queda el primero. La miniatura es la escena que eligió la IA o, si no eligió, la que estaba en pantalla al inicio del capítulo.
   - **Sugerencias:** un nombre que el usuario ya descartó para ese hablante no se vuelve a sugerir. Nunca se aplican solas.
   - **Seguimiento:** uno por tarea y por reunión; nunca cambia el estado de la tarea.
3. **Regenerar:** en una transacción reemplaza el resumen, los capítulos, las decisiones, las tareas abiertas, las sugerencias pendientes y las preguntas sugeridas; las tareas hechas se conservan.

Prueba real con la API (68 s de diálogo y dos diapositivas): la descripción leyó «Ventas +12 por ciento / Region norte por debajo de la meta» de la diapositiva; las notas citaron la escena en el capítulo de resultados, dieron 3 decisiones y 4 tareas con su fragmento, ubicaron «para el viernes» en `2026-12-11` desde el lunes 7, y sugirieron los dos nombres con el fragmento donde cada persona se presentó.

### Preguntar

- **Desde una reunión:** el contexto es el resumen de la reunión de arriba más sus notas (resumen, decisiones y tareas con su estado). Va en el mensaje de sistema con `cache_control`, así las preguntas siguientes leen el contexto de la caché.
- **Desde la biblioteca:** el contexto tiene dos partes:
  1. **Catálogo** (con `cache_control`): las 100 reuniones listas más recientes, cada una con su etiqueta, fecha, duración, hablantes, resumen, decisiones y tareas con su estado y responsable. Responde las preguntas de conjunto («¿qué quedó pendiente con Martín?»).
  2. **Pasajes** (en el último mensaje del usuario, fuera de la caché): búsqueda de texto completo de PostgreSQL con la configuración `spanish_unaccent` sobre fragmentos y escenas de la cuenta, con los lexemas de las dos últimas preguntas unidos con O, ordenada por `ts_rank_cd`. Entran los 30 primeros resultados, cada fragmento con el anterior y el siguiente, agrupados por reunión y en orden. Responde las preguntas de detalle («¿qué cifra de ventas se mostró?»), incluido lo que solo estuvo en pantalla.
- **Etiquetas:** cada reunión del contexto se nombra por su título; si dos títulos se repiten, se agrega la fecha («Revisión semanal (07/12)»). La API guarda qué etiqueta es qué reunión.
- **Reglas del mensaje de sistema:** responde en español, breve; cita cada momento exactamente como `[Etiqueta · mm:ss]`; usa solo el contexto y, si no está, lo dice sin inventar; solo consulta: si le piden un cambio, explica que no puede y dónde se hace (las tareas se marcan en Pendientes, los hablantes y el texto se corrigen en la reunión); si la pregunta no tiene que ver con las reuniones, declina en una oración.
- **Citas:** la API lee el streaming y retiene el texto desde un `[` hasta su `]` (o hasta 200 caracteres). Si es una cita de una etiqueta del contexto y un momento dentro de su duración, envía primero un evento `citation` con la reunión, el momento y la escena que estaba en pantalla, y luego el texto. Si no lo es, la quita del texto y lo deja en el log como advertencia.

## Búsqueda

Dos búsquedas distintas, cada una con su índice:

| | Biblioteca (`GET /search`) | Contexto de Preguntar |
|---|---|---|
| Qué pide el producto | Subcadena de 2 letras o más, sin mayúsculas ni tildes ([CA2.3](criterios.md)) | Pasajes relevantes para una pregunta en lenguaje natural |
| Cómo | `folded LIKE '%' || fold(q) || '%'`, con `%`, `_` y `\` escapados | `search @@` la unión con O de los lexemas de la pregunta, ordenado por `ts_rank_cd` |
| Columna | `folded`, generada: `fold(text)` | `search`, generada: `to_tsvector('spanish_unaccent', text)` |
| Índice | GIN con `gin_trgm_ops` (sirve desde 3 letras; con 2, recorre los fragmentos de la cuenta) | GIN |

- `fold(text)` es una función SQL `IMMUTABLE` que hace `lower(unaccent(...))`; tiene que ser inmutable para poder usarse en una columna generada.
- `spanish_unaccent` copia la configuración `spanish` y aplica `unaccent` antes de `spanish_stem`: «campaña» y «campana» dan el mismo lexema `campan`.
- Las posiciones de `highlights` las calcula el dominio en Go con el mismo plegado (minúsculas y sin marcas diacríticas), en unidades UTF-16 para la web.
- Corregir un fragmento actualiza sus dos columnas en la misma sentencia, así la corrección se encuentra de inmediato en la reunión y en la biblioteca ([CA8.2](criterios.md)).

Probado en PostgreSQL 17.12: «CAMPANA» encuentra «campaña», «Diseñ» encuentra «diseño», «region» encuentra «región», y la pregunta «¿Qué cifra de venta se mostró en la campana?» trae los fragmentos de las ventas y de la campaña.

## Datos

Esquema en PostgreSQL, con las mismas convenciones en todas las tablas:

- Nombres en singular y en inglés; claves `BIGINT GENERATED ALWAYS AS IDENTITY`.
- Fechas en `TIMESTAMPTZ`, con `created_at` y `updated_at` donde la fila cambia.
- La base solo impone la estructura: claves foráneas, `NOT NULL` y unicidad. Los rangos y los estados válidos los decide el dominio, no un `CHECK`.
- Cada clave foránea tiene su índice.
- Lo que pertenece a una reunión se borra en cascada con ella (`ON DELETE CASCADE`); sus archivos los borra el caso de uso después de confirmar la transacción.
- Migraciones en `api/migrations/` con fecha en el nombre; la API las aplica al arrancar. La primera crea las extensiones `unaccent` y `pg_trgm`, la función `fold` y la configuración `spanish_unaccent`.

```
account ─┬─< session
         └─< meeting ─┬─< speaker ─< speaker_suggestion >─┐
                      ├─< transcript_segment >────────────┤ (speaker)
                      ├─< scene
                      ├─< chapter      (segment, scene)
                      ├─< decision     (segment, scene)
                      ├─< task ─< follow_up >─ meeting (donde se mencionó)
                      └─< clip
```

| Tabla | Columnas |
|---|---|
| `account` | `id`, `name`, `email` (único sin distinguir mayúsculas), `password_hash`, `created_at`, `updated_at` |
| `session` | `token_hash` (clave), `account_id`, `created_at`, `expires_at`, `revoked_at` |
| `meeting` | `id`, `account_id`, `title`, `source` (`upload`, `screen`, `camera`), `recorded_at`, `status` (`processing`, `ready`, `failed`), `stage` (el paso, o nulo si está lista), `failure`, `duration_ms`, `has_video`, `has_audio`, `has_speech` (nulo hasta saberlo), `width`, `height`, `waveform` (JSONB), `speech_turns` (JSONB, turnos de `diarize`), `summary`, `suggested_questions` (JSONB), `notes_generated_at`, `transcript_edited_at`, `share_token` (único), `created_at`, `updated_at` |
| `speaker` | `id`, `meeting_id`, `number` (único por reunión), `name`, `created_at`, `updated_at` |
| `speaker_suggestion` | `id`, `speaker_id`, `segment_id`, `name`, `status` (`pending`, `dismissed`), `created_at` |
| `transcript_segment` | `id`, `meeting_id`, `speaker_id`, `start_ms`, `end_ms`, `text`, `words` (JSONB: `[{text, start_ms, end_ms}]`), `edited_at`, `folded` (generada), `search` (generada) |
| `scene` | `id`, `meeting_id`, `start_ms`, `frame_ms`, `change_score`, `description`, `visible_text`, `described_at`, `folded` y `search` (generadas, de la descripción y el texto visible) |
| `chapter` | `id`, `meeting_id`, `position`, `title`, `summary`, `segment_id`, `scene_id` |
| `decision` | `id`, `meeting_id`, `text`, `segment_id`, `scene_id`, `created_at` |
| `task` | `id`, `meeting_id`, `text`, `owner_speaker_id`, `owner_name`, `due_on` (DATE), `due_text`, `segment_id`, `scene_id`, `done_at`, `created_at`, `updated_at` |
| `follow_up` | `id`, `task_id`, `meeting_id` (la reunión que la mencionó), `segment_id`, `status` (`progressed`, `done`, `blocked`), `quote`, `created_at`; único por tarea y reunión |
| `clip` | `id`, `meeting_id`, `title`, `start_ms`, `end_ms`, `status` (`processing`, `ready`, `failed`), `failure`, `share_token` (único), `created_at`, `ready_at` |

Índices además de los de cada clave foránea:

| Índice | Para qué |
|---|---|
| `meeting (account_id, recorded_at DESC, id DESC)` | La biblioteca y su paginación |
| `meeting (status) WHERE status = 'processing'` y lo mismo en `clip` | Reencolar al arrancar |
| `task (meeting_id) WHERE done_at IS NULL` | Pendientes y el seguimiento |
| `transcript_segment (meeting_id, start_ms)` y `scene (meeting_id, start_ms)` | La transcripción y las escenas en orden |
| GIN `folded gin_trgm_ops` y GIN `search` en `transcript_segment` y `scene` | Las dos búsquedas |

Detalles:

- **Nombre de un hablante:** `name` o, si es nulo, «Hablante N». Lo calcula el dominio y la API lo manda ya resuelto (`label`).
- **Responsable de una tarea:** `owner_speaker_id` si es un hablante de la reunión, `owner_name` si es otra persona nombrada, o ninguno. Su clave para agrupar entre reuniones es `name:` más el nombre plegado si tiene nombre, `speaker:` más el id si es un hablante sin nombre, y no tiene clave si no hay responsable.
- **Momento de un capítulo, una decisión o una tarea:** el inicio de su fragmento o, si solo tiene escena, el de su escena. No se guarda aparte.
- **Notas desactualizadas:** `transcript_edited_at` posterior a `notes_generated_at`.
- **Estado de una tarea:** abierta si `done_at` es nulo. Solo el usuario lo cambia.
- **Corregir un fragmento:** las palabras que no cambian conservan su tiempo; las nuevas reparten, en proporción a su largo, el tramo que dejaron las que reemplazan. Lo calcula el dominio con una alineación por palabras.

## Archivos

Viven en el volumen montado en `MEDIA_DIR`:

```
uploads/{aleatorio}.partial         la subida mientras llega, antes de existir la reunión
meetings/{id}/source.{ext}          el original, hasta que termina prepare
meetings/{id}/media.mp4             el normalizado, el que se reproduce
meetings/{id}/poster.jpg            solo con video
meetings/{id}/audio.wav             16 kHz mono, hasta que la reunión queda lista
meetings/{id}/scenes/{sceneId}.jpg       hasta 1280 px de ancho
meetings/{id}/scenes/{sceneId}-thumb.jpg 320 px de ancho
meetings/{id}/clips/{clipId}.mp4
```

Todo se escribe primero con el sufijo `.partial` y se renombra al terminar. Borrar una reunión borra su carpeta. La API sirve los videos con soporte de rangos para poder saltar a cualquier punto.

Los modelos viven en la imagen, en `/models`: `ggml-small-q5_1.bin` (whisper), `pyannote-segmentation-3.0.onnx` y `campplus-zh-en.onnx` (sherpa-onnx). Sus rutas llegan por el entorno, como cualquier ruta de infraestructura.

## Límites

### Del producto

Son las reglas de [producto.md](producto.md) y [criterios.md](criterios.md). Viven en `domain` y la API las expone en `GET /limits` cuando la web las necesita antes de enviar:

| Límite | Valor |
|---|---|
| Formatos de grabación | MP4, MOV, WebM, MP3, M4A y WAV |
| Tamaño de una grabación | 2 GB (2 147 483 648 bytes) |
| Duración de una grabación | 60 minutos |
| Separación mínima entre escenas | 10 segundos |
| Duración de un clip | de 5 segundos a 3 minutos |
| Nombre de un hablante | de 1 a 60 caracteres |
| Búsqueda en la biblioteca | de 2 a 100 caracteres |

### Técnicos

Son constantes con nombre en la capa que las usa, no variables de entorno. Los parámetros de los algoritmos puros (escenas, fragmentos, palabras, validación de la IA) viven en `domain` junto a su algoritmo; los demás, en su adaptador.

| Límite | Valor | Dónde |
|---|---|---|
| Sesión | 30 días | `platform/session` |
| Intentos de acceso | 5 fallidos por correo e IP bloquean 15 minutos | `platform/ratelimit` |
| Pedidos públicos | 10 por minuto por IP | `inbound/rest` |
| Pedidos del usuario | 600 por minuto por usuario | `inbound/rest` |
| Pedidos del invitado | 600 por minuto por IP | `inbound/rest` |
| Subidas | 20 por hora por usuario; 30 minutos para terminar cada una | `inbound/rest` |
| Clips | 30 por hora por usuario | `inbound/rest` |
| Preguntas | 10 por minuto por usuario; conversación de hasta 40 mensajes de 2000 caracteres | `inbound/rest` |
| Título de una reunión o un clip | de 1 a 120 caracteres | `domain` |
| Texto de un fragmento | de 1 a 2000 caracteres | `domain` |
| Video normalizado | hasta 1080 de alto y 30 cuadros por segundo; H.264 `veryfast` CRF 20; AAC 128 kb/s | `outbound/ffmpeg` |
| Póster | 640 px de ancho al 10 % de la duración | `outbound/ffmpeg` |
| Forma de onda | 1000 picos | `domain` |
| Muestreo de escenas | 2 cuadros por segundo a 480 px de ancho | `outbound/ffmpeg` |
| Umbral de cambio de escena | 0,01 | `domain` |
| Cuadro después del cambio | 500 ms | `domain` |
| Escenas por reunión | 120 | `domain` |
| Cuadros de una escena | 1280 px y 320 px de ancho | `outbound/ffmpeg` |
| Separación de hablantes | umbral de agrupamiento 0,7; turnos de 0,3 s como mínimo; pausas menores a 0,5 s se unen | `outbound/sherpa` |
| Adelanto de las palabras | 150 ms sobre `t_dtw`; 1,5 s de largo máximo | `outbound/whisper` |
| Margen del filtro de voz | 300 ms | `domain` |
| Fragmentos | corte por pausa de 2 s, por oración desde 20 s, forzado a 40 s | `domain` |
| Lote de escenas para Claude | 8 escenas; contexto de 10 s antes y 30 s después | `application` |
| Tareas abiertas en el seguimiento | 100 | `application` |
| Catálogo de Preguntar | 100 reuniones | `application` |
| Pasajes de Preguntar | 30 resultados, con un fragmento antes y otro después | `application` |
| Llamadas a Claude | describir y seguimiento: 8000 tokens de salida y 3 min; notas: 32 000 tokens en streaming y 6 min; Preguntar: 8000 tokens y 3 min; 2 reintentos del SDK | `outbound/anthropic` |
| Renglón de subtítulos de un clip | 32 caracteres; letra del 5,5 % del lado menor | `outbound/ffmpeg` |
| Clip de solo audio | 1280×720 | `outbound/ffmpeg` |
| Página de la biblioteca y de la búsqueda | 30 | `inbound/rest` |
| Tareas hechas en Pendientes | las 100 más recientes | `application` |
| Consultas mientras procesa | cada 2 segundos | web |

## Qué cambia respecto del código actual

El código de la app de revisión de videos es la base: se conserva su forma y se reemplaza su negocio.

| Se reusa | Cambio |
|---|---|
| `platform/` entero (`httpx`, `server`, `session`, `database`, `failure`, `config`, `trace`, `recovery`, `ratelimit`, `jobs`) | `jobs` suma el carril `clips`; `session` dura 30 días y guarda `account_id`; `config` lee las rutas de los modelos de sherpa-onnx |
| `outbound/bcrypt`, `outbound/filesystem` | El almacén pasa a carpetas por reunión, con `uploads/` y las rutas de escenas y clips |
| `outbound/ffmpeg` (leer, normalizar, póster, forma de onda, audio, cuadros, `produce`) | Formatos nuevos, duración por paquetes, tope de 30 cuadros por segundo, solo audio, puntajes de escena y render de clips con ASS |
| `outbound/whisper` | Salida `-ojf` con DTW, palabras desde tokens y limpieza de tokens especiales |
| `outbound/anthropic` (`client.go`: llamada estructurada, `checkStop`, imágenes; el streaming de `assistant.go`) | Llamadas nuevas: escenas, notas (en streaming acumulado), seguimiento y Preguntar con citas |
| `inbound/rest`: `auth`, `health`, `failure`, `mapping`, el `eventStream` de SSE, `contract_test.go` y su arnés | Registro de cuenta, rutas nuevas y el evento `citation` |
| `outbound/postgres`: `session`, la base de los repositorios y sus pruebas | `editor` pasa a `account` |
| `testsupport` (reloj, hash, transacciones, cola, PostgreSQL, fallas) | Fakes de los puertos nuevos |
| `cmd/api`, `internal/app`, el `Makefile` con la cobertura por capa, el `Dockerfile` | Ver abajo |

Se borra: en `domain`, `project`, `version`, `comment`, `task`, `verification`, `assistant` y `editor`; en `application`, `project`, `version`, `comment`, `task`, `verification`, `assistant`, `lookup` y `editor`; en `inbound/rest`, `project`, `version`, `comment`, `task`, `access` (se reescribe) y `review_test`; en `outbound/postgres`, `project`, `version`, `comment`, `task`, `verification` y `transcript`; en `outbound/anthropic`, `tasks`, `verify` y `digest`; las nueve migraciones (la base nueva empieza de cero) y el comando `create-editor`, que reemplaza el registro.

Cambios de infraestructura:

- **`api/Dockerfile`:** la etapa de Go compila con `CGO_ENABLED=1` en la plataforma de destino (ya no cruza desde `$BUILDPLATFORM`) y copia `libsherpa-onnx-c-api.so` y `libonnxruntime.so` del módulo `sherpa-onnx-go-linux` a `/usr/local/lib` con `ldconfig`. La etapa de modelos descarga y verifica con SHA-256 los dos modelos de sherpa-onnx además del de whisper. Probado en linux/arm64 (3 min 48 s la primera vez) y linux/amd64 (5 min 30 s bajo emulación).
- **`compose.yaml`:** la API recibe `DIARIZATION_SEGMENTATION_MODEL` y `DIARIZATION_EMBEDDING_MODEL` junto a `WHISPER_MODEL`.
- **`infra/caddy/Caddyfile`:** `Permissions-Policy` pasa a `camera=(self), microphone=(self), display-capture=(self), geolocation=()`, porque hoy bloquea la grabación; `media-src` suma `blob:` para revisar lo grabado; y `encode zstd gzip` comprime el JSON (la transcripción de una hora con sus palabras pesa unos 400 KB).
