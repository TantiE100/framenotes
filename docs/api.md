# Framenotes · API

Cómo está hecha la API por dentro: capas, convenciones, rutas, errores, logs y pruebas. El sistema completo está en [arquitectura.md](arquitectura.md) y los pedidos y respuestas, con sus ejemplos, en [`../contract/http.yaml`](../contract/http.yaml).

## Estructura

Arquitectura hexagonal (puertos y adaptadores), por capas:

```
api/
├── cmd/api/                       el único ejecutable: lee la configuración, abre la base y arranca la API armada en internal/app
├── migrations/                    SQL con fecha en el nombre; la API las aplica al arrancar
└── internal/
    ├── app/                       el armado: crea repositorios, adaptadores, casos de uso y trabajos, y los conecta; su prueba es la de punta a punta
    ├── domain/                    un solo paquete, un archivo por entidad: tipos, constantes, errores y reglas
    │   └── ports/                 puertos de salida, un archivo por tema
    ├── application/<caso>/        casos de uso; dependen solo de domain y ports
    ├── infrastructure/
    │   ├── inbound/rest/          handlers HTTP, rutas, acceso, DTOs y streaming del asistente, un archivo por recurso
    │   ├── outbound/postgres/     repositorios con SQL puro, un archivo por entidad
    │   ├── outbound/filesystem/   archivos de video, portadas y cuadros en MEDIA_DIR
    │   ├── outbound/ffmpeg/       leer, normalizar, portada, forma de onda, audio y cuadros
    │   ├── outbound/whisper/      transcripción con whisper-cli
    │   ├── outbound/anthropic/    tareas, verificación y asistente con Claude
    │   └── outbound/bcrypt/       hash de contraseñas
    ├── platform/                  infraestructura sin negocio: httpx, server, session, database, failure, config, trace, recovery, ratelimit, jobs
    └── testsupport/               fakes de los puertos y ayudas de las pruebas
```

Casos de uso (`application/`):

| Caso | Qué hace |
|---|---|
| `editor` | Login, logout, quién soy y crear editores desde el comando |
| `project` | Listar y crear proyectos; resolver el acceso por id o por token de revisión |
| `version` | Subir, procesar y consultar versiones; la decisión del cliente |
| `comment` | Crear, editar, borrar y listar comentarios |
| `task` | Generar tareas con la IA, listarlas y confirmar su verificación |
| `verification` | Verificar tareas al llegar una versión nueva y reintentar |
| `assistant` | Armar el contexto del proyecto y responder en streaming |

El binario sin argumentos arranca la API. Con `create-editor <correo> <nombre>` solo se conecta a PostgreSQL, crea la cuenta e imprime su contraseña. Con `healthcheck` pide `/ready` y sale con 0 o 1; es el healthcheck del contenedor.

## Reglas

1. **Dependencias hacia adentro:** `infrastructure` → `application` → `domain`. `domain` no importa nada de `infrastructure` ni de `platform`; sus errores son `domain.Error` y `inbound/rest` los traduce a HTTP.
2. **Casos de uso puros:** no conocen HTTP, SQL, ffmpeg ni Claude. Reciben y devuelven tipos del dominio y usan los puertos.
3. **Transacción en el contexto:** el caso de uso llama a `InTx` y los repositorios toman la conexión de ahí.
4. **Contratos en el borde:** los pedidos y respuestas HTTP tienen sus tipos en `inbound/rest`, y los mensajes a Claude en `outbound/anthropic`. El dominio no lleva tags JSON.
5. **Dependencias de un caso de uso:** hasta tres, como parámetros; desde cuatro, en un struct `Dependencies`.
6. **Rutas en un solo lugar:** `inbound/rest/routes.go`. Cada ruta lleva uno de cuatro niveles de acceso:
   - `public`: límite por IP.
   - `editor`: sesión válida; límite por usuario.
   - `review`: token de revisión válido; límite por IP.
   - `shared`: editor o cliente, según la raíz (`/projects/{id}` o `/reviews/{token}`).

   El acceso deja en el contexto un `domain.Actor` y el id del proyecto. Lo que cada actor puede hacer lo decide el caso de uso, no la ruta.
