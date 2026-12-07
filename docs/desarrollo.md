# Framenotes: desarrollo

Cómo se trabaja en el repositorio: carpetas, cómo levantarlo en local y qué se comprueba antes de entregar. Qué hace Framenotes está en [producto.md](producto.md); cómo encajan las partes, en [arquitectura.md](arquitectura.md); cómo está hecha la API, en [api.md](api.md).

## Carpetas

- `api/`: la API en Go. Guarda todo en PostgreSQL, procesa el video con ffmpeg, lo transcribe con whisper y habla con Claude.
- `contract/`: lo que se dicen la web y la API, en `http.yaml` (OpenAPI 3.1).
- `docs/`: qué hace Framenotes y cómo está hecha cada parte.
- `infra/caddy/`: el proxy, que sirve la web y reenvía `/api/*` a la API.
- `compose.yaml`: la API, el proxy y PostgreSQL.

## Levantarlo

1. Copia `.env.example` a `.env` y completa las claves vacías: `POSTGRES_PASSWORD` y `ANTHROPIC_API_KEY`.
2. Corre `make up`.
3. Crea tu cuenta de editor: `docker compose exec api /api create-editor tu@correo.com "Tu nombre"`. Imprime una contraseña aleatoria de 20 caracteres.
4. Abre <http://localhost:8080>.

`make down` lo apaga y `make logs` muestra los registros.

## Probar la API sin la web

Con PostgreSQL arriba (`docker compose up -d --build --wait database`) y las variables de `.env` exportadas, `go run ./cmd/api` desde `api/` arranca la API. Un recorrido mínimo con curl:

```sh
curl -c jar -H 'Content-Type: application/json' -d '{"email":"tu@correo.com","password":"..."}' http://localhost:8080/auth/login
curl -b jar -H 'Content-Type: application/json' -d '{"name":"Spot","client":"Café Andino"}' http://localhost:8080/projects
curl -b jar -F file=@video.mp4 http://localhost:8080/projects/1/versions
curl http://localhost:8080/reviews/<review_token>
```

## Comprobar un cambio

`make check` levanta PostgreSQL, descarga una sola vez el modelo de whisper de pruebas y corre en `api/`: `gofmt`, `go vet`, `staticcheck` y todas las pruebas con `-race -shuffle=on` y cobertura mínima por capa (ver [api.md](api.md), «Pruebas»). `make -C api mutation` mide la eficacia de las pruebas del dominio y de los casos de uso con gremlins.

## Convenciones

- Sin comentarios en el código: los nombres explican y el porqué va en la documentación.
- Sin valores por defecto de configuración: si falta una variable, el servicio falla al arrancar. `compose.yaml` y `.env` llevan solo infraestructura y secretos; las reglas de la aplicación son constantes del código.
- Cada hecho vive en un solo documento; los demás lo enlazan.
- `contract/http.yaml` se actualiza en el mismo cambio que las rutas; la prueba de contrato falla si divergen.
