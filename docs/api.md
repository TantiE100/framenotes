# Framenotes · API

Cómo está hecha la API por dentro: capas, convenciones, rutas, errores, logs y pruebas. El sistema completo, el modelo de documento, el agente, el esquema y los límites están en [arquitectura.md](arquitectura.md); los pedidos y respuestas, con sus ejemplos, en [`../contract/http.yaml`](../contract/http.yaml).

## Estructura

Arquitectura hexagonal (puertos y adaptadores), por capas:

```
api/
├── cmd/
│   ├── api/                       el ejecutable: sin argumentos arranca la API; `healthcheck` pide /ready; `seed` crea la cuenta demo
│   └── evals/                     corre el set de evaluación del agente contra Claude
├── migrations/                    SQL con fecha en el nombre; la API las aplica al arrancar
└── internal/
    ├── app/                       el armado: crea repositorios, adaptadores, casos de uso y trabajos, y los conecta
    ├── domain/                    un solo paquete, un archivo por entidad: tipos, constantes, errores, reglas y algoritmos puros
    │   └── ports/                 puertos de salida, un archivo por tema
    ├── application/<caso>/        casos de uso; dependen solo de domain y ports
    ├── seed/                      las presentaciones de ejemplo en JSON (incrustadas), para la semilla y para /examples
    ├── infrastructure/
    │   ├── inbound/rest/          handlers, rutas, acceso, DTOs y el streaming de respuestas, un archivo por recurso
    │   ├── outbound/postgres/     repositorios con SQL puro, la búsqueda y el compilador de consultas de datos
    │   ├── outbound/anthropic/    el agente con herramientas, los hallazgos y los resúmenes con Claude
    │   ├── outbound/poppler/      texto de un PDF por página con pdftotext
    │   ├── outbound/docx/         texto de un DOCX con sus secciones y saltos de página
    │   ├── outbound/spreadsheet/  hojas y celdas de CSV, TSV y XLSX
    │   ├── outbound/pptx/         hechos de un PPTX para importar una plantilla
    │   ├── outbound/render/       cliente HTTP del servicio render
    │   ├── outbound/filesystem/   subidas, originales, imágenes y exportaciones en FILES_DIR
    │   └── outbound/bcrypt/       hash de contraseñas
    ├── platform/                  sin negocio: httpx, server, session, database, failure, config, trace, recovery, ratelimit, jobs, events
    └── testsupport/               fakes de los puertos y ayudas de las pruebas
```

Archivos del dominio:

| Archivo | Qué tiene |
|---|---|
| `account.go` | Cuenta, correo, contraseña y sus errores |
| `presentation.go` | Presentación, título, `can`, cantidad de diapositivas, texto de búsqueda |
| `slide.go` | Diapositiva, diseños y sus ranuras, reacomodo al cambiar de diseño, avisos de revisión |
| `element.go` | Tipos de elemento, sus campos, límites de texto y el catálogo de íconos |
| `deck.go` | Operaciones sobre el orden: insertar, mover, duplicar, borrar y renumerar |
| `theme.go` | Tema, familias, colores, contraste AA y paleta |
| `template.go` | Plantilla, las cinco incluidas, la decisión de paleta, tipografías y logo al importar y su reporte |
| `font.go` | Catálogo de tipografías, clones métricos y reemplazo por clase |
| `revision.go` | Revisión y cambio, inverso, fusión de ediciones, reglas de deshacer, rehacer, revertir y volver |
| `figure.go` | Lectura de números en español, formatos, la comprobación de origen y las fórmulas |
| `query.go` | La consulta de datos y su validación contra las columnas |
| `dataset.go` | Tabla, encabezado, tipos de columna, claves, límites y hallazgos |
| `chart.go` | Especificación del gráfico, el armado de `data` desde un resultado y la etiqueta de la fuente |
| `source.go` | Fuente, formatos, límites, texto legible y troceado |
| `agent.go` | Respuesta, estados, pasos, herramientas, reglas por herramienta (esquema, tope sin confirmación, una oferta) y resúmenes de los pasos |
| `preference.go` | Preferencia, categorías, oferta y duplicados |
| `share.go` | Token de un link y sus reglas |
| `export.go` | Exportación, formatos, estados y vencimiento |
| `upload.go` | Subida, clase por extensión y contenido, vencimiento |
| `asset.go` | Imagen y logo, formatos y tamaño |
| `search.go` | Plegado sin tildes |
| `job.go`, `error.go`, `text.go` | Tipos de trabajo, `domain.Error` y la limpieza de textos |