7. **Nombres en el dominio:**
   - Miembros de un conjunto cerrado: `<Tipo><Miembro>` (`VersionStatusReady`, `VerdictResolved`).
   - Errores: `Err<Entidad><Problema>` (`ErrVersionNotLatest`); los no exportados, `err<Problema>` en el archivo de su entidad.
   - Un archivo por entidad, con su tipo, sus constantes, sus errores y sus reglas; las pruebas, en `<entidad>_test.go`.
   - `Validate()` revisa sin cambiar; `Normalize()` revisa y devuelve el valor limpio; `Valid()` dice si un valor pertenece a su conjunto cerrado.
8. **Vocabulario de los repositorios:**
   - `Find(id)` y `FindForUpdate(id)` devuelven `Err<Entidad>NotFound` si no existe; `Find<Algo>By<Campo>` busca por otro campo.
   - `List…` recibe un filtro tipado o nada.
   - `Create` devuelve la entidad creada; `Update` y `Delete` trabajan por id.
   - Un verbo del dominio solo cuando la operación no es CRUD: `Decide`, `Confirm`, `MarkReady`, `MarkFailed`, `Touch`.
9. **Repositorios que solo traducen filas:** SQL y el mapeo entre filas y tipos del dominio, incluida la traducción de una restricción (`ErrEmailTaken`) o de «ninguna fila» (`Err<Entidad>NotFound`). Cada operación es una sola sentencia. No validan ni deciden.
10. **Adaptadores que traducen y no deciden:**
    - Un handler convierte el pedido en tipos del dominio y responde `invalid_data` solo si no puede convertirlo; si el valor cabe o no lo dice el dominio.
    - `outbound/anthropic` valida la forma del JSON que devuelve Claude; si el contenido cumple las reglas (cada comentario clasificado, ids de la ronda), lo dice el dominio.
11. **Permisos calculados por la API:** cada versión devuelve `can` (`upload`, `comment`, `request_changes`, `approve`, `confirm`, `retry_tasks`) calculado por el dominio para el actor. La web nunca deduce un permiso.
12. **Configuración en un solo lugar:** se lee solo en `platform/config` y se inyecta desde `cmd/api` a través de `internal/app`. El entorno trae solo secretos, direcciones y rutas de infraestructura, sin valores por defecto. Cada plazo o tamaño técnico es una constante con nombre en el adaptador que lo usa; en `domain` solo caben los límites que [producto.md](producto.md) define.
13. **Trabajos en segundo plano:** `platform/jobs` tiene una cola con dos carriles: `media`, de a uno, y `ai`, en paralelo. Los casos de uso piden trabajos con el puerto `ports.JobQueue` (`domain.Job`: tipo y id) y `internal/app` conecta cada tipo con su caso de uso. Al arrancar, `internal/app` vuelve a encolar lo pendiente.
14. **Sesión:** `platform/session` solo maneja la cookie, el token y la búsqueda de la identidad; las decisiones de acceso están en `rest/access.go`.

## Rutas

Caddy reenvía `/api/*` a la API sin el prefijo. `{base}` es `/projects/{id}` (editor) o `/reviews/{token}` (cliente).

