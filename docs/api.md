# Framenotes · API

Cómo está hecha la API por dentro: capas, convenciones, rutas, errores, logs y pruebas. El sistema completo, el procesamiento, la IA, el esquema y los límites están en [arquitectura.md](arquitectura.md); los pedidos y respuestas, con sus ejemplos, en [`../contract/http.yaml`](../contract/http.yaml).

## Estructura

Arquitectura hexagonal (puertos y adaptadores), por capas:

```
api/
├── cmd/api/                       el único ejecutable: lee la configuración, abre la base y arranca la API armada en internal/app
├── migrations/                    SQL con fecha en el nombre; la API las aplica al arrancar
└── internal/
    ├── app/                       el armado: crea repositorios, adaptadores, casos de uso y trabajos, y los conecta; su prueba es la de punta a punta
    ├── domain/                    un solo paquete, un archivo por entidad: tipos, constantes, errores, reglas y algoritmos puros
    │   └── ports/                 puertos de salida, un archivo por tema
    ├── application/<caso>/        casos de uso; dependen solo de domain y ports
    ├── infrastructure/
    │   ├── inbound/rest/          handlers HTTP, rutas, acceso, DTOs y el streaming de Preguntar, un archivo por recurso
    │   ├── outbound/postgres/     repositorios con SQL puro, un archivo por entidad, y la búsqueda
    │   ├── outbound/filesystem/   subidas, grabaciones, pósters, cuadros y clips en MEDIA_DIR
    │   ├── outbound/ffmpeg/       leer, medir, normalizar, póster, forma de onda, audio, puntajes de escena, cuadros y clips
    │   ├── outbound/sherpa/       separación de hablantes con sherpa-onnx (cgo)
    │   ├── outbound/whisper/      transcripción con whisper-cli
    │   ├── outbound/anthropic/    escenas, notas, seguimiento y Preguntar con Claude
    │   └── outbound/bcrypt/       hash de contraseñas
    ├── platform/                  infraestructura sin negocio: httpx, server, session, database, failure, config, trace, recovery, ratelimit, jobs
    └── testsupport/               fakes de los puertos y ayudas de las pruebas
```

Archivos del dominio:

| Archivo | Qué tiene |
|---|---|
| `account.go` | Cuenta, correo, contraseña y sus errores |
| `meeting.go` | Reunión, estados, pasos y etapas públicas, `can`, título, límites de la grabación y formatos |
| `media.go` | Lo que lee ffprobe y su validación |
| `speaker.go` | Hablante, su etiqueta, sugerencias y sus reglas |
| `transcript.go` | Palabra, turno de voz, fragmento; filtro de voz, asignación de hablantes, armado de fragmentos y realineación al corregir |
| `scene.go` | Escena y la elección de escenas desde los puntajes |
| `notes.go` | Resumen, capítulo, decisión, tarea, responsable, sugerencias y la validación de lo que redacta la IA |
| `followup.go` | Seguimiento y su validación (tarea enviada, fragmento existente, cita dentro del fragmento) |
| `clip.go` | Clip, su rango en palabras y sus límites |
| `share.go` | Token de un link y sus reglas |
| `search.go` | Plegado sin tildes, posiciones de las coincidencias en UTF-16 y extractos |
| `ask.go` | Conversación, etiquetas de las reuniones y lectura de las citas `[Etiqueta · mm:ss]` |
| `markers.go` | Los marcadores `{{speaker:ID}}`: validarlos y cambiarlos por la etiqueta |
| `job.go` | Tipos de trabajo |
| `error.go`, `text.go` | `domain.Error` y la limpieza de textos |

Casos de uso (`application/`):