Casos de uso (`application/`):

| Caso | Qué hace |
|---|---|
| `account` | Registrarse, entrar, salir, quién soy y la plantilla favorita |
| `presentation` | Crear desde un pedido (adjunta subidas y encola la generación), listar y buscar, ver, renombrar, duplicar, borrar y compartir |
| `slide` | Editar textos, viñetas, notas, diseño, gráfico o imagen; duplicar, reordenar y borrar |
| `history` | Historial, deshacer, rehacer, revertir una respuesta y volver a una versión |
| `upload` | Recibir un archivo, leerlo para la vista previa y vencerlo |
| `source` | Adjuntar, pegar texto, resumir (trabajo `ingest`) y quitar con avisos |
| `dataset` | Adjuntar, elegir hoja, corregir tipos, reemplazar con recálculo, quitar, hallazgos (trabajo `agent`) y convertir un hallazgo en diapositiva |
| `agent` | Empezar, ejecutar, detener, reintentar y confirmar respuestas; armar el contexto; aplicar cada herramienta; el estado para `snapshot` |
| `template` | Sincronizar las incluidas, importar un PPTX, guardar desde una presentación, renombrar, borrar y aplicar |
| `preference` | Listar, crear, cambiar, borrar, aceptar y descartar ofertas |
| `asset` | Subir y servir imágenes y logos |
| `export` | Pedir, renderizar (trabajo `exports`), descargar y limpiar |
| `shared` | Resolver un token y lo que el invitado puede leer |
| `example` | Listar, abrir y copiar las presentaciones de ejemplo |
| `seed` | Crear (o recrear) la cuenta demo con todo su contenido |

Puertos (`domain/ports/`):

| Archivo | Puertos |
|---|---|
| `repository.go` | `AccountRepository`, `PresentationRepository`, `SlideRepository`, `RevisionRepository`, `SourceRepository`, `DatasetRepository`, `DataQuerier`, `AgentRepository`, `TemplateRepository`, `PreferenceRepository`, `AssetRepository`, `UploadRepository`, `ExportRepository` |
| `transaction.go` | `Transactor` |
| `ai.go` | `AgentModel` (una vuelta en streaming con herramientas, que entrega texto y bloques de herramienta al cerrarse), `Summarizer` |
| `document.go` | `TextExtractor` (PDF, DOCX, Markdown y texto), `SpreadsheetReader`, `PresentationReader` (PPTX) |
| `render.go` | `Renderer` (PDF y PPTX) |
| `storage.go` | `FileStore` |
| `job.go`, `events.go` | `JobQueue`, `EventPublisher` |
| `security.go` | `PasswordHasher`, `TokenGenerator` |

## Reglas