| Método | Ruta | Acceso | Qué hace |
|---|---|---|---|
| GET | `/health` | público | El proceso responde |
| GET | `/ready` | público | Hace ping a PostgreSQL |
| POST | `/auth/login` | público | Inicia la sesión del editor |
| POST | `/auth/logout` | público | Cierra la sesión |
| GET | `/auth/me` | editor | El editor de la sesión |
| GET | `/projects` | editor | Lista de proyectos con su estado |
| POST | `/projects` | editor | Crea un proyecto |
| POST | `/projects/{id}/versions` | editor | Sube una versión (`multipart/form-data`, campo `file`) |
| GET | `{base}` | ambos | El proyecto con sus versiones |
| GET | `{base}/versions/{number}` | ambos | Una versión con sus datos, su forma de onda y `can` |
| GET | `{base}/versions/{number}/video` | ambos | El video normalizado, con rangos |
| GET | `{base}/versions/{number}/poster` | ambos | La portada |
| GET | `{base}/versions/{number}/subtitles` | ambos | Subtítulos WebVTT |
| GET | `{base}/versions/{number}/transcript` | ambos | Fragmentos de la transcripción |
| GET | `{base}/versions/{number}/comments` | ambos | Comentarios de la versión |
| POST | `{base}/versions/{number}/comments` | cliente | Crea un comentario |
| PUT | `{base}/versions/{number}/comments/{commentId}` | cliente | Edita un comentario |
| DELETE | `{base}/versions/{number}/comments/{commentId}` | cliente | Borra un comentario |
| POST | `{base}/versions/{number}/decision` | cliente | Pide cambios o aprueba |
| GET | `{base}/versions/{number}/tasks` | ambos | Tareas de la versión con su verificación |
| POST | `{base}/versions/{number}/tasks/retry` | editor | Reintenta la generación de tareas |
| PUT | `{base}/versions/{number}/tasks/{taskId}/confirmation` | cliente | Cierra o reabre una tarea |
| POST | `{base}/versions/{number}/tasks/{taskId}/verification/retry` | ambos | Reintenta la verificación |
| GET | `{base}/versions/{number}/tasks/{taskId}/frames/{side}` | ambos | Cuadro `before` o `after` de la verificación |
| POST | `{base}/assistant` | ambos | Pregunta al asistente; responde con Server-Sent Events |

Tareas que muestra una versión: las que se verificaron en ella y las que generó su propia ronda.

## Errores, logs y trazas

**Errores**

| Tipo | Dónde | Para qué |
|---|---|---|
| `domain.Error` con `Kind` y `Code` | `domain` | Lo que ve el usuario. `inbound/rest` lo convierte en un `failure.Error` que `httpx` escribe con su estado HTTP y `{"error", "code"}`, más `field` cuando el error es de un dato del pedido, para que la web lo muestre bajo ese campo. |
| `fmt.Errorf("acción: %w", err)` | adaptadores y `platform` | Fallas técnicas, envueltas una sola vez donde se sabe qué se estaba haciendo. Terminan en 500 `internal_error`. |

Un error lleva `code` propio cuando la web reacciona distinto; si basta con mostrar el mensaje, usa `invalid_data`.

El motivo de una versión fallida y el error de una verificación o de la generación de tareas se guardan en español, listos para mostrar.

**Logs:** `slog` en JSON, configurado en `main.go`. Mensajes fijos en inglés y en minúscula; los datos como claves en `snake_case`. `Info` para cambios de estado, `Warn` para lo que se ignora, `Error` para lo que falló. Siempre con contexto, para que lleve la traza. Un panic en un trabajo lo captura `platform/recovery` y la cola sigue.

**Trazas:** cada pedido HTTP y cada trabajo abre una traza en `platform/trace`; `slog` la agrega como `trace_id`.

## Pruebas

| Capa | Tipo | Cómo | Cobertura mínima |
|---|---|---|---|
| `domain` | Unitaria pura | Tablas de casos; los límites se prueban por los dos lados | 95 % |
| `application` | Unitaria con fakes | Un fake en memoria por puerto en `testsupport`, con la misma semántica que el adaptador real, y fakes que fallan a propósito. Sin base de datos | 90 % |
| `outbound/postgres` | Integración | PostgreSQL real, una base nueva por prueba | 80 % |
| `outbound/ffmpeg`, `outbound/whisper`, `outbound/filesystem` | Integración | Videos de prueba generados con ffmpeg (horizontal con voz sintética, vertical, sin audio, dañado) | 80 % |
| `outbound/anthropic` | Unitaria | Servidor HTTP falso con respuestas grabadas: arma bien el pedido y traduce la respuesta y los errores | 80 % |
| `inbound/rest` | Contrato HTTP | `httptest` con fakes: acceso por actor, códigos de error, límites y rangos. Cada pedido y respuesta se valida contra `contract/http.yaml` | 80 % |
| `platform` | Unitaria o integración | Según la pieza | 80 % |
| `internal/app` | Punta a punta | El armado real con PostgreSQL y fakes de ffmpeg, whisper y Claude, en el flujo completo del producto | 80 % |

Siempre con `-race -shuffle=on`. Si falta una variable de prueba, la prueba falla; no se salta. Las pruebas no llaman a Claude: la prueba real con la IA se hace con `make up` y el video de demostración.
