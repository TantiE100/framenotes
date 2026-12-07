# Framenotes · Desarrollo

Cómo se trabaja en el repositorio: carpetas, cómo levantarlo, la cuenta demo, los evals y qué se comprueba antes de entregar. Qué hace Framenotes está en [producto.md](producto.md); cómo encajan las partes, en [arquitectura.md](arquitectura.md); cómo está hecha la API, en [api.md](api.md); la web, en [web.md](web.md).

## Carpetas

- `api/`: la API en Go. Guarda todo en PostgreSQL, lee fuentes y datos, ejecuta el agente con Claude y pide las exportaciones a `render`.
- `render/`: el servicio de exportación en Node 24 con TypeScript, Playwright (Chromium headless shell) y `pptxgenjs`. Su `Dockerfile` compila la entrada `render.html` de la web y la sirve dentro del contenedor.
- `web/`: la web en React 19 con Vite, con pnpm. Tiene dos entradas: `index.html` (la app) y `render.html` (solo el renderizador de diapositivas, para `render`).
- `contract/`: lo que se dicen la web y la API, en `http.yaml` (OpenAPI 3.1).
- `evals/`: el set de evaluación del agente (casos, archivos y reportes).
- `docs/`: qué hace Framenotes y cómo está hecha cada parte.
- `infra/caddy/`: el proxy, que sirve la web y reenvía `/api/*` a la API.
- `compose.yaml`: `database`, `api`, `render` y `proxy`.

## Levantarlo

1. Copia `.env.example` a `.env` y completa las claves vacías: `POSTGRES_PASSWORD`, `ANTHROPIC_API_KEY` y `DEMO_PASSWORD` (la contraseña de la cuenta demo).
2. Corre `make up`.
3. Abre <http://localhost:8080> y crea tu cuenta, o carga la cuenta demo con `make seed`.

`make down` lo apaga y `make logs` muestra los registros.

**Si venías de las notas de reuniones:** el esquema empieza de cero, así que borra la base y los archivos viejos una vez con `docker compose down -v`.

## Cuenta demo

`make seed` crea la cuenta demo para la defensa y las capturas: `demo@framenotes.app` con la contraseña de `DEMO_PASSWORD`, que el Makefile le pasa por la entrada estándar a `docker compose exec -T api /api seed`. Si la cuenta ya existe, la borra con todo lo suyo y la vuelve a crear, así siempre queda igual. No llama a Claude: las presentaciones son JSON incrustados en `api/internal/seed/`, generados una vez con el agente real y revisados a mano, que también usa `GET /examples`. Todas las personas, empresas e instituciones son ficticias.

| Contenido | Detalle |
|---|---|
| Cuenta | «Demo Framenotes», plantilla favorita Ejecutiva |
| «Resultados de ventas 2026» | Ejecutiva, 11 diapositivas con gráficos, cifra destacada, tabla y notas; fuente `plan-comercial.pdf` (5 páginas) y tabla `ventas.xlsx` (12 000 filas, 3 hojas) con hallazgos; conversación con 4 respuestas, pasos, una preferencia aceptada y una oferta pendiente; historial de 9 revisiones del agente y del usuario; link compartido activo |
| «Defensa del proyecto de grado» | Académica, 12 diapositivas con citas a `perfil-proyecto.docx` (con páginas) |
| «Propuesta: app de reservas para canchas» | Propuesta, 9 diapositivas con imágenes subidas e íconos |
| «Encuesta de satisfacción 2026» | Informe de datos, 10 diapositivas sobre `encuesta.csv` (1 200 respuestas): barras, torta, línea y dispersión |
| «Clase: introducción a la estadística» | Clase, 14 diapositivas con secciones, citas y una tabla escrita |
| «Inducción Instituto Ejemplo» | Plantilla propia importada de `instituto.pptx` (logo, paleta y Montserrat con Open Sans) |
| Preferencias | Seis, en las cuatro categorías, dos con la presentación donde se aceptaron |
| Plantillas propias | «Instituto Ejemplo» (desde PPTX) y «Ventas · directorio» (guardada desde una presentación) |

## Evals