| Caso | Qué hace |
|---|---|
| `account` | Registrarse, entrar, salir y quién soy |
| `meeting` | Subir con la validación previa, listar, ver, renombrar, borrar, compartir, reintentar y los límites |
| `processing` | Los siete pasos y la reanudación al arrancar |
| `transcript` | Corregir un fragmento, reasignarlo, nombrar y crear hablantes, aceptar y descartar sugerencias |
| `notes` | Ver las notas y regenerarlas |
| `task` | Pendientes, sus filtros y marcar hecha o abierta |
| `search` | Buscar en la biblioteca |
| `ask` | Armar el contexto de una reunión o de la biblioteca y responder en streaming con citas validadas |
| `clip` | Crear, renderizar, listar, borrar y compartir clips |
| `shared` | Resolver un token de reunión o de clip y lo que el invitado puede leer |

Puertos (`domain/ports/`):

| Archivo | Puertos |
|---|---|
| `repository.go` | `AccountRepository`, `MeetingRepository`, `SpeakerRepository`, `SegmentRepository`, `SceneRepository`, `NotesRepository`, `TaskRepository`, `FollowUpRepository`, `ClipRepository`, `SearchRepository` |
| `transaction.go` | `Transactor` |
| `media.go` | `MediaStore`, `MediaProcessor`, `Diarizer`, `Transcriber` |
| `ai.go` | `SceneDescriber`, `NoteWriter`, `FollowUpFinder`, `Answerer` |
| `job.go` | `JobQueue` |
| `security.go` | `PasswordHasher`, `TokenGenerator` |

El binario sin argumentos arranca la API. Con `healthcheck` pide `/ready` y sale con 0 o 1; es el healthcheck del contenedor.

## Reglas

1. **Dependencias hacia adentro:** `infrastructure` → `application` → `domain`. `domain` no importa nada de `infrastructure` ni de `platform`; sus errores son `domain.Error` y `inbound/rest` los traduce a HTTP.
2. **Casos de uso puros:** no conocen HTTP, SQL, ffmpeg, sherpa-onnx ni Claude. Reciben y devuelven tipos del dominio y usan los puertos.
3. **Transacción en el contexto:** el caso de uso llama a `InTx` y los repositorios toman la conexión de ahí. Cada paso del procesamiento guarda su resultado y avanza `stage` en una sola transacción.
4. **Contratos en el borde:** los pedidos y respuestas HTTP tienen sus tipos en `inbound/rest`; los mensajes y esquemas de Claude, en `outbound/anthropic`. El dominio no lleva tags JSON.
5. **Dependencias de un caso de uso:** hasta tres, como parámetros; desde cuatro, en un struct `Dependencies`.
6. **Rutas en un solo lugar:** `inbound/rest/routes.go`. Cada ruta lleva uno de cuatro niveles de acceso:
   - `probe`: `/health` y `/ready`, con límite por IP.
   - `public`: registro, acceso y salida, con límite por IP.
   - `account`: sesión válida y límite por usuario. Las rutas bajo `/meetings/{id}` resuelven además la reunión **filtrando por la cuenta de la sesión** y dejan su id en el contexto; una reunión de otra cuenta es `meeting_not_found`.
   - `guest`: token de reunión o de clip válido en la ruta, con límite por IP; solo `GET`.

   Cada id hijo (fragmento, hablante, sugerencia, escena, clip, tarea) se busca siempre junto con su reunión y su cuenta en la misma consulta, nunca por id solo.
7. **Nombres en el dominio:**
   - Miembros de un conjunto cerrado: `<Tipo><Miembro>` (`MeetingStatusReady`, `StepDescribeScenes`, `FollowUpStatusBlocked`).
   - Errores: `Err<Entidad><Problema>` (`ErrMeetingProcessing`); los no exportados, `err<Problema>` en el archivo de su entidad.
   - Un archivo por entidad, con su tipo, sus constantes, sus errores y sus reglas; las pruebas, en `<entidad>_test.go`.
   - `Validate()` revisa sin cambiar; `Normalize()` revisa y devuelve el valor limpio; `Valid()` dice si un valor pertenece a su conjunto cerrado.
