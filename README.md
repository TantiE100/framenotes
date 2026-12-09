# Framenotes

Un agente que arma presentaciones. Le dices qué necesitas, le pasas tus documentos (PDF, DOCX, Markdown) y tus datos (CSV, XLSX), y arma la presentación completa: estructura, textos, gráficos conectados a los datos, diseño y notas del presentador. Después la ajustas conversando o sobre un elemento, la presentas, la descargas en PDF o PPTX o compartes un link. Usa plantillas incluidas o importadas desde PPTX y recuerda tus preferencias cuando las aceptas.

Ninguna cifra se inventa: cada número sale de una consulta a tus datos, de una fuente citada o de lo que escribiste.

## Levantarlo

1. Copia `.env.example` a `.env` y completa las claves vacías (`ANTHROPIC_API_KEY`, `DEMO_PASSWORD`, `POSTGRES_PASSWORD`).
2. `make up` levanta PostgreSQL, la API, el servicio de render y el proxy.
3. Abre <http://localhost:8080> y crea tu cuenta, o carga la cuenta demo con `make seed` (`demo@framenotes.local` con la contraseña de `DEMO_PASSWORD`).

`make check` corre formato, lint, tipos y tests de la API, el render y la web. `make evals` corre los evals del agente contra Claude.

## Partes

| Carpeta | Qué es |
|---|---|
| `api/` | API en Go: dominio, casos de uso, agente con Claude Opus 5.5 y herramientas, PostgreSQL |
| `web/` | Web en React 19 con Vite, TypeScript y `@ui-sdk/react` |
| `render/` | Servicio en Node que exporta a PDF (Chromium) y PPTX (pptxgenjs) con el mismo dibujo de diapositivas que la web |
| `contract/http.yaml` | Contrato OpenAPI 3.1 entre la web y la API, validado en los tests |
| `infra/caddy/` | Proxy que sirve la web y pasa `/api` a la API |

## Documentación

| Documento | Qué cuenta |
|---|---|
| [docs/producto.md](docs/producto.md) | Qué hace y para quién |
| [docs/criterios.md](docs/criterios.md) | Criterios de aceptación |
| [docs/dod.md](docs/dod.md) | Definición de terminado |
| [docs/arquitectura.md](docs/arquitectura.md) | Cómo encajan las partes, el agente y por qué cada herramienta |
| [docs/datos.md](docs/datos.md) | Esquema de la base de datos |
| [docs/api.md](docs/api.md) | Capas, rutas, errores y pruebas de la API |
| [docs/web.md](docs/web.md) | Cómo está hecha la web y qué hace cada pantalla |
| [docs/desarrollo.md](docs/desarrollo.md) | Cómo se trabaja, se prueba y se corren los evals |