`make evals` corre el set de `evals/` contra Claude con `go run ./cmd/evals` desde `api/`: levanta una base nueva, crea cada caso con los casos de uso reales (fuentes, tablas y presentación de partida), ejecuta la respuesta del agente y aplica los chequeos de [arquitectura.md](arquitectura.md#evals). `make evals CASE=edit-two-columns` corre uno solo. Usa la clave de `.env` y cuesta unos 4 USD por corrida completa, así que no está en `make check`.

Cada caso es un YAML:

```yaml
id: data-growth-by-region
kind: data
request: Muestra cuánto creció cada región en 2026 frente a 2025.
files: [ventas.xlsx]
template: executive
expect:
  slides: {min: 1, max: 3}
  figures:
    - {label: Norte 2026, value: 1225417.71, tolerance: 0.5}
    - {label: variación Norte, value: 13.21, tolerance: 0.05}
  chart: {categories: [Centro, Norte, Occidente, Sur], series: ["2025", "2026"]}
  unbacked_numbers: 0
judge:
  - El título dice qué región creció más.
```

El reporte queda en `evals/reports/<fecha>.json` (por caso: chequeos con `pass` y detalle, juez con su razón, tiempo, tokens y costo) y en `evals/reports/latest.md`, una tabla por tipo con el puntaje y el total.

**Puntaje actual:** pendiente de la primera corrida con la API implementada. Se actualiza en este documento con cada corrida que se entregue.

## Trabajar en la web

Desde `web/`:

```sh
pnpm install
pnpm start
```

`pnpm start` sirve la web con recarga en caliente y reenvía `/api` a `http://localhost:8080`, así que usa la API real del stack (`make up`). Sin el stack, `pnpm start --mode mock` la sirve contra una API simulada con MSW que cumple el contrato, con la generación en streaming guionada. La URL elige la situación: `?mock=rich|sparse|empty`, `?auth=out`, `?delay=3000` y `?fail=/presentations`.

| Script | Qué hace |
|---|---|
| `pnpm api:types` | Genera los tipos y los límites del contrato desde `../contract/http.yaml` |
| `pnpm typecheck` | Tipos en modo estricto, también de las pruebas |
| `pnpm lint` | Biome: lint y formato |
| `pnpm test` | Vitest: lógica pura, el renderizador con cada diseño de cada plantilla y textos cortos, largos y vacíos |
| `pnpm build` | Compila las dos entradas en `dist/` |
| `pnpm e2e` | Playwright contra el stack levantado |
| `pnpm e2e:mock` | Playwright contra la web con la API simulada |

## Trabajar en render

Desde `render/`: `pnpm install`, `pnpm test` (Vitest: conversión de medidas a puntos, armado del PPTX y metadatos del PDF) y `pnpm start` con `PORT` y `RENDER_PAGE_DIR` apuntando a `../web/dist` después de `pnpm build` en la web. `pnpm e2e` (con las mismas variables y, si no hay Chromium de Playwright, `CHROMIUM_CHANNEL=chrome`) levanta el servicio, exporta una presentación de prueba (`e2e/deck.json`) a PDF y PPTX en `out/` y comprueba páginas, metadatos, textos editables, notas e imágenes; `soffice --convert-to pdf out/deck.pptx` sirve para compararlo a ojo contra el PDF.

## Probar la API sin la web

Con el stack arriba (`make up`), un recorrido mínimo con curl:

```sh
curl -c jar -H 'Content-Type: application/json' -d '{"name":"Ana Prueba","email":"ana@example.com","password":"diapositivas-2026"}' http://localhost:8080/api/auth/signup
curl -b jar -F file=@ventas.xlsx http://localhost:8080/api/uploads
curl -b jar -H 'Content-Type: application/json' -d '{"prompt":"Resultados de ventas 2026 para el directorio","template_id":2,"uploads":[{"upload_id":1,"sheet":"Ventas"}]}' http://localhost:8080/api/presentations
curl -b jar -N http://localhost:8080/api/presentations/1/runs/1/events
```

## Comprobar un cambio

`make check` levanta PostgreSQL y corre:

- en `api/`: `gofmt`, `go vet`, `staticcheck` y todas las pruebas con `-race -shuffle=on` y la cobertura mínima por capa ([api.md](api.md#pruebas));
- en `render/`: instalación con el lockfile, `pnpm typecheck`, `pnpm lint` y `pnpm test`;
- en `web/`: instalación con el lockfile, `pnpm api:types`, `pnpm typecheck`, `pnpm lint`, `pnpm test` y `pnpm build`.

`make -C api mutation` mide la eficacia de las pruebas del dominio y de los casos de uso con gremlins.

## Convenciones

- Sin comentarios en el código: los nombres explican y el porqué va en la documentación.
- Sin valores por defecto de configuración: si falta una variable, el servicio falla al arrancar. `compose.yaml` y `.env` llevan solo infraestructura y secretos; las reglas de la aplicación son constantes del código.
- Cada hecho vive en un solo documento; los demás lo enlazan.
- `contract/http.yaml` se actualiza en el mismo cambio que las rutas; la prueba de contrato falla si divergen.

## Estado de la API al cierre

- La semilla es código Go: un modelo guionado (`seed.Script`) maneja la caja de herramientas real, así que las cifras de las presentaciones demo están verificadas. Los ejemplos de `/examples` son estáticos (`seed.Examples`).
- El servicio `render` se llama con `POST {RENDER_URL}/pdf` y `/pptx`, cuerpo `{title, author, theme, slides, images}` con las imágenes como data URL por id de recurso; la respuesta es el archivo.
- La cobertura se mide con un perfil unido de todos los paquetes (`-coverpkg=./internal/...`), tomando el máximo por bloque.
- Las pruebas inyectan fallos de base de datos (`testsupport.Faults`) y relajan los límites de tasa (`RelaxedLimits`) solo en el entorno de pruebas.
- Dos hojas del mismo Excel necesitan dos subidas, porque adjuntar mueve el archivo.
- Las evals (`make evals`, `api/evals/cases.json`, 8 casos) requieren una `ANTHROPIC_API_KEY` válida; la clave de este entorno devolvió 401, así que no hay puntaje registrado.