1. **Dependencias hacia adentro:** `infrastructure` → `application` → `domain`. `domain` no importa nada de `infrastructure` ni de `platform`; sus errores son `domain.Error` y `inbound/rest` los traduce a HTTP.
2. **Casos de uso puros:** no conocen HTTP, SQL, Claude, poppler, excelize ni el render. Reciben y devuelven tipos del dominio y usan los puertos.
3. **Transacción en el contexto:** el caso de uso llama a `InTx` y los repositorios toman la conexión de ahí. Cada herramienta del agente que escribe guarda su cambio de diapositiva, su cambio de revisión, el `search_text` y el contador `revision` en una sola transacción.
4. **Contratos en el borde:** los pedidos y respuestas HTTP tienen sus tipos en `inbound/rest`; los esquemas de las herramientas y los mensajes de Claude, en `outbound/anthropic`. El dominio no lleva tags JSON; el `content` de una diapositiva se (de)serializa en `outbound/postgres` con tipos propios del adaptador.
5. **Dependencias de un caso de uso:** hasta tres, como parámetros; desde cuatro, en un struct `Dependencies`.
6. **Rutas en un solo lugar:** `inbound/rest/routes.go`. Cada ruta lleva uno de cuatro niveles de acceso:
   - `probe`: `/health` y `/ready`, con límite por IP.
   - `public`: registro, acceso y salida, con límite por IP.
   - `account`: sesión válida y límite por usuario. Las rutas bajo `/presentations/{id}` resuelven la presentación **filtrando por la cuenta de la sesión** y dejan su id en el contexto; una de otra cuenta es `presentation_not_found`. Lo mismo `/templates/{id}`, `/preferences/{id}` y `/uploads/{id}`.
   - `guest`: token válido en la ruta, con límite por IP; solo `GET`.

   Cada id hijo (diapositiva, fuente, tabla, respuesta, revisión, oferta, imagen, exportación) se busca siempre junto con su presentación en la misma consulta, nunca por id solo.
7. **Nombres en el dominio:**
   - Miembros de un conjunto cerrado: `<Tipo><Miembro>` (`LayoutTwoColumns`, `RunStatusAwaitingConfirmation`, `ElementChart`).
   - Errores: `Err<Entidad><Problema>` (`ErrPresentationAgentRunning`); los no exportados, `err<Problema>` en el archivo de su entidad.
   - Un archivo por entidad, con su tipo, sus constantes, sus errores y sus reglas; las pruebas, en `<entidad>_test.go`.
   - `Validate()` revisa sin cambiar; `Normalize()` revisa y devuelve el valor limpio; `Valid()` dice si un valor pertenece a su conjunto cerrado.
8. **Vocabulario de los repositorios:**
   - `Find(accountID, id)` y `FindForUpdate(accountID, id)` devuelven `Err<Entidad>NotFound` si no existe o es de otra cuenta; los hijos, `Find(presentationID, id)`; `Find<Algo>By<Campo>` busca por otro campo (`FindPresentationByShareToken`).
   - `List…` recibe un filtro tipado o nada.
   - `Create` devuelve la entidad creada; `Update` y `Delete` trabajan por id.
   - Un verbo del dominio solo cuando la operación no es CRUD: `Reorder`, `ReplaceRows`, `MarkUndone`, `FinishRun`, `ReplaceChunks`.
9. **Repositorios que solo traducen filas:** SQL y el mapeo entre filas y tipos del dominio, incluida la traducción de una restricción (`ErrEmailTaken`) o de «ninguna fila» (`Err<Entidad>NotFound`). `DataQuerier` compila una `domain.DataQuery` ya validada a SQL con parámetros; nunca recibe texto SQL ni nombres de columna que el dominio no haya comprobado contra la tabla.
10. **Adaptadores que traducen y no deciden:**
    - Un handler convierte el pedido en tipos del dominio y responde `invalid_data` solo si no puede convertirlo; si el valor cabe o no lo dice el dominio.
    - `outbound/anthropic` valida la forma del JSON de cada herramienta; si el contenido cumple las reglas (ranuras, límites, cifras con origen, tope sin confirmación) lo dice el dominio.
    - `outbound/spreadsheet` devuelve celdas como texto y su formato; qué fila es el encabezado y qué tipo tiene cada columna lo decide el dominio.
    - `outbound/pptx` devuelve colores, áreas, tipografías e imágenes con su posición; la paleta, el reemplazo de tipografías y el logo los decide el dominio.
    - `outbound/render` envía la presentación ya resuelta y devuelve bytes.