8. **Vocabulario de los repositorios:**
   - `Find(accountID, id)` y `FindForUpdate(accountID, id)` devuelven `Err<Entidad>NotFound` si no existe o es de otra cuenta; `Find<Algo>By<Campo>` busca por otro campo (`FindMeetingByShareToken`).
   - `List…` recibe un filtro tipado o nada.
   - `Create` devuelve la entidad creada; `Update` y `Delete` trabajan por id.
   - Un verbo del dominio solo cuando la operación no es CRUD: `Advance`, `MarkFailed`, `ReplaceNotes`, `ReplaceTranscript`, `MarkDone`.
9. **Repositorios que solo traducen filas:** SQL y el mapeo entre filas y tipos del dominio, incluida la traducción de una restricción (`ErrEmailTaken`) o de «ninguna fila» (`Err<Entidad>NotFound`). Cada operación es una sola sentencia, salvo los reemplazos (`ReplaceNotes`, `ReplaceTranscript`), que van dentro de la transacción del caso de uso. No validan ni deciden.
10. **Adaptadores que traducen y no deciden:**
    - Un handler convierte el pedido en tipos del dominio y responde `invalid_data` solo si no puede convertirlo; si el valor cabe o no lo dice el dominio.
    - `outbound/anthropic` valida la forma del JSON que devuelve Claude; si el contenido tiene respaldo y cabe en sus límites, lo dice el dominio.
    - `outbound/whisper` convierte tokens en palabras con su tiempo; qué palabras son voz y a qué hablante van lo decide el dominio.
    - `outbound/sherpa` devuelve los turnos de voz; `outbound/ffmpeg`, la serie de puntajes de escena. Qué es una escena lo decide el dominio.
