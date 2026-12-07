# Framenotes: desarrollo

Cómo se trabaja en el repositorio: carpetas, cómo levantarlo en local y qué se comprueba antes de entregar. Qué hace Framenotes está en [producto.md](producto.md); cómo encajan las partes, en [arquitectura.md](arquitectura.md); cómo está hecha la API, en [api.md](api.md).

## Carpetas

- `api/`: la API en Go. Guarda todo en PostgreSQL, procesa las grabaciones con ffmpeg, separa hablantes con sherpa-onnx, transcribe con whisper y habla con Claude.
- `web/`: la web en React 19 con Vite, con pnpm. Cómo está hecha, en [web.md](web.md).
- `contract/`: lo que se dicen la web y la API, en `http.yaml` (OpenAPI 3.1).
- `docs/`: qué hace Framenotes y cómo está hecha cada parte.
- `infra/caddy/`: el proxy, que sirve la web y reenvía `/api/*` a la API. Su `Dockerfile` compila la web con Node 24 y pnpm en una etapa propia y copia el resultado a `/srv`, así que `make up` sirve la web real.
- `compose.yaml`: la API, el proxy y PostgreSQL. El contexto de construcción del proxy es la raíz del repositorio, filtrada por `.dockerignore`, para que el `Dockerfile` vea `web/`.

## Levantarlo

1. Copia `.env.example` a `.env` y completa las claves vacías: `POSTGRES_PASSWORD` y `ANTHROPIC_API_KEY`.
2. Corre `make up`. La primera vez construye la imagen de la API: compila whisper.cpp y descarga los modelos (unos 4 minutos en linux/arm64).
3. Abre <http://localhost:8080> y crea tu cuenta.

`make down` lo apaga y `make logs` muestra los registros. La grabación desde el navegador solo funciona en `localhost` o con HTTPS, porque los navegadores piden un contexto seguro para la cámara, el micrófono y la pantalla.

**Si venías de la app de revisión de videos:** el esquema empieza de cero, así que borra la base y los archivos viejos una vez con `docker compose down -v`.

### Modelos

Van dentro de la imagen de la API, en `/models`, descargados y verificados con SHA-256 al construirla:

| Archivo | Para qué | Origen | Tamaño | Licencia |
|---|---|---|---|---|
| `ggml-small-q5_1.bin` | Transcribir (whisper.cpp) | `huggingface.co/ggerganov/whisper.cpp` | 190 MB | MIT |
| `pyannote-segmentation-3.0.onnx` | Detectar voz y cambios de hablante | `model.onnx` de `sherpa-onnx-pyannote-segmentation-3-0.tar.bz2`, en los releases `speaker-segmentation-models` de `k2-fsa/sherpa-onnx` | 5,9 MB | MIT |
| `campplus-zh-en.onnx` | Huella de voz de cada hablante | `3dspeaker_speech_campplus_sv_zh_en_16k-common_advanced.onnx`, en los releases `speaker-recongition-models` de `k2-fsa/sherpa-onnx` | 28 MB | Apache 2.0 |

| Archivo | SHA-256 |
|---|---|
| `ggml-small-q5_1.bin` | `ae85e4a935d7a567bd102fe55afc16bb595bdb618e11b2fc7591bc08120411bb` |
| `sherpa-onnx-pyannote-segmentation-3-0.tar.bz2` | `24615ee884c897d9d2ba09bb4d30da6bb1b15e685065962db5b02e76e4996488` |
| su `model.onnx` | `220ad67ca923bef2fa91f2390c786097bf305bceb5e261d4af67b38e938e1079` |
| `3dspeaker_speech_campplus_sv_zh_en_16k-common_advanced.onnx` | `53cab20ba8f2eb2f6e2d89ecc18e88ef3222169b61b4419cbc13666744a4574b` |

La API recibe sus rutas en `WHISPER_MODEL`, `DIARIZATION_SEGMENTATION_MODEL` y `DIARIZATION_EMBEDDING_MODEL`, que `compose.yaml` fija a `/models/...`.

### cgo

La separación de hablantes usa `github.com/k2-fsa/sherpa-onnx-go`, que enlaza las bibliotecas de sherpa-onnx y onnxruntime con cgo. Por eso:

- La API se compila con `CGO_ENABLED=1`. En macOS hace falta el compilador de las herramientas de línea de comandos de Xcode; el módulo `sherpa-onnx-go-macos` trae las bibliotecas y el binario las encuentra solo.
- La imagen se compila en la plataforma de destino, sin compilación cruzada. `docker build --platform linux/amd64` funciona desde una Mac con Apple Silicon, más lento porque emula.

