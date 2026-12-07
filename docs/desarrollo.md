# Framenotes: desarrollo

Cómo se trabaja en el repositorio: carpetas, cómo levantarlo en local y qué se comprueba antes de entregar. Qué hace Framenotes está en [producto.md](producto.md); cómo encajan las partes, en [arquitectura.md](arquitectura.md); cómo está hecha la API, en [api.md](api.md).

## Carpetas

- `api/`: la API en Go. Guarda todo en PostgreSQL, procesa el video con ffmpeg, lo transcribe con whisper y habla con Claude.
- `web/`: la web en Angular 22, con pnpm. Cómo está hecha, en [web.md](web.md).
- `contract/`: lo que se dicen la web y la API, en `http.yaml` (OpenAPI 3.1).
- `docs/`: qué hace Framenotes y cómo está hecha cada parte.
- `infra/caddy/`: el proxy, que sirve la web y reenvía `/api/*` a la API. Su `Dockerfile` compila la web con Node 24 y pnpm en una etapa propia y copia el resultado a `/srv`, así que `make up` sirve la web real.
- `compose.yaml`: la API, el proxy y PostgreSQL. El contexto de construcción del proxy es la raíz del repositorio, filtrada por `.dockerignore`, para que el `Dockerfile` vea `web/`.

## Levantarlo

1. Copia `.env.example` a `.env` y completa las claves vacías: `POSTGRES_PASSWORD` y `ANTHROPIC_API_KEY`.
2. Corre `make up`.
3. Crea tu cuenta de editor: `docker compose exec api /api create-editor tu@correo.com "Tu nombre"`. Imprime una contraseña aleatoria de 20 caracteres.
4. Abre <http://localhost:8080>.

`make down` lo apaga y `make logs` muestra los registros.

## Trabajar en la web

Con el stack arriba (`make up`), desde `web/`:

```sh
pnpm install
pnpm start
```

`pnpm start` sirve la web con recarga en caliente en <http://localhost:4200> y reenvía `/api` a `http://localhost:8080` (`proxy.conf.json`), por lo que usa la API real. Los scripts de `web/`:

| Script | Qué hace |
|---|---|
| `pnpm api:types` | Genera los tipos y los límites del contrato en `src/app/core/contract/` desde `../contract/http.yaml` |
| `pnpm typecheck` | Tipos de TypeScript y plantillas con chequeo estricto de Angular, también de las pruebas |
| `pnpm lint` | Biome: lint y formato |
| `pnpm test` | Vitest: la lógica pura (`*.model.ts`, errores, rutas) |
| `pnpm build` | Compila la web de producción en `dist/web/browser` |
| `pnpm e2e` | Playwright contra el stack levantado (ver abajo) |

### Pruebas en el navegador

`pnpm e2e` recorre el flujo principal completo contra el stack de `make up` con la web servida por Caddy: acceso, proyecto, subida de la v1 con progreso, transcripción, link de revisión, comentario con dibujo con el dedo en un celular de 375 px, pedir cambios, tareas, v2, verificación, confirmación, asistente con citas y aprobación a 1440 px. Además prueba un video vertical, uno sin audio y uno dañado, y falla si el navegador registra algún error o advertencia en la consola. Guarda capturas de cada pantalla clave en `web/e2e/screenshots/` (fuera de git). Necesita Google Chrome instalado (los códecs H.264 no vienen en el Chromium de Playwright), `ffmpeg` y estas variables:

| Variable | Qué es |
|---|---|
| `E2E_URL` | Dirección del stack, por ejemplo `http://localhost:8080` |
| `E2E_EMAIL` y `E2E_PASSWORD` | Cuenta de editor creada con `create-editor` |
| `E2E_V1` y `E2E_V2` | Dos videos MP4 con voz; en el segundo, el cambio que pide el comentario del flujo (el logo, más grande y azul) |

```sh
cd web
E2E_URL=http://localhost:8080 E2E_EMAIL=... E2E_PASSWORD=... E2E_V1=... E2E_V2=... pnpm e2e
```

La prueba usa la IA real: genera las tareas, verifica y responde al asistente, así que no se corre en `make check`.

## Probar la API sin la web

Con PostgreSQL arriba (`docker compose up -d --build --wait database`) y las variables de `.env` exportadas, `go run ./cmd/api` desde `api/` arranca la API. Un recorrido mínimo con curl:

```sh
curl -c jar -H 'Content-Type: application/json' -d '{"email":"tu@correo.com","password":"..."}' http://localhost:8080/auth/login
curl -b jar -H 'Content-Type: application/json' -d '{"name":"Spot","client":"Café Andino"}' http://localhost:8080/projects
curl -b jar -F file=@video.mp4 http://localhost:8080/projects/1/versions
curl http://localhost:8080/reviews/<review_token>
```

## Comprobar un cambio

`make check` levanta PostgreSQL, descarga una sola vez el modelo de whisper de pruebas y corre en `api/`: `gofmt`, `go vet`, `staticcheck` y todas las pruebas con `-race -shuffle=on` y cobertura mínima por capa (ver [api.md](api.md), «Pruebas»). Después corre en `web/` la instalación con el lockfile, `pnpm api:types`, `pnpm typecheck`, `pnpm lint`, `pnpm test` y `pnpm build`. `make -C api mutation` mide la eficacia de las pruebas del dominio y de los casos de uso con gremlins.

## Convenciones

- Sin comentarios en el código: los nombres explican y el porqué va en la documentación.
- Sin valores por defecto de configuración: si falta una variable, el servicio falla al arrancar. `compose.yaml` y `.env` llevan solo infraestructura y secretos; las reglas de la aplicación son constantes del código.
- Cada hecho vive en un solo documento; los demás lo enlazan.
- `contract/http.yaml` se actualiza en el mismo cambio que las rutas; la prueba de contrato falla si divergen.