11. **Permisos calculados por la API:** cada presentación devuelve `can` (`edit`, `undo`, `redo`, `start_run`, `export`), calculado por el dominio según su estado y su respuesta activa; cada mensaje del agente, `can_undo`. La web nunca deduce un permiso. Los límites del producto que la web necesita antes de enviar salen de `GET /limits`.
12. **Configuración en un solo lugar:** se lee solo en `platform/config` y se inyecta desde `cmd/api` a través de `internal/app`. El entorno trae solo secretos, direcciones y rutas de infraestructura (`PORT`, `POSTGRES_*`, `ANTHROPIC_API_KEY`, `FILES_DIR`, `RENDER_URL`), sin valores por defecto. Cada plazo o tamaño técnico es una constante con nombre en la capa que la usa; la tabla está en [arquitectura.md](arquitectura.md#límites).
13. **Trabajos en segundo plano:** `platform/jobs` tiene tres carriles: `agent` (de a 4: respuestas y hallazgos), `ingest` (de a 2: resúmenes de fuentes) y `exports` (de a 2). Los casos de uso piden trabajos con `ports.JobQueue` y `internal/app` conecta cada tipo con su caso de uso. Al arrancar, `internal/app` marca como fallidas las respuestas en `running`, vuelve a encolar las fuentes en `processing`, las tablas con hallazgos `pending` y las exportaciones `queued` o `rendering`, y borra lo vencido.
14. **Eventos:** el caso de uso `agent` publica en `ports.EventPublisher`; `platform/events` los reparte a los suscriptores del streaming. Lo persistente se guarda antes de publicar, así un `snapshot` nunca muestra menos que los eventos ya enviados.
15. **Sesión:** `platform/session` solo maneja la cookie, el token y la búsqueda de la identidad; las decisiones de acceso están en `rest/access.go`.
16. **Concurrencia de la presentación:** los pedidos que cambian el contenido llevan `revision`; el caso de uso la compara con `FindForUpdate` dentro de la transacción y responde `revision_conflict` si no coincide, y `agent_running` si hay una respuesta activa.

## Rutas

Caddy reenvía `/api/*` a la API sin el prefijo. `{p}` es `/presentations/{id}`.

| Método | Ruta | Acceso | Qué hace |
|---|---|---|---|
| GET | `/health`, `/ready` | probe | El proceso responde; PostgreSQL responde |
| POST | `/auth/signup`, `/auth/login`, `/auth/logout` | public | Registro, acceso y salida |
| GET | `/auth/me` | account | La cuenta de la sesión |
| GET | `/limits` | account | Los límites del producto |
| POST | `/uploads` | account | Sube un archivo (`multipart/form-data`) y devuelve su vista previa |
| DELETE | `/uploads/{uploadId}` | account | Descarta una subida |
| GET | `/presentations` | account | Las presentaciones, recientes primero, con búsqueda y paginadas |
| POST | `/presentations` | account | Crea una presentación desde un pedido y empieza a generarla |
| GET | `{p}` | account | La presentación con sus diapositivas, `can` y la respuesta activa |
| PATCH | `{p}` | account | Renombra |
| DELETE | `{p}` | account | Borra con todo lo suyo |
| POST | `{p}/duplicate` | account | Duplica |
| PUT | `{p}/template` | account | Cambia la plantilla |
| POST | `{p}/template-copy` | account | Guarda su diseño como plantilla propia |
| PUT | `{p}/share` | account | Activa o desactiva el link |
| POST | `{p}/slides/{slideId}/edits` | account | Aplica ediciones del usuario a una diapositiva |
| POST | `{p}/slides/{slideId}/duplicate` | account | Duplica una diapositiva |
| DELETE | `{p}/slides/{slideId}?revision=` | account | Borra una diapositiva |
| PUT | `{p}/slides/order` | account | Reordena |
| GET | `{p}/revisions` | account | El historial, paginado |
| POST | `{p}/undo`, `{p}/redo` | account | Deshace o rehace |
| POST | `{p}/revisions/{revisionId}/restore` | account | Vuelve al estado después de esa revisión |
| POST | `{p}/revisions/{revisionId}/revert` | account | Deshace solo esa revisión (una respuesta del agente) |
| GET | `{p}/messages` | account | La conversación con sus pasos |
| POST | `{p}/runs` | account | Envía un pedido al agente y empieza una respuesta |
| GET | `{p}/runs/{runId}` | account | El estado de una respuesta |
| GET | `{p}/runs/{runId}/events` | account | Los eventos de la respuesta (Server-Sent Events) |
| POST | `{p}/runs/{runId}/cancel` | account | Detiene la respuesta |
| POST | `{p}/runs/{runId}/retry` | account | Reintenta una respuesta fallida o detenida |
| POST | `{p}/runs/{runId}/confirm` | account | Confirma el cambio que la respuesta describió y empieza otra que lo aplica |
| POST | `{p}/offers/{offerId}/accept`, `{p}/offers/{offerId}/dismiss` | account | Acepta o descarta una preferencia ofrecida |
| GET, POST | `{p}/sources` | account | Las fuentes; adjunta una subida o un texto pegado |
| DELETE | `{p}/sources/{sourceId}` | account | Quita una fuente |
| GET, POST | `{p}/datasets` | account | Las tablas; adjunta una subida |
| PATCH | `{p}/datasets/{datasetId}` | account | Cambia la hoja o corrige tipos |
| PUT | `{p}/datasets/{datasetId}/file` | account | Reemplaza la tabla por una versión nueva y recalcula |
| DELETE | `{p}/datasets/{datasetId}` | account | Quita una tabla |
| POST | `{p}/datasets/{datasetId}/findings/{findingId}/slide` | account | Convierte un hallazgo en diapositiva |
| GET, POST | `{p}/images` | account | Las imágenes (con el logo del tema); adjunta una subida |
| GET | `{p}/images/{assetId}` | account | El archivo de una imagen |
| POST | `{p}/exports` | account | Pide un PDF o un PPTX |
| GET | `{p}/exports/{exportId}` | account | El estado de una exportación |
| GET | `{p}/exports/{exportId}/file` | account | Descarga el archivo |
| GET | `/templates` | account | Las incluidas y las propias |
| POST | `/templates` | account | Crea una plantilla desde una subida PPTX |
| GET, PATCH, DELETE | `/templates/{templateId}` | account | Ver, renombrar o borrar (solo propias) |
| GET | `/templates/{templateId}/logo` | account | El logo |
| GET, POST | `/preferences` | account | Las preferencias con la favorita; agrega una |
| PATCH, DELETE | `/preferences/{preferenceId}` | account | Cambia o borra |
| PUT | `/preferences/favorite-template` | account | Elige la plantilla favorita |
| GET | `/examples` | account | Presentaciones de ejemplo |
| GET | `/examples/{key}` | account | Una presentación de ejemplo para verla |
| POST | `/examples/{key}/copy` | account | La copia a la cuenta |
| GET | `/shared/{token}` | guest | La presentación compartida |
| GET | `/shared/{token}/images/{assetId}` | guest | Sus imágenes y su logo |

## Errores, logs y trazas

**Errores**

| Tipo | Dónde | Para qué |
|---|---|---|
| `domain.Error` con `Kind` y `Code` | `domain` | Lo que ve el usuario. `inbound/rest` lo convierte en un `failure.Error` que `httpx` escribe con su estado HTTP y `{"error", "code"}`, más `field` cuando el error es de un dato del pedido. |
| `fmt.Errorf("acción: %w", err)` | adaptadores y `platform` | Fallas técnicas, envueltas una sola vez donde se sabe qué se estaba haciendo. Terminan en 500 `internal_error`. |

Un error lleva `code` propio cuando la web reacciona distinto; si basta con mostrar el mensaje, usa `invalid_data`. La lista de códigos está en el contrato.

El motivo de una respuesta, una fuente o una exportación fallida se guarda en español, listo para mostrar, con un mensaje por causa: IA no disponible, IA que rechazó el pedido, IA que no logró una salida válida en tres intentos, tiempo agotado, servidor reiniciado, fuente sin texto, render no disponible.

**Logs:** `slog` en JSON, configurado en `main.go`. Mensajes fijos en inglés y en minúscula; los datos como claves en `snake_case`. `Info` para cambios de estado y el fin de cada respuesta del agente con su duración, vueltas, tokens y costo; `Warn` para cada herramienta rechazada con su motivo; `Error` para lo que falló. Siempre con contexto, para que lleve la traza. Un panic en un trabajo lo captura `platform/recovery` y la cola sigue.

**Trazas:** cada pedido HTTP y cada trabajo abre una traza en `platform/trace`; `slog` la agrega como `trace_id`.

## Pruebas

| Capa | Tipo | Cómo | Cobertura mínima |
|---|---|---|---|
| `domain` | Unitaria pura | Tablas de casos; los límites se prueban por los dos lados. Los algoritmos (números en español y su origen, tipos y encabezado, troceado, paleta y logo, reemplazo de tipografías, reacomodo de diseño, inverso y fusión de revisiones, tope sin confirmación, armado de `data`) con entradas armadas a mano | 95 % |
| `application` | Unitaria con PostgreSQL real y fakes de los adaptadores | Repositorios reales sobre una base nueva por prueba; Claude, el render, los lectores de archivos, el hash, la cola y los eventos son fakes de `testsupport` que fallan a propósito cuando se prueba un error. El agente se prueba con un `AgentModel` guionado que emite herramientas válidas, inválidas y fallas a mitad de la respuesta | 90 % |
| `outbound/postgres` | Integración | PostgreSQL real; la búsqueda sin tildes, la de texto completo, el compilador de consultas contra resultados conocidos y que una cuenta nunca lea filas de otra | 80 % |
| `outbound/poppler`, `docx`, `spreadsheet`, `pptx`, `filesystem` | Integración | Archivos de prueba en `testdata/`: PDF de 5 páginas y uno escaneado, DOCX con y sin saltos de Word, CSV con coma decimal, XLSX con título sobre el encabezado y varias hojas, PPTX con tema propio, con tema de Office y logo repetido | 80 % |
| `outbound/anthropic` | Unitaria | Servidor HTTP falso con respuestas grabadas: arma bien el pedido (herramientas, estricto, caché, esfuerzo, respaldo) y traduce el streaming, los bloques de herramienta al cerrarse, la cancelación y los errores | 80 % |
| `outbound/render` | Unitaria | Servidor HTTP falso | 80 % |
| `inbound/rest` | Contrato HTTP | `httptest` con PostgreSQL real y fakes: acceso por nivel, aislamiento entre cuentas, links desactivados, códigos de error, límites, `revision_conflict`, `agent_running` y el streaming. Cada pedido y respuesta se valida contra `contract/http.yaml` con kin-openapi, también cada evento SSE contra su esquema | 80 % |
| `platform` | Unitaria o integración | Según la pieza | 80 % |
| `internal/app` | Punta a punta | El armado real con PostgreSQL, los lectores reales y fakes de Claude y del render, en el flujo completo: subir, generar, editar, deshacer, reemplazar la tabla, exportar y compartir | 80 % |

Siempre con `-race -shuffle=on`. Si falta una variable de prueba, la prueba falla; no se salta. Las pruebas no llaman a Claude: la calidad del agente la miden los [evals](arquitectura.md#evals).