## Trabajar en la web

Desde `web/`:

```sh
pnpm install
pnpm start
```

`pnpm start` sirve la web con recarga en caliente y reenvía `/api` a `http://localhost:8080`, así que usa la API real del stack (`make up`). Sin el stack, `pnpm start --mode mock` la sirve contra una API simulada con MSW que cumple el contrato: datos de ejemplo (personas ficticias), procesamiento por etapas y el SSE de Preguntar. En ese modo la URL elige la situación: `?mock=rich|sparse|empty` (datos reales, pocos o ninguno), `?auth=out` (sin sesión), `?delay=3000` (respuestas lentas) y `?fail=/meetings` (rutas que responden 500). Los videos y audios de ejemplo los genera `pnpm fixtures` con `ffmpeg` en `web/e2e/.media/` (fuera de git).

| Script | Qué hace |
|---|---|
| `pnpm api:types` | Genera los tipos y los límites del contrato desde `../contract/http.yaml` |
| `pnpm typecheck` | Tipos de TypeScript en modo estricto, también de las pruebas |
| `pnpm lint` | Biome: lint y formato |
| `pnpm test` | Vitest: la lógica pura y algunos componentes con MSW |
| `pnpm build` | Compila la web de producción en `dist/` |
| `pnpm e2e` | Playwright contra el stack levantado (ver abajo) |
| `pnpm e2e:mock` | Playwright contra la web con la API simulada, sin stack |
| `pnpm fixtures` | Genera los medios de ejemplo del modo mock |

### Pruebas en el navegador

Playwright necesita Google Chrome instalado (los códecs H.264 no vienen en el Chromium de Playwright) y `E2E_URL`.

- `pnpm e2e:mock` levanta la web en modo mock y corre `e2e/flow.spec.ts` (acceso, búsqueda, reproducción con la transcripción sincronizada, corrección de un fragmento, hablantes, clips, Preguntar, Pendientes, subida, grabación con dispositivos falsos, vistas de invitado) y `e2e/screens.spec.ts`, que captura cada pantalla a 375, 1440 y 2560 px con datos reales, pocos y ninguno, más los estados de carga, procesamiento y error, en `web/e2e/screenshots/` (fuera de git). Falla si una página desborda en horizontal.
- `E2E_URL=http://localhost:8080 pnpm e2e` corre contra el stack de `make up` con la web servida por Caddy: crea una cuenta, sube una grabación y abre la reunión. Usa la IA real, así que no se corre en `make check`.

## Probar la API sin la web

Con PostgreSQL arriba (`docker compose up -d --build --wait database`) y las variables de `.env` exportadas, `go run ./cmd/api` desde `api/` arranca la API. Un recorrido mínimo con curl:

```sh
curl -c jar -H 'Content-Type: application/json' -d '{"name":"Lucía Rivas","email":"lucia@example.com","password":"cuaderno-de-notas"}' http://localhost:8080/auth/signup
curl -b jar -F title=Revisión -F source=upload -F file=@reunion.mp4 http://localhost:8080/meetings
curl -b jar http://localhost:8080/meetings/1
curl -b jar http://localhost:8080/meetings/1/notes
curl -b jar -N -H 'Content-Type: application/json' -d '{"messages":[{"role":"user","content":"¿Qué se decidió?"}]}' http://localhost:8080/meetings/1/ask
```

`go run` necesita, además de las variables de `.env`, las rutas de los tres modelos; `make -C api models` los descarga en `api/.cache/`.

## Comprobar un cambio

`make check` levanta PostgreSQL, descarga una sola vez en `api/.cache/` los tres modelos (los mismos de la imagen, con su SHA-256) y corre en `api/`: `gofmt`, `go vet`, `staticcheck` y todas las pruebas con `-race -shuffle=on` y cobertura mínima por capa (ver [api.md](api.md), «Pruebas»). Después corre en `web/` la instalación con el lockfile, `pnpm api:types`, `pnpm typecheck`, `pnpm lint`, `pnpm test` y `pnpm build`. `make -C api mutation` mide la eficacia de las pruebas del dominio y de los casos de uso con gremlins.

## Convenciones

- Sin comentarios en el código: los nombres explican y el porqué va en la documentación.
- Sin valores por defecto de configuración: si falta una variable, el servicio falla al arrancar. `compose.yaml` y `.env` llevan solo infraestructura y secretos; las reglas de la aplicación son constantes del código.
- Cada hecho vive en un solo documento; los demás lo enlazan.
- `contract/http.yaml` se actualiza en el mismo cambio que las rutas; la prueba de contrato falla si divergen.