11. **Permisos calculados por la API:** cada reunión devuelve `can` (`retry`, `regenerate_notes`, `edit_transcript`, `create_clip`) calculado por el dominio según su estado. La web nunca deduce un permiso. Los límites del producto que la web necesita antes de enviar salen de `GET /limits`.
12. **Configuración en un solo lugar:** se lee solo en `platform/config` y se inyecta desde `cmd/api` a través de `internal/app`. El entorno trae solo secretos, direcciones y rutas de infraestructura (incluidas las de los modelos), sin valores por defecto. Cada plazo o tamaño técnico es una constante con nombre: en el adaptador que lo usa o, si es un parámetro de un algoritmo puro del dominio (escenas, fragmentos, validación de la IA), junto a ese algoritmo. La tabla de límites está en [arquitectura.md](arquitectura.md#límites).
13. **Trabajos en segundo plano:** `platform/jobs` tiene tres carriles: `media`, de a uno (preparar, separar, transcribir y medir escenas usan toda la CPU); `ai`, de a cuatro (describir escenas, notas y seguimiento); y `clips`, de a uno. Los casos de uso piden trabajos con `ports.JobQueue` (`domain.Job`: tipo e id) y `internal/app` conecta cada tipo con su caso de uso. Al arrancar, `internal/app` encola el paso de cada reunión y de cada clip en `processing`.
14. **Sesión:** `platform/session` solo maneja la cookie, el token y la búsqueda de la identidad; las decisiones de acceso están en `rest/access.go`.
15. **Nombres resueltos al leer:** los textos de la IA se guardan con marcadores `{{speaker:ID}}` y los casos de uso los cambian por la etiqueta actual del hablante antes de devolverlos. La web nunca ve un marcador.

## Rutas

Caddy reenvía `/api/*` a la API sin el prefijo. `{m}` es `/meetings/{id}`; `{s}` es `/shared/meetings/{token}`.

| Método | Ruta | Acceso | Qué hace |
|---|---|---|---|
| GET | `/health` | probe | El proceso responde |
| GET | `/ready` | probe | Hace ping a PostgreSQL |
| POST | `/auth/signup` | public | Crea la cuenta y su sesión |
| POST | `/auth/login` | public | Inicia la sesión |
| POST | `/auth/logout` | public | Cierra la sesión |
| GET | `/auth/me` | account | La cuenta de la sesión |
| GET | `/limits` | account | Los límites de una grabación y de un clip |
| GET | `/meetings` | account | La biblioteca, paginada |
| POST | `/meetings` | account | Sube una grabación (`multipart/form-data`) y crea la reunión |
| GET | `{m}` | account | La reunión con sus etapas, su forma de onda y `can` |
| PATCH | `{m}` | account | Cambia el título |
| DELETE | `{m}` | account | Borra la reunión con todo lo suyo |
| POST | `{m}/retry` | account | Reintenta desde el paso que falló |
| GET | `{m}/media` | account | La grabación normalizada, con rangos |
| GET | `{m}/poster` | account | El póster |
| GET | `{m}/subtitles` | account | Subtítulos WebVTT |
| GET | `{m}/transcript` | account | Los fragmentos con sus palabras |
| PATCH | `{m}/segments/{segmentId}` | account | Corrige el texto o cambia el hablante de un fragmento |
| GET | `{m}/speakers` | account | Hablantes con sus sugerencias |
| POST | `{m}/speakers` | account | Agrega un hablante |
| PATCH | `{m}/speakers/{speakerId}` | account | Nombra a un hablante |
| POST | `{m}/speakers/{speakerId}/suggestions/{suggestionId}/accept` | account | Acepta una sugerencia |
| DELETE | `{m}/speakers/{speakerId}/suggestions/{suggestionId}` | account | Descarta una sugerencia |
| GET | `{m}/scenes` | account | Las escenas |
| GET | `{m}/scenes/{sceneId}/image` | account | El cuadro de una escena |
| GET | `{m}/scenes/{sceneId}/thumbnail` | account | La miniatura de una escena |
| GET | `{m}/notes` | account | Resumen, capítulos, decisiones y tareas |
| POST | `{m}/notes/regenerate` | account | Regenera las notas |
| PUT | `{m}/share` | account | Activa o desactiva el link de la reunión |
| POST | `{m}/ask` | account | Pregunta sobre la reunión; responde con Server-Sent Events |
| GET | `{m}/clips` | account | Los clips de la reunión |
| POST | `{m}/clips` | account | Crea un clip |
| GET | `{m}/clips/{clipId}` | account | Un clip con su estado |
| DELETE | `{m}/clips/{clipId}` | account | Borra un clip |
| GET | `{m}/clips/{clipId}/video` | account | El MP4 del clip, con rangos y descarga |
| PUT | `{m}/clips/{clipId}/share` | account | Activa o desactiva el link del clip |
| GET | `/tasks` | account | Pendientes: abiertas o hechas, con filtros |
| GET | `/tasks/filters` | account | Responsables y reuniones con tareas abiertas |
| PATCH | `/tasks/{taskId}` | account | Marca una tarea hecha o abierta |
| GET | `/search` | account | Busca en la biblioteca |
| POST | `/ask` | account | Pregunta sobre toda la biblioteca; responde con Server-Sent Events |
| GET | `/ask/suggestions` | account | Preguntas sugeridas de las reuniones recientes |
| GET | `{s}` | guest | La reunión compartida |
| GET | `{s}/media`, `{s}/poster`, `{s}/subtitles` | guest | Sus archivos |
| GET | `{s}/transcript`, `{s}/speakers`, `{s}/scenes`, `{s}/notes` | guest | Su transcripción, hablantes sin sugerencias, escenas y notas sin seguimientos |
| GET | `{s}/scenes/{sceneId}/image`, `{s}/scenes/{sceneId}/thumbnail` | guest | Los cuadros de sus escenas |
| GET | `/shared/clips/{token}` | guest | El clip compartido con su reunión de origen y su momento |
| GET | `/shared/clips/{token}/video` | guest | El MP4 del clip |

## Errores, logs y trazas

**Errores**

| Tipo | Dónde | Para qué |
|---|---|---|
| `domain.Error` con `Kind` y `Code` | `domain` | Lo que ve el usuario. `inbound/rest` lo convierte en un `failure.Error` que `httpx` escribe con su estado HTTP y `{"error", "code"}`, más `field` cuando el error es de un dato del pedido, para que la web lo muestre bajo ese campo. |
| `fmt.Errorf("acción: %w", err)` | adaptadores y `platform` | Fallas técnicas, envueltas una sola vez donde se sabe qué se estaba haciendo. Terminan en 500 `internal_error`. |

Un error lleva `code` propio cuando la web reacciona distinto; si basta con mostrar el mensaje, usa `invalid_data`. La lista de códigos está en el contrato.

El motivo de una reunión o de un clip fallido se guarda en español, listo para mostrar, con un mensaje por causa: grabación ilegible, normalización, separación de hablantes, transcripción, escenas, IA no disponible, IA que rechazó el pedido o respuesta de la IA que no cumple su esquema.

**Logs:** `slog` en JSON, configurado en `main.go`. Mensajes fijos en inglés y en minúscula; los datos como claves en `snake_case`. `Info` para cambios de estado y el fin de cada paso con su duración, `Warn` para lo que se descarta (un elemento de la IA sin respaldo, una cita inventada), `Error` para lo que falló. Siempre con contexto, para que lleve la traza. Un panic en un trabajo lo captura `platform/recovery` y la cola sigue.

**Trazas:** cada pedido HTTP y cada trabajo abre una traza en `platform/trace`; `slog` la agrega como `trace_id`.

## Pruebas

| Capa | Tipo | Cómo | Cobertura mínima |
|---|---|---|---|
| `domain` | Unitaria pura | Tablas de casos; los límites se prueban por los dos lados. Los algoritmos (filtro de voz, fragmentos, realineación, escenas, plegado, citas, marcadores, validación de la IA) con series armadas a mano | 95 % |
| `application` | Unitaria con PostgreSQL real y fakes de los adaptadores | Los repositorios son los reales sobre una base nueva por prueba; ffmpeg, sherpa, whisper, Claude, el hash y la cola son fakes de `testsupport`, y fallan a propósito cuando se prueba un error (`Break` borra una tabla). Cada paso del procesamiento con su reanudación | 90 % |
| `outbound/postgres` | Integración | PostgreSQL real, una base nueva por prueba; incluye la búsqueda sin tildes y la de texto completo, y que una cuenta nunca lea filas de otra | 80 % |
| `outbound/ffmpeg`, `outbound/whisper`, `outbound/sherpa`, `outbound/filesystem` | Integración | Grabaciones de prueba generadas con ffmpeg y `say` (diálogo de dos voces con diapositivas, vertical, solo audio, sin voz, WebM sin duración, MP4 fragmentado, dañado) y los modelos reales | 80 % |
| `outbound/anthropic` | Unitaria | Servidor HTTP falso con respuestas grabadas: arma bien el pedido (esquema, imágenes, caché) y traduce la respuesta, el streaming y los errores | 80 % |
| `inbound/rest` | Contrato HTTP | `httptest` con PostgreSQL real y fakes de los adaptadores: acceso por nivel, aislamiento entre cuentas, links desactivados, códigos de error, límites y rangos. Cada pedido y respuesta se valida contra `contract/http.yaml` | 80 % |
| `platform` | Unitaria o integración | Según la pieza | 80 % |
| `internal/app` | Punta a punta | El armado real con PostgreSQL y fakes de ffmpeg, sherpa, whisper y Claude, en el flujo completo del producto | 80 % |

Siempre con `-race -shuffle=on`. Si falta una variable de prueba, la prueba falla; no se salta. Las pruebas no llaman a Claude: la prueba real con la IA se hace con `make up` y las grabaciones de demostración.
