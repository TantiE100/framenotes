# Framenotes

Plataforma web de revisión y aprobación de video para productoras audiovisuales. El cliente deja observaciones ancladas al cuadro exacto del video, con dibujos sobre la imagen; el editor las resuelve hasta la aprobación de la versión. Un asistente con IA (Claude) conoce el proyecto y la versión que se está revisando.

Proyecto Procesual de Programación Gráfica y Multimedia I (PGM-611), UNIFRANZ.

## Cómo correrlo

Requisitos: Go 1.27, Node 24 y make.

```bash
make install
cp api/.env.example api/.env
```

Colocar la clave en `ANTHROPIC_API_KEY` dentro de `api/.env`. Sin ella todo funciona salvo el chat, que responde con un error claro.

Desarrollo (API en :3000 y Angular en :4200 con proxy de `/api`):

```bash
make dev
```

Binario único (compila Angular y Go, y sirve todo desde http://localhost:3000):

```bash
make run
```

Otros objetivos: `make build`, `make vet`, `make clean`.

## Variables de entorno

Se leen del entorno o de `api/.env`.

| Variable | Por defecto | Descripción |
| --- | --- | --- |
| `ANTHROPIC_API_KEY` | (vacía) | Clave de la API de Anthropic |
| `ANTHROPIC_MODEL` | `claude-haiku-5-5` | Modelo del asistente |
| `PORT` | `3000` | Puerto HTTP |
| `DB_FILE` | `data/framenotes.db` | Archivo SQLite (se crea y se siembra solo) |
| `WEB_DIR` | `../web/dist/framenotes-angular-poc/browser` | Build de Angular a servir |
| `MEDIA_DIR` | `../web/public/media` | Videos y portadas de demostración |

Las rutas relativas se resuelven desde `api/`, que es donde corren los comandos de `make`.

## Estructura

```
web/                       Angular 22 (standalone, signals)
  src/app/messages.ts      textos de la interfaz
api/                       Go, binario único, SQLite sin cgo
  cmd/framenotes           punto de entrada
  internal/config          variables de entorno y .env
  internal/database        esquema y semilla embebidos
  internal/review          proyectos, versiones, comentarios y aprobación
  internal/assistant       chatbot con Claude
  internal/httpx           JSON, errores y middlewares
  internal/server          rutas, archivos estáticos y SPA
  internal/messages        mensajes de la API
  internal/timecode        cuadros a código de tiempo SMPTE
```

El asistente es un chatbot con system prompt, sin herramientas ni agentes. En cada petición `/api/chat` el backend arma el prompt con la descripción de Framenotes y el contexto de la base (proyectos, versión abierta, comentarios con código de tiempo, estado y autor) y envía el historial a Claude con el SDK oficial de Go.

## API

Prefijo `/api`. Los errores tienen la forma `{ "error": "mensaje" }`.

| Método | Ruta | Descripción |
| --- | --- | --- |
| GET | `/health` | Estado del servidor y del chat |
| GET | `/projects` | Lista de proyectos |
| GET | `/projects/{id}` | Proyecto con sus versiones |
| GET | `/versions?projectId=` | Versiones |
| GET | `/versions/{id}` | Una versión |
| GET | `/versions/{id}/comments` | Comentarios de una versión |
| POST | `/versions/{id}/comments` | Crea un comentario |
| POST | `/versions/{id}/approve` | Aprueba (`{ "by": "Nombre" }`) |
| POST | `/versions/{id}/request-changes` | Solicita cambios (`{ "by": "Nombre" }`) |
| GET | `/comments?versionId=` | Comentarios |
| PATCH | `/comments/{id}` | Resuelve o reabre (`{ "resolved": true }`) |
| DELETE | `/comments/{id}` | Elimina un comentario |
| POST | `/reset` | Restablece los datos de demostración |
| POST | `/chat` | Pregunta al asistente |

```bash
curl -X POST localhost:3000/api/versions/v-bumper-1/comments \
  -H 'Content-Type: application/json' \
  -d '{"frame":48,"text":"El logo entra demasiado rápido.","author":"Lucía Rojas","role":"client"}'
```

## Preguntas de ejemplo para el chat

```bash
curl -X POST localhost:3000/api/chat -H 'Content-Type: application/json' \
  -d '{"message":"¿Qué observaciones pendientes tiene esta versión?","versionId":"v-trailer-2","role":"editor"}'
```

- ¿Qué observaciones pendientes tiene esta versión?
- Resume los cambios que pidió el cliente.
- ¿Cómo dejo un comentario en un cuadro?
- ¿Qué proyectos tienen cambios pendientes?

El cuerpo admite `history` (lista de `{ "role": "user" | "assistant", "text": "..." }`) para continuar una conversación.

Atajos del reproductor: `Espacio` reproduce o pausa, `← →` mueven un cuadro, `Shift + ← →` un segundo, `Esc` descarta el dibujo.

## Agente de IA

La definición del agente usado para desarrollar el frontend está en [`.claude/agents/framenotes-frontend.md`](.claude/agents/framenotes-frontend.md).

## Créditos

Videos de demostración: *Sintel* © Blender Foundation | durian.blender.org, bajo licencia CC BY 3.0.
