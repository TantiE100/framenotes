# Framenotes · Arquitectura

Cómo se reparte el sistema, cómo es una presentación por dentro, cómo trabaja el agente, cómo se leen los datos y las fuentes, cómo se importan las plantillas, cómo se exporta y cómo se guarda todo. Qué hace el producto está en [producto.md](producto.md); cómo está hecha la API por dentro, en [api.md](api.md); la web, en [web.md](web.md); los pedidos y respuestas, en [`../contract/http.yaml`](../contract/http.yaml); cómo se corre y se comprueba, en [desarrollo.md](desarrollo.md).

## Visión general

```
Navegador ──HTTP──▶ Caddy ──/api──▶ API (Go) ──▶ PostgreSQL
                      │                 ├──▶ Claude (Anthropic)
                 web (React)            ├──▶ pdftotext (poppler)
                                        ├──▶ render (Node + Chromium) ──▶ PDF y PPTX
                                        └──▶ archivos (volumen)
```

| Parte | Qué hace |
|---|---|
| Web (React) | Pide, muestra y edita. Dibuja cada diapositiva con su renderizador propio (editor, presentar, invitado, miniaturas). No decide nada: permisos en `can`, límites en `GET /limits`. Está en [web.md](web.md). |
| API (Go) | Guarda todo, aplica las reglas, lee fuentes y datos, ejecuta el agente con Claude, versiona cada cambio, importa plantillas y pide las exportaciones. Es la única que toca la base, los archivos y Claude. |
| Render (Node) | Servicio interno sin estado: abre el **mismo renderizador de la web** en Chromium headless y devuelve el PDF o el PPTX de una presentación que le envía la API. No ve la base ni los archivos. |
| PostgreSQL | Cuentas, presentaciones, diapositivas, historial, fuentes con su índice de búsqueda, filas de los datos, conversaciones del agente, plantillas y preferencias. |
| Volumen de archivos | Subidas en espera, originales de los datos, imágenes, logos y exportaciones. |
| Caddy | Sirve la web y reenvía `/api` a la API. |

Todo corre en Docker con `compose.yaml`: `database`, `api`, `render` y `proxy`. `render` vive en una red interna que solo comparte con `api`.

## Stack y por qué

| Pieza | Elección | Por qué |
|---|---|---|
| Frontend | React 19 con `@ui-sdk/react` | Lo decide [web.md](web.md). |
| Backend | Go, arquitectura hexagonal | El código actual: un binario, concurrencia simple para el agente y las colas, tipado estricto para las reglas. |
| Base | PostgreSQL 17 con `unaccent` y `pg_trgm` | Diapositivas en JSONB con transacciones por paso, búsqueda sin tildes, búsqueda de texto completo en las fuentes y consultas sobre los datos, sin otro servicio. |
| IA | Claude Opus 5.5 (`claude-opus-5-5`), esfuerzo `low`, pensamiento adaptativo | Medido: genera 10 diapositivas en 56 s por 0,20 USD; con esfuerzo `medium` tardó 128 s (ver [Generación](#generación-inicial)). |
| PDF | `pdftotext` de poppler | Texto por página separado con `\f`, 20 a 30 ms por documento de 5 páginas; ya está en Debian. |
| DOCX | `archive/zip` y `encoding/xml` | Sin dependencias; lee los saltos de página que guarda Word. |
| Excel | `github.com/xuri/excelize/v2` | Go puro, lee hojas y valores; 12 000 filas en 389 ms. |
| Exportar | Chromium (Playwright) y `pptxgenjs` en un servicio Node | El PDF sale del mismo renderizador de la web, así que es idéntico; el PPTX se arma con las cajas medidas de ese mismo render. Ver [Exportar](#exportar). |

Se descartaron: **DuckDB** (cgo, extensiones que se descargan en tiempo de ejecución y otro motor que mantener; PostgreSQL responde en 3 a 20 ms con 50 000 filas), **embeddings** (otro proveedor y otra clave; las fuentes de un pedido típico entran enteras en el contexto y el resto lo resuelve la búsqueda de texto completo) y **escribir el OOXML a mano en Go** (`pptxgenjs` ya resuelve notas, tablas, imágenes y viñetas, y Chromium hace falta igual para el PDF).

## Acceso

- **Cuenta:** registro con nombre, correo y contraseña (de 8 caracteres a 72 bytes, el límite de bcrypt). Correo único sin distinguir mayúsculas.
- **Sesión:** cookie `HttpOnly` y `SameSite=Lax` con un token aleatorio de 32 bytes cuyo hash SHA-256 se guarda en `session`. Dura 30 días; salir la revoca.
- **Dueño:** todo lo de una presentación (diapositivas, fuentes, datos, conversación, historial, exportaciones) se busca siempre junto con la cuenta de la sesión. Lo de otra cuenta responde `404` con el mismo código que si no existiera (`presentation_not_found`), y la plantilla o preferencia de otro, `template_not_found` o `preference_not_found`.
- **Invitado:** un token de 32 bytes en base64url en la ruta `/shared/{token}`. Solo lee las diapositivas, el tema y las imágenes de esa presentación: nunca fuentes, datos, conversación, historial ni la fórmula de una cifra. Desactivar el link borra el token; activarlo de nuevo crea otro, así el anterior deja de funcionar ([CA13.3](criterios.md)).
- **Mientras trabaja el agente:** los cambios del usuario a esa presentación responden `409 agent_running`; leer, exportar y presentar siguen funcionando.

## Modelo de documento

### Presentación, diapositiva y elementos

Una presentación es una lista ordenada de 1 a 40 diapositivas con su **tema** (copia del de su plantilla). Cada diapositiva tiene un **diseño** y sus **elementos**; la posición de cada elemento la decide el diseño de la familia de la plantilla, no se guarda. Así cambiar de plantilla o de diseño nunca deja cajas sueltas, y el PDF y el PPTX salen de la misma geometría.

| Diseño (`layout`) | Ranuras (`slot`) y tipos de elemento admitidos |
|---|---|
| `cover` | `title` (título), `subtitle` (texto), `image` (imagen, opcional) |
| `section` | `title`, `subtitle` (opcional), `icon` (opcional) |
| `title_text` | `title`, `body` (viñetas o texto), `icon` (opcional) |
| `two_columns` | `title`, `left` y `right` (viñetas, texto, gráfico, cifra o imagen) |
| `chart` | `title`, `chart` (gráfico), `caption` (texto, opcional) |
| `stat` | `title`, `stat` (cifra destacada), `body` (viñetas o texto, opcional) |
| `table` | `title`, `table` (tabla), `caption` (opcional) |
| `quote` | `quote` (cita), `icon` (opcional) |
| `image` | `title`, `image`, `caption` (opcional) |
| `closing` | `title`, `subtitle` (opcional), `body` (opcional) |

| Elemento (`type`) | Campos | Límites |
|---|---|---|
| `title` | `text` | 1 a 80 caracteres |
| `text` | `text` | hasta 400 caracteres (`caption`: 160) |
| `bullets` | `heading` (opcional), `items[]` | 1 a 6 viñetas de hasta 120 caracteres; `heading` hasta 60 |
| `chart` | `chart_type` (`bar`, `bar_horizontal`, `line`, `area`, `pie`, `scatter`), `query`, `category` (el grupo del eje x), `series` (el segundo grupo o nada), `unit`, `data` (calculado), `status` | hasta 24 categorías y 6 series; `pie`, una medida y hasta 8 porciones; `scatter`, dos medidas (x e y) |
| `stat` | `figure` (clave de una cifra), `label`, `comparison` (texto opcional) | `label` hasta 80 caracteres; `comparison` hasta 120 |
| `table` | `query` o nada; `header` y `rows` (con consulta los llena la API; sin ella los escribe el usuario), `status` | hasta 12 filas y 6 columnas, celdas de hasta 60 caracteres |
| `quote` | `text`, `author` | 1 a 300 y hasta 80 caracteres |
| `image` | `asset_id`, `alt` | `alt` de 1 a 160 caracteres |
| `icon` | `name` | uno del catálogo de 80 íconos de Lucide (constante del dominio, publicado en `GET /limits`) |

Cada elemento tiene un id `eN` estable dentro de su diapositiva; la selección y las ediciones lo usan. Cada diapositiva guarda además:

- **`notes`:** las notas del presentador, de 0 a 2000 caracteres (las que escribe el agente, de 40 a 1200).
- **`figures`:** las cifras que salen de los datos, con su fórmula (una o dos consultas y una operación), su formato, su valor, el texto con que se muestra y la explicación en español. Un texto las cita con la marca `{{f3}}`; la web la dibuja con `figures.f3.text` y al pasar el cursor muestra `explanation` ([CA8.4](criterios.md)).
- **`citations`:** de qué fuente y página salió cada afirmación (`source_id`, `page` o `section`, `quote`, `claim`). La web las muestra bajo las notas ([CA3.3](criterios.md)).
- **`review`:** avisos que piden revisar la diapositiva: una fuente o una tabla quitadas, una columna que ya no está, un texto que no cabe, un dato pendiente.

Ejemplo de `slide.content`:

```json
{
  "elements": [
    {"id": "e1", "type": "title", "slot": "title", "text": "Norte lidera el crecimiento"},
    {"id": "e2", "type": "chart", "slot": "chart", "chart_type": "bar", "category": "region", "series": "fecha", "unit": "Bs", "status": "ok",
     "query": {"dataset_id": 7, "filters": [], "group_by": [{"column": "region", "bucket": null}, {"column": "fecha", "bucket": "year"}],
               "measures": [{"column": "total_bs", "aggregate": "sum"}], "order_by": [{"output": 0, "direction": "asc"}], "limit": null},
     "data": {"categories": ["Centro", "Norte", "Occidente", "Sur"],
              "series": [{"name": "2025", "values": [1067787.73, 1082418.31, 1107583.2, 1089467.64]},
                         {"name": "2026", "values": [1161630.8, 1225417.71, 1187952.4, 1040035.55]}],
              "measure_label": "Suma de Total (Bs)",
              "source_label": "ventas.xlsx · Ventas · suma de Total (Bs) por Región y año"}},
    {"id": "e3", "type": "text", "slot": "caption", "text": "El Norte vendió {{f1}} en 2026, {{f2}} más que en 2025."}
  ],
  "figures": {
    "f1": {"text": "Bs 1 225 418", "value": 1225417.71, "status": "ok",
           "explanation": "Suma de Total (Bs) en ventas.xlsx · Ventas donde Región es Norte y Fecha está en 2026",
           "format": {"style": "currency", "decimals": 0, "scale": "one", "unit": "Bs"},
           "formula": {"op": "value", "operands": [
             {"dataset_id": 7, "filters": [{"column": "region", "op": "eq", "values": ["Norte"]}, {"column": "fecha", "op": "between", "values": ["2026-01-01", "2026-12-31"]}],
              "group_by": [], "measures": [{"column": "total_bs", "aggregate": "sum"}], "order_by": [], "limit": null}]}},
    "f2": {"text": "13,2 %", "value": 13.21, "status": "ok",
           "explanation": "Variación de la suma de Total (Bs) del Norte entre 2025 y 2026",
           "format": {"style": "percent", "decimals": 1, "scale": "one", "unit": null},
           "formula": {"op": "pct_change", "operands": ["(la consulta de f1 con 2025)", "(la consulta de f1)"]}}
  },
  "notes": "El Norte creció por la ruta de Montero, abierta en marzo.",
  "citations": [{"id": "c1", "source_id": 4, "source_name": "plan-comercial.pdf", "page": 3, "section": null, "quote": "Se abrió una ruta semanal en Montero desde marzo", "claim": "La ruta de Montero se abrió en marzo"}],
  "review": []
}
```

La forma exacta de cada campo está en el contrato (`Slide`, `Element`, `Figure`, `DataQuery`).
POST /presentations/{id}/runs ─▶ agent_run (running) ─▶ cola «agent»
                                        │
            ┌───────────────────────────┴───────────────────────────┐
            │ Claude en streaming con herramientas (esfuerzo low)   │
            │   texto ─────────────────────────────▶ evento text    │
            │   cada tool_use al cerrarse su bloque:                 │
            │     validar esquema ─▶ validar reglas ─▶ aplicar       │
            │     (transacción) ─▶ eventos step, slide…              │
            │     error ─▶ tool_result con is_error y el motivo      │
            │   stop_reason tool_use ─▶ siguiente vuelta             │
            └───────────────────────────┬───────────────────────────┘
                                        ▼
                     completed · awaiting_confirmation · cancelled · failed
```

- **Herramientas apenas se cierran:** la API ejecuta cada `tool_use` en cuanto llega su `content_block_stop`, sin esperar el fin de la respuesta. Medido: sin esto las 10 diapositivas llegaban juntas a los 56 s; con esto aparecen una cada 2 a 3 s desde los 21 s.
- **Validación en dos capas:** forma (el JSON contra el esquema de la herramienta, en `outbound/anthropic`) y reglas (en `domain`: diseño y ranuras, límites de texto, consultas que compilan, cifras con origen, permisos de la herramienta en esta respuesta). Si algo no cumple, nada se aplica y Claude recibe un `tool_result` con `is_error` y el motivo en español; corrige en la vuelta siguiente. Medido: de 1 a 4 rechazos por presentación, todos corregidos en el siguiente intento.
- **Límites de la respuesta:** 40 vueltas y 5 minutos; al pasarse, la respuesta termina como fallida y conserva lo hecho.
- **Detener:** cancela el contexto de la respuesta; lo guardado queda, la respuesta pasa a `cancelled` con el texto escrito hasta ahí.
- **Fallo controlado:** si Claude no responde, rechaza el pedido sin respaldo o devuelve algo inválido tres veces seguidas, la respuesta pasa a `failed` con el motivo en español y lo ya hecho queda. «Reintentar» crea una respuesta nueva que recibe la presentación actual y, en una generación, el esquema con las diapositivas que faltan.
- **Al reiniciar la API:** las respuestas en `running` pasan a `failed` con «La respuesta se interrumpió porque el servidor se reinició.».

### Llamada a Claude

| Parámetro | Valor | Por qué |
|---|---|---|
| Modelo | `claude-opus-5-5` | El de mejor calidad; cumple el tiempo con esfuerzo bajo. |
| Esfuerzo | `low` | 56 s y 0,20 USD frente a 128 s y 0,45 USD con `medium`, que no cumple los 2 minutos. |
| Pensamiento | adaptativo, `display` omitido | En Opus 5.5 no se puede apagar; no se muestra al usuario. |
| Respaldo | `fallbacks: "default"` con la beta `server-side-fallback-2026-07-01` | Si Claude rechaza por políticas, el modelo de respaldo responde en la misma llamada. |
| Herramientas estrictas | Solo `create_slide` y `update_slide` | Medido: la API rechaza más de 16 parámetros con unión entre las herramientas estrictas y una gramática total demasiado grande con las cuatro estrictas. Las demás se validan igual en el dominio. |
| Salida | 32 000 tokens por vuelta, en streaming | Margen para varias diapositivas por vuelta. |
| Reintentos del SDK | 2 | Los del SDK; la API no agrega otro bucle. |

Las respuestas en paralelo (una llamada por diapositiva después del esquema) se midieron y se descartaron: 43 a 49 s, pero 0,62 a 0,72 USD porque cada llamada escribe su propia caché, más rechazos y menos coherencia entre diapositivas.

### Contexto y caché

```
tools                       (fijo)
system 1  reglas del agente (fijo)
system 2  preferencias      (cambia cuando el usuario las cambia)        ◀ cache_control
system 3  fuentes y datos   (cambia cuando cambian fuentes o datos)      ◀ cache_control
messages  presentación actual, últimos 20 mensajes, pedido y selección   ◀ caché automática
```

- **Reglas:** español; respuestas de hasta 4 oraciones sin títulos ni listas largas (medido: sin esta regla, la respuesta a un pedido imposible ocupó 15 renglones con títulos en negrita); no inventar cifras; marcar «[Pendiente: …]» lo que falte ([CA5.4](criterios.md)); solo cambiar lo pedido; si el pedido reemplaza más de tres diapositivas, describir el cambio y llamar a `ask_confirmation`; si es imposible o fuera de alcance (video, audio, imágenes generadas), decirlo y ofrecer una alternativa ([CA7.6](criterios.md)); citar fuente y página.
- **Fuentes:** si el texto de todas las fuentes suma hasta 40 000 tokens, entra entero con marcas `[nombre · p. 3]`; si no, entra el resumen y el índice de cada fuente y el agente usa `search_sources` y `read_source`.
- **Datos:** por tabla, su id, nombre, hoja, filas y, por columna, clave, etiqueta, tipo y un resumen (valores distintos de las de texto, mínimo y máximo de las numéricas y de las fechas).
- **Presentación actual:** el JSON de cada diapositiva con su id y posición, las cifras ya resueltas y el tema.
- **Selección ([CA7.2](criterios.md)):** si el usuario seleccionó un elemento, el mensaje lo nombra («el gráfico e2 de la diapositiva 4») y pide aplicar el cambio ahí.
- **Conversación:** cada respuesta es una conversación nueva con Claude; de las anteriores entran solo los textos del usuario y del agente. La presentación actual es la verdad, así no se reenvían bloques de pensamiento de otra conversación.

### Herramientas

| Herramienta | Qué hace | Paso que ve el usuario |
|---|---|---|
| `read_source` | Devuelve el texto de páginas de una fuente | «Leyó informe.pdf, páginas 2 a 4» |
| `search_sources` | Búsqueda de texto completo; 8 pasajes con fuente y página | «Buscó "metas por región" en las fuentes» |
| `query_data` | Ejecuta una consulta (filtros, agrupación, medidas, orden, límite) y devuelve un id de consulta y cada cifra con su id de valor | «Consultó Ventas: total por región en 2026» |
| `calculate` | Variación porcentual, diferencia, razón, participación o suma entre ids de valores; devuelve un id de valor | «Calculó la variación del Norte» |
| `set_outline` | Fija el esquema (título y, por diapositiva, título, diseño y resumen) y las preferencias que aplica | «Propuso un esquema de 10 diapositivas» |
| `create_slide` | Crea una diapositiva en una posición | «Creó la diapositiva 3» |
| `update_slide` | Reemplaza diseño, textos, elementos o notas de una diapositiva | «Cambió la diapositiva 4» |
| `set_layout` | Cambia el diseño y reacomoda los elementos con la regla del dominio | «Pasó la diapositiva 4 a dos columnas» |
| `move_slide` | Mueve una diapositiva | «Movió la diapositiva 7 a la posición 3» |
| `delete_slides` | Borra diapositivas | «Borró las diapositivas 8 y 9» |
| `apply_template` | Cambia la plantilla de la presentación | «Aplicó la plantilla Ejecutiva» |
| `propose_preference` | Ofrece recordar una preferencia con su texto exacto y su categoría | Ficha «¿Recordar…?» |
| `ask_confirmation` | Termina la respuesta esperando la confirmación del usuario, con el resumen de lo que cambiaría | «Espera tu confirmación» |
| `suggest_next` | Hasta 3 pedidos sugeridos para seguir | Sugerencias bajo el chat |

Los gráficos y las tablas de datos son elementos de `create_slide` y `update_slide` que referencian un id de consulta de `query_data`: la API copia la consulta al elemento y calcula `data`. La cifra destacada referencia un id de valor. Las imágenes referencian un `asset_id` subido por el usuario. Así ninguna cifra de un gráfico la escribe Claude.

**Reglas por herramienta en una respuesta:**

- `set_outline` solo en una generación y una vez; `create_slide` no puede pasar de 40 diapositivas.
- Sin confirmación, una respuesta puede cambiar o borrar hasta 3 diapositivas existentes; la cuarta devuelve el error que pide `ask_confirmation` ([CA7.4](criterios.md)). La respuesta que nace de «Confirmar» no tiene ese tope.
- `propose_preference` una vez por respuesta, con texto de 3 a 200 caracteres que no repita una preferencia guardada (comparadas sin mayúsculas ni tildes).

### Cifras sin invento

Toda cifra de un texto que escribe el agente tiene que tener origen; lo comprueba el dominio en Go, sin IA, antes de aplicar la herramienta:

1. Lee los números del texto en formato español: `1 225 418`, `1.225.418`, `6,5 %`, `Bs 4,6 millones`, `13 mil`, con sus decimales y su escala.
2. Los compara contra los valores de origen, con la tolerancia del redondeo que se ve (`4,6 millones` acepta de 4 550 000 a 4 650 000):
   - valores de `query_data` y `calculate` de esta respuesta y cifras ya guardadas en la presentación: el número se cambia por una marca `{{fN}}` con su fórmula y el formato que usó el agente;
   - números del texto de las fuentes: se agrega la cita con su página si el agente no la puso;
   - números del pedido, de la conversación y de los valores de texto de las tablas («Café molido 500 g»).
3. Se ignoran los años de 1900 a 2100 y los enteros del 0 al 12 sin decimales (órdenes, conteos en prosa).
4. Un número sin origen rechaza la herramienta: «Cifras sin origen [1,8] en "…": usa un valor de query_data o calculate, o una cifra de las fuentes».

Medido en las corridas: el verificador rechazó «1,8 puntos» (una resta que el agente hizo de cabeza; la corrigió con `calculate`) y tuvo falsos positivos con «500 g» y «750 ml», nombres de productos, que el paso 2 ahora acepta.

### Generación inicial

1. El usuario envía el pedido con sus archivos y su plantilla; `POST /presentations` crea la presentación con su primera diapositiva vacía en `cover`, adjunta las fuentes y los datos y encola la respuesta de tipo `generate`.
2. El agente consulta los datos y lee las fuentes (varias llamadas en paralelo en una misma vuelta), calcula las cifras derivadas y llama a `set_outline`: la web dibuja los esqueletos con sus títulos ([CA5.1](criterios.md)).
3. Crea las diapositivas en orden con `create_slide`; cada una aparece al cerrarse su bloque.
4. Termina con un texto breve que dice qué hizo y qué preferencias aplicó ([CA10.3](criterios.md)), y `suggest_next`.

Sin cantidad en el pedido, de 6 a 12 diapositivas; con cantidad, esa ([CA5.2](criterios.md)). Con datos, al menos un gráfico o una cifra destacada ([CA5.3](criterios.md)). La portada vacía se reemplaza con la primera `create_slide` en la posición 1.

**Tiempos medidos** con la API real, el pedido «resultados de ventas de 2026 frente a 2025 y al plan comercial, unas 10 diapositivas», un PDF de 5 páginas y un Excel de 12 000 filas, en `claude-opus-5-5`:

| Estrategia | Esfuerzo | Esquema | Primera diapositiva | Total | Rechazos | Costo |
|---|---|---|---|---|---|---|
| Un bucle, herramientas al cerrar el bloque (**elegida**) | low | 17,8 s | 20,7 s | 55,7 s (10 diapositivas) | 1 | 0,20 USD |
| Un bucle, herramientas al final de cada vuelta | low | 26,6 s | 56,2 s | 68,1 s (10) | 1 | 0,24 USD |
| Un bucle | medium | 58,8 s | 62,3 s | 127,7 s (10) | 2 | 0,45 USD |
| Esquema y luego una llamada por diapositiva en paralelo | low | 29,5 a 35,5 s | 33,4 a 40,7 s | 43,2 a 49,1 s (10 y 11) | 2 a 4 | 0,62 a 0,72 USD |

Las cifras de las diapositivas coincidieron con un cálculo independiente en Python; el agente marcó «[Pendiente: metas numéricas 2027]» y «[Pendiente: % de ventas con descuento]», que no estaban en las fuentes ni en los datos.

**Ediciones medidas** sobre la presentación generada:

| Pedido | Tiempo | Diapositivas cambiadas | Costo |
|---|---|---|---|
| «La diapositiva 4 en dos columnas: a la izquierda las regiones que cumplieron su meta y a la derecha las que no» | 22,8 s | solo la 4 | 0,09 USD |
| «En el gráfico de la diapositiva 3 compara solo el Norte y el Sur» | 14,9 s | solo la 3 | 0,06 USD |
| «Hazme un video de esta presentación con narración» | 7,6 a 11,8 s | ninguna; explicó que no puede hacer video ni audio y ofreció convertir las notas en un guion de narración | 0,05 USD |

### Eventos en streaming

`GET /presentations/{id}/runs/{runId}/events` responde con Server-Sent Events. Al conectarse llega `snapshot` con el estado completo de la respuesta (texto, pasos, esquema, diapositivas tocadas); después, los eventos en vivo. Si la conexión se corta, la web vuelve a conectarse y recibe otro `snapshot`. Cada 15 s llega un comentario `: ping`. La forma de cada evento está en el contrato.

| Evento | Cuándo |
|---|---|
| `snapshot` | Al conectarse |
| `text` | Cada fragmento del texto del agente |
| `step` | Un paso empieza, termina o falla |
| `outline` | El esquema de una generación |
| `slide` | Una diapositiva creada, cambiada, movida o borrada, con la diapositiva entera y el número de revisión |
| `presentation` | Cambió el título, la plantilla o el tema |
| `offer` | El agente ofrece recordar una preferencia |
| `confirmation` | El agente espera confirmación |
| `suggestions` | Pedidos sugeridos |
| `done` | La respuesta terminó: completada, cancelada o esperando confirmación |
| `error` | La respuesta falló; lo hecho queda |

Un centro de eventos en memoria (`platform/events`) reparte los eventos de cada respuesta a sus suscriptores; lo persistente (pasos, mensajes, diapositivas) está en la base, así el `snapshot` se arma siempre desde ahí.

### Preferencias

- **Se guardan** en `preference`: categoría (`language_tone`, `content`, `design`, `charts`), texto de 3 a 200 caracteres, la presentación donde se aceptó (si vino de una oferta) y fechas. La plantilla favorita es `account.favorite_template_id`. Hasta 50 por cuenta.
- **Entran al contexto** como el bloque 2 del sistema, con su id: «Preferencias del usuario (aplícalas salvo que el pedido diga otra cosa en esta presentación)». En `set_outline` el agente informa los ids que aplicó, que la web muestra como fichas.
- **El agente las propone** con `propose_preference` cuando el usuario corrige algo con forma de regla general («sin emojis», «máximo cuatro viñetas»). Queda una oferta `pending`; «Recordar» la convierte en preferencia y «No» la descarta ([CA10.2](criterios.md)). Solo el usuario las crea, cambia o borra.
- **Rigen desde la respuesta siguiente**, porque cada respuesta lee el bloque 2 actual ([CA10.4](criterios.md)). Un pedido explícito manda en su presentación porque queda en esa conversación, que entra en cada respuesta siguiente ([CA10.5](criterios.md)).

### Evals

El set de evaluación vive en `evals/` y se corre con `make evals` (ver [desarrollo.md](desarrollo.md#evals)); usa la API real de Claude, así que no está en `make check`.

```
evals/
├── cases/          un YAML por caso
├── fixtures/       fuentes, tablas y presentaciones de partida
└── reports/        un JSON por corrida y latest.md
```

| Tipo | Casos | Qué pide |
|---|---|---|
| Generación | 8 | Pedidos de estudiantes y empresas con y sin fuentes y datos, con cantidad pedida o sin ella, con una preferencia guardada, y uno que necesita información que no hay |
| Edición | 8 | Cambiar el diseño de una, filtrar un gráfico, acortar textos, mover, borrar, el elemento seleccionado, «rehazla entera» (pide confirmación) y un pedido imposible |
| Datos | 6 | Gráficos y cifras de consultas conocidas: total por grupo, variación, top N, filtro por fecha, columna de fechas por mes y tabla reemplazada |

Cada caso tiene su pedido, sus archivos, la presentación de partida (en edición) y sus expectativas:

| Chequeo | Determinista | Cómo |
|---|---|---|
| Cantidad de diapositivas, portada, cierre, notas en todas | Sí | Sobre el JSON final |
| Cifras correctas | Sí | Cada cifra y cada serie de un gráfico contra el valor esperado del caso, calculado de la tabla del fixture |
| Cifras sin origen | Sí | Ninguna marca de rechazo final y ninguna cifra sin `{{fN}}` ni cita |
| Diapositivas intactas | Sí | El hash del `content` de las que el pedido no nombra es el mismo |
| Confirmación pedida | Sí | La respuesta termina en `awaiting_confirmation` |
| Preferencia aplicada | Sí, cuando se puede medir | Viñetas por diapositiva, idioma, plantilla |
| Pendientes marcados | Sí | Aparece «[Pendiente:» donde falta el dato |
| Calidad del texto, coherencia, que la explicación de un rechazo ofrezca alternativa | No: juez | Claude Opus 5.5 con esfuerzo `low` y salida estructurada: por criterio del caso, `pass` y una razón |

El puntaje de un caso es la fracción de chequeos que pasa; el de la corrida, el promedio por tipo y el total. El reporte (`evals/reports/<fecha>.json` y `latest.md`) trae por caso sus chequeos, el tiempo, los tokens y el costo, y el total de la corrida. Una corrida completa cuesta unos 4 USD (22 casos de 0,05 a 0,25 USD más el juez).

## Datos

### Lectura

| Paso | Regla |
|---|---|
| Formatos | CSV, TSV (lo que se pega desde una hoja de cálculo, [CA4.5](criterios.md)) y XLSX; la extensión y el contenido tienen que coincidir |
| Hojas | Un XLSX con varias hojas sugiere la primera con al menos 2 filas; el usuario elige otra ([CA4.2](criterios.md)) |
| Encabezado | La primera fila, entre las 20 primeras, con al menos el 80 % de las columnas llenas y sin números ni fechas. Medido: encontró la fila 3 bajo un título y una fila vacía |
| Tipos | Por columna: `date` si el 95 % de los valores no vacíos son fechas (`2006-01-02`, `02/01/2006`, `2/1/2006`…); `number` si el 95 % son números, decidiendo el separador decimal por la columna (`153,90` es coma; `1,234.56` es punto); si no, `text` |
| Claves | Cada columna lleva una clave en minúsculas sin tildes (`Precio unitario (Bs)` → `precio_unitario_bs`); repetidas, con sufijo `_2` |
| Corregir un tipo | Se vuelve a leer el original con el tipo elegido; un valor que no se puede leer con ese tipo queda vacío y se informa cuántos ([CA4.1](criterios.md)) |

Medido: el Excel de 12 000 filas se lee en 389 ms y se carga en 75 ms; un CSV de 50 000 filas con coma decimal, en 298 y 215 ms; los diez tipos salieron bien en los dos.

### Almacenamiento y consultas

Las filas van a `data_row (dataset_id, position, cells JSONB)`, con los valores ya tipados (números como números JSON, fechas como `YYYY-MM-DD`). El agente y la web nunca escriben SQL: envían una **consulta** con forma fija que el adaptador de PostgreSQL compila con parámetros, sobre columnas que existen en la tabla:

| Parte | Valores |
|---|---|
| `filters` | `column`, `op` (`eq`, `ne`, `in`, `gt`, `gte`, `lt`, `lte`, `between`, `contains`), `values` |
| `group_by` | hasta 2: `column` y, en fechas, `bucket` (`year`, `quarter`, `month`, `day`) |
| `measures` | hasta 3: `aggregate` (`sum`, `avg`, `min`, `max`, `count`, `count_distinct`) y `column` (vacía en `count`) |
| `order_by` | por índice de la columna de salida, `asc` o `desc` |
| `limit` | de 1 a 50, o `null` |

Medido en PostgreSQL 17.12: de 2,7 a 4,7 ms sobre 12 000 filas y de 9,9 a 20,3 ms sobre 50 000; los totales por región, el top 5 de productos y el total de 2026 coincidieron al centavo con un cálculo independiente en Python.

### Gráficos conectados

- Un gráfico guarda su consulta, qué grupo es la **categoría** (eje x) y cuál la **serie** (si hay dos), y el `data` calculado. La etiqueta de la fuente al pie («ventas.xlsx · Ventas · suma de Total (Bs) por Región y año») la arma el dominio ([CA8.1](criterios.md)).
- Cambiar tipo, columna, agrupación, filtro u orden desde la web ([CA8.2](criterios.md)) envía la consulta nueva; la API la valida, recalcula `data` y guarda una revisión.
- **Reemplazar una tabla** ([CA8.3](criterios.md)) carga la versión nueva, recalcula en una transacción todos los gráficos, tablas y cifras que la usan y guarda una revisión `system`. Si falta una columna que usan, el elemento conserva su último `data`, su cifra pasa a `needs_review` y la diapositiva recibe un aviso. La respuesta dice cuántos se recalcularon y cuáles quedaron para revisar.

### Hallazgos

Al adjuntar una tabla, un trabajo del carril `agent` le pide a Claude de 3 a 5 hallazgos con `query_data` y `calculate` como únicas herramientas y una herramienta `propose_findings`. Cada hallazgo guarda su texto, su cifra (con fórmula) y su consulta; «Convertir en diapositiva» crea, sin IA, una diapositiva `stat` o `chart` con esa cifra o esa consulta ([CA4.3](criterios.md)).

## Fuentes

| Formato | Extracción | Páginas |
|---|---|---|
| PDF | `pdftotext -enc UTF-8`, páginas separadas por `\f` | Las del PDF |
| DOCX | `word/document.xml` con `archive/zip` y `encoding/xml`; los estilos de título marcan secciones | Las marcas `w:lastRenderedPageBreak` que guarda Word al guardar; sin ellas, la cita usa la sección |
| Markdown y texto | UTF-8; los `#` marcan secciones | No tiene; la cita usa la sección |

- **Sin texto legible** ([CA3.2](criterios.md)): menos de 200 letras en total, como un PDF escaneado. Medido: un PDF de una imagen dio 0 letras y se rechaza.
- **Trozos:** párrafos seguidos hasta unas 180 palabras, sin cruzar una página ni una sección. Medido: 5 a 6 trozos por un PDF de 5 páginas; 283 por un DOCX de 5559 párrafos, en 80 ms.
- **Búsqueda:** `search` es un `tsvector` generado con la configuración `spanish_unaccent` sobre la sección y el texto, con índice GIN; la consulta une con O los lexemas del pedido y ordena por `ts_rank_cd`.
- **Resumen de una línea** ([CA3.1](criterios.md)): un trabajo del carril `ingest` le pide a Claude, con salida estructurada y esfuerzo `low`, un resumen de hasta 140 caracteres y el índice (título y página de cada sección) a partir de los primeros 8000 tokens.
- **Quitar una fuente** ([CA3.4](criterios.md)): borra sus trozos y, en una revisión `system`, agrega el aviso `source_removed` a cada diapositiva que la cita.

Medido con dos DOCX reales: uno guardado por Word trae 12 marcas de página y su `docProps/app.xml` dice 13 páginas, lo mismo que se contó; otro, generado por una herramienta, no trae marcas y se cita por sección.

## Plantillas

### Incluidas

Las cinco de [web.md](web.md#plantillas-incluidas) son filas de `template` sin cuenta y con `builtin_key` (`academic`, `executive`, `proposal`, `data`, `class`). Su tema está en el dominio como constante y la API lo sincroniza al arrancar (inserta o actualiza por `builtin_key`), así los ids son estables y la favorita es una clave foránea.

### Importar un PPTX

El adaptador `outbound/pptx` lee el ZIP y devuelve hechos; el dominio decide:

| Hecho que lee el adaptador | Decisión del dominio |
|---|---|
| `a:clrScheme` del tema (`dk1`, `lt1`, `dk2`, `lt2`, `accent1` a `accent6`) | Si no es el esquema de Office por defecto (acento 1 `4472C4`, `4F81BD`, `156082` o `5B9BD5`), es la paleta y los colores base |
| Rellenos sólidos de formas en diapositivas, diseños y maestros, con su área; fondos (`p:bg`); colores de texto por cantidad de caracteres | Con el tema por defecto, la paleta son los colores de relleno más usados por área con saturación mayor a 0,25 y luminancia entre 0,08 y 0,85; el fondo, el más usado; el texto, el color de texto más usado |
| `a:majorFont` y `a:minorFont`; tipografías de los textos por cantidad de caracteres | Con el tema por defecto o si los textos usan otras, la más usada es la del cuerpo y la segunda la de los títulos |
| Imágenes de maestros y diseños, y las de las diapositivas con su hash, posición y área | Logo: una imagen de menos del 8 % del área que está en un maestro o diseño, o que se repite en el mismo lugar en al menos la mitad de las diapositivas |

Medido con tres PPTX reales y uno de prueba: dos traen el esquema de Office por defecto y el diseño en las diapositivas; de ellos salieron paletas como `134A40`, `0F3D35`, `1E7A63` y `E0583F` y las tipografías Arial y Georgia, que son las que se ven al abrirlos. Otro trae un tema propio (`C2502E`, `1F7A6D`… con Cambria y Calibri) que se tomó tal cual. En el de prueba se encontró el logo repetido en las 6 diapositivas, el fondo `FAF7F2`, la paleta `7A1E3A`, `D98E04` y Montserrat con Open Sans. Cada lectura tardó de 4 a 20 ms.

**Tipografías** ([CA9.2](criterios.md)): la web solo dibuja tipografías incluidas con `@fontsource`. Por cada tipografía del PPTX:

| Caso | Web y PDF | PPTX exportado | Se informa |
|---|---|---|---|
| Está en el catálogo (Montserrat, Open Sans, Roboto, Lato, Inter, Poppins, Source Sans 3, Source Serif 4, Merriweather, Nunito) | La misma | La misma | No |
| Tiene un clon métrico abierto: Calibri → Carlito, Cambria → Caladea, Arial y Helvetica → Arimo, Times New Roman → Tinos, Courier New → Cousine, Georgia → Gelasio | El clon | La original | «Calibri se muestra con Carlito, que tiene las mismas medidas» |
| Otra | La más parecida por clase (serif, sans, mono) del catálogo | La elegida | «Century Gothic no está disponible; usamos Questrial» |

Un clon métrico ocupa exactamente lo mismo que la original, así el texto corta igual en la app y en PowerPoint. Medido con LibreOffice en una Mac sin Georgia: el cuerpo en Arial (que LibreOffice dibujó con Liberation Sans, otro clon métrico) cortó cada renglón igual que en Chromium; el título largo en Georgia, que reemplazó por una tipografía sin clon, cortó en otra palabra.

El reporte de la importación (`import_report`) guarda los colores tomados, cada tipografía con su reemplazo y si hubo logo. La familia de una plantilla importada la elige el usuario al importar (sugerida `academic`).

### Guardar como plantilla y borrar

Guardar una presentación como plantilla copia su tema (y su logo) en una plantilla propia, sin diapositivas ([CA9.4](criterios.md)). Aplicar una plantilla copia su tema a la presentación y su logo a las imágenes de la presentación, así el editor, el invitado y la exportación lo sirven como cualquier otra imagen. Cada presentación guarda su propia copia del tema, así renombrar o borrar una plantilla no cambia las presentaciones que la usan ([CA9.5](criterios.md)); `presentation.template_id` pasa a `null` al borrarla.

## Exportar

El servicio `render` (Node 24, TypeScript, Playwright con Chromium headless shell y `pptxgenjs`) sirve dentro de su contenedor la página `render.html`, una segunda entrada de la web que importa el mismo renderizador de `web/src/slides/` y las tipografías. La API le envía la presentación lista para dibujar: diapositivas con cifras resueltas y `data` de los gráficos, tema e imágenes en base64.

| Formato | Cómo | Medido (10 diapositivas, Chrome ya abierto) |
|---|---|---|
| PDF | `page.pdf` a 1920 × 1080 px por página, con fondo; `pdf-lib` pone título, autor (el nombre de la cuenta) y `Framenotes` como creador | 25 ms, 34 KB, tipografías incrustadas (Gelasio y Arimo) |
| PPTX | La página mide en el DOM cada elemento ya ajustado (caja, tamaño de letra final, color, alineación, interlineado, filas y columnas de tablas); cada gráfico se captura a 2× como PNG; `pptxgenjs` arma la diapositiva de 13,333 × 7,5 in con esas medidas (1 px = 0,5 pt), cuadros de texto editables, viñetas por párrafo, tablas nativas, notas del presentador y las tipografías `office` del tema | 200 ms de medición y 14 ms de armado |

- **Fidelidad comprobada:** el PPTX lo abrió `python-pptx` (10 diapositivas, cuadros de texto editables, tablas nativas, la imagen del gráfico y las notas en cada una) y LibreOffice lo convirtió a PDF; comparado con el PDF de Chromium, difieren de 1 a 7 % de los píxeles, casi todo por el reemplazo de Georgia (ver [Tipografías](#importar-un-pptx)). No se probó en PowerPoint ni en Keynote. Las diferencias que aparecieron en la primera prueba (viñetas unidas en un párrafo, alto de filas, interlineado) se corrigieron con `breakLine`, el alto medido de cada fila y el interlineado en puntos exactos.
- **Arranque:** Chromium tarda unos 200 ms en abrir; el servicio lo mantiene abierto y usa una página por trabajo, hasta 2 a la vez.
- **En la API:** `POST /presentations/{id}/exports` crea la exportación de la revisión actual y la encola en el carril `exports`; la web consulta su estado cada segundo mientras sigue editando ([CA12.3](criterios.md)) y descarga el archivo cuando está `ready`. El archivo dura 24 horas.
- **Lo que no va al PPTX:** las transiciones y la animación de los gráficos.

## Compartir y presentar

- **Presentar** ([CA11](criterios.md)) es de la web: usa las diapositivas que ya tiene, sin otra ruta.
- **Link:** `PUT /presentations/{id}/share` activa o desactiva. El invitado pide `GET /shared/{token}` y ve siempre la versión actual al recargar ([CA13.4](criterios.md)). Un token desactivado, cambiado o inventado responde `404 share_link_invalid` con «Este link no está disponible» ([CA13.2](criterios.md)).

## Ejemplos

Las presentaciones de ejemplo del inicio vacío (web.md) son las mismas de la semilla: JSON incrustados en la API (`api/internal/seed/`). `GET /examples` las lista y `POST /examples/{key}/copy` crea una copia en la cuenta, con sus tablas y fuentes de ejemplo.

## Esquema

Mismas convenciones en todas las tablas:

- Nombres en singular y en inglés; claves `BIGINT GENERATED ALWAYS AS IDENTITY`.
- Fechas en `TIMESTAMPTZ`, con `created_at` y `updated_at` donde la fila cambia.
- La base solo impone la estructura: claves foráneas, `NOT NULL` y unicidad. Rangos, estados y tipos válidos los decide el dominio, sin `CHECK`.
- Cada clave foránea tiene su índice.
- Lo de una presentación se borra en cascada con ella; sus archivos los borra el caso de uso después de confirmar la transacción.
- Migraciones en `api/migrations/` con fecha en el nombre; la API las aplica al arrancar. La primera crea `unaccent`, `pg_trgm`, la función inmutable `fold` (`lower(unaccent(...))`) y la configuración `spanish_unaccent`.

```
account ─┬─< session
         ├─< upload
         ├─< preference
         ├─< template ── asset (logo)
         └─< presentation ─┬─< slide
                           ├─< revision ─< revision_change
                           ├─< source ─< source_chunk
                           ├─< dataset ─< data_row
                           ├─< asset
                           ├─< agent_run ─┬─< agent_step
                           │              └─< preference_offer
                           ├─< agent_message
                           └─< export
```

| Tabla | Columnas |
|---|---|
| `account` | `id`, `name`, `email` (único sin distinguir mayúsculas), `password_hash`, `favorite_template_id` (nulo; `ON DELETE SET NULL`), `created_at`, `updated_at` |
| `session` | `token_hash` (clave), `account_id`, `created_at`, `expires_at`, `revoked_at` |
| `upload` | `id`, `account_id`, `kind` (`source`, `dataset`, `image`, `template`), `name`, `media_type`, `byte_size`, `path`, `meta` (JSONB: páginas, hojas y su vista previa), `created_at`, `expires_at` |
| `asset` | `id`, `account_id`, `presentation_id` (nulo para logos de plantillas), `kind` (`image`, `logo`), `name`, `media_type`, `width`, `height`, `byte_size`, `sha256`, `path`, `created_at` |
| `template` | `id`, `account_id` (nulo en las incluidas), `builtin_key` (único, nulo en las propias), `name`, `theme` (JSONB), `logo_asset_id` (nulo), `origin` (`builtin`, `pptx`, `presentation`), `import_report` (JSONB, nulo), `created_at`, `updated_at` |
| `presentation` | `id`, `account_id`, `title`, `template_id` (nulo; `ON DELETE SET NULL`), `theme` (JSONB), `revision`, `prompt`, `share_token` (único, nulo), `search_text`, `folded` (generada: `fold(title || ' ' || search_text)`), `created_at`, `updated_at` |
| `slide` | `id`, `presentation_id`, `position` (único por presentación, `DEFERRABLE INITIALLY DEFERRED` para reordenar en una transacción), `layout`, `content` (JSONB), `created_at`, `updated_at` |
| `revision` | `id`, `presentation_id`, `number` (único por presentación), `author` (`user`, `agent`, `system`), `run_id` (nulo; `ON DELETE SET NULL`), `summary`, `undone_at`, `created_at`, `updated_at` |
| `revision_change` | `id`, `revision_id`, `position`, `kind` (`slide_created`, `slide_updated`, `slide_deleted`, `presentation_updated`), `slide_id` (sin clave foránea: la diapositiva puede no existir), `before` y `after` (JSONB, nulos según el tipo) |
| `source` | `id`, `presentation_id`, `name`, `kind` (`pdf`, `docx`, `markdown`, `text`), `byte_size`, `page_count` (nulo sin páginas), `token_count`, `summary` (nulo hasta tenerlo), `outline` (JSONB), `status` (`processing`, `ready`, `failed`), `failure`, `created_at` |
| `source_chunk` | `id`, `source_id`, `position`, `page` (nulo), `section`, `text`, `search` (generada) |
| `dataset` | `id`, `presentation_id`, `name`, `file_name`, `media_type`, `path` (original), `sheet`, `sheets` (JSONB), `columns` (JSONB: `key`, `label`, `type`, `detected_type`), `row_count`, `version`, `findings` (JSONB), `findings_status` (`pending`, `ready`, `failed`), `created_at`, `updated_at` |
| `data_row` | `dataset_id`, `position` (clave compuesta), `cells` (JSONB) |
| `agent_run` | `id`, `presentation_id`, `kind` (`generate`, `chat`, `findings`), `status` (`running`, `awaiting_confirmation`, `completed`, `cancelled`, `failed`), `confirmed`, `selection` (JSONB, nulo), `outline` (JSONB, nulo), `applied_preference_ids` (JSONB), `suggestions` (JSONB), `failure`, `model`, `input_tokens`, `output_tokens`, `cache_write_tokens`, `cache_read_tokens`, `started_at`, `finished_at` |
| `agent_step` | `id`, `run_id`, `position`, `tool`, `summary`, `status` (`running`, `done`, `failed`), `slide_ids` (JSONB), `error`, `created_at`, `finished_at` |
| `agent_message` | `id`, `presentation_id`, `run_id` (nulo en el del usuario hasta crear la respuesta), `role` (`user`, `assistant`), `text`, `selection` (JSONB, nulo), `created_at` |
| `preference` | `id`, `account_id`, `category`, `text`, `origin` (`offer`, `manual`), `presentation_id` (nulo; `ON DELETE SET NULL`), `created_at`, `updated_at` |
| `preference_offer` | `id`, `run_id`, `account_id`, `presentation_id`, `category`, `text`, `status` (`pending`, `accepted`, `dismissed`), `created_at`, `decided_at` |
| `export` | `id`, `presentation_id`, `revision`, `format` (`pdf`, `pptx`), `status` (`queued`, `rendering`, `ready`, `failed`), `failure`, `path`, `byte_size`, `created_at`, `finished_at`, `expires_at` |

Índices además de los de cada clave foránea:

| Índice | Para qué |
|---|---|
| `presentation (account_id, updated_at DESC, id DESC)` | El inicio y su paginación |
| GIN `presentation.folded gin_trgm_ops` | Buscar por título o contenido sin tildes ni mayúsculas |
| `slide (presentation_id, position)` (el único) | Las diapositivas en orden |
| `revision (presentation_id, number DESC)` | Deshacer, rehacer y el historial |
| GIN `source_chunk.search` | La búsqueda en las fuentes |
| `agent_run (presentation_id) WHERE status IN ('running', 'awaiting_confirmation')` | La respuesta activa y el reinicio |
| `upload (expires_at)`, `export (expires_at)` | La limpieza |

## Archivos

Viven en el volumen montado en `FILES_DIR`:

```
uploads/{id}.partial      mientras llega
uploads/{id}              hasta adjuntarse o vencer (24 h)
datasets/{id}.{ext}       el original, para cambiar de hoja, corregir tipos o reemplazar
assets/{id}.{ext}         imágenes y logos
exports/{id}.{pdf|pptx}   24 h
```

Las fuentes no guardan el original: su texto queda en `source_chunk`. Todo se escribe con `.partial` y se renombra al terminar. Al arrancar y cada hora, la API borra las subidas y exportaciones vencidas.

## Límites

### Del producto

Son las reglas de [producto.md](producto.md) y [criterios.md](criterios.md). Viven en `domain` y la API los expone en `GET /limits`:

| Límite | Valor | Constante |
|---|---|---|
| Fuentes por presentación | 10 | `MaxSourcesPerPresentation` |
| Tamaño de una fuente | 20 MB | `MaxSourceBytes` |
| Formatos de fuente | PDF, DOCX, Markdown, texto | `SourceKinds` |
| Tablas por presentación | 5 | `MaxDatasetsPerPresentation` |
| Tamaño de una tabla | 10 MB y 50 000 filas | `MaxDatasetBytes`, `MaxDatasetRows` |
| Formatos de tabla | CSV, TSV, XLSX | `DatasetFormats` |
| Diapositivas | de 1 a 40 | `MinSlides`, `MaxSlides` |
| Diapositivas de una generación sin cantidad | de 6 a 12 | `DefaultMinSlides`, `DefaultMaxSlides` |
| Hallazgos de una tabla | de 3 a 5 | `MinFindings`, `MaxFindings` |
| Cambios sin confirmación en una respuesta | 3 diapositivas | `MaxUnconfirmedSlideChanges` |

### Técnicos

Constantes con nombre en la capa que las usa, no variables de entorno:

| Límite | Valor | Dónde |
|---|---|---|
| Sesión | 30 días | `platform/session` |
| Intentos de acceso | 5 fallidos por correo e IP bloquean 15 minutos | `platform/ratelimit` |
| Pedidos públicos / del usuario / del invitado | 10 por minuto por IP / 600 por minuto / 600 por minuto por IP | `inbound/rest` |
| Respuestas del agente | 30 por hora por usuario; una activa por presentación | `inbound/rest`, `domain` |
| Subidas | 60 por hora por usuario; 10 minutos para terminar cada una | `inbound/rest` |
| Exportaciones | 30 por hora por usuario | `inbound/rest` |
| Título de una presentación o plantilla | de 1 a 120 caracteres | `domain` |
| Mensaje al agente | de 1 a 4000 caracteres | `domain` |
| Preferencias | hasta 50, de 3 a 200 caracteres | `domain` |
| Plantillas propias | 20 por cuenta; PPTX de hasta 50 MB | `domain` |
| Imágenes | PNG, JPEG o WebP de hasta 5 MB; 30 por presentación | `domain` |
| Textos de los elementos | los de la tabla de elementos | `domain` |
| Encogimiento de un texto antes de avisar | hasta el 75 % del tamaño del diseño | web |
| Vueltas y duración de una respuesta | 40 vueltas y 5 minutos | `application` |
| Salida de Claude por vuelta | 32 000 tokens; hallazgos y resúmenes, 8000 | `outbound/anthropic` |
| Conversación en el contexto | últimos 20 mensajes | `application` |
| Fuentes enteras en el contexto | hasta 40 000 tokens en total | `application` |
| Trozos de una fuente | unas 180 palabras; 8 por búsqueda | `domain`, `application` |
| Filas de una consulta para el agente | 50 | `domain` |
| Fusión de ediciones del usuario | 60 s | `domain` |
| Carriles de trabajos | `agent` de a 4, `ingest` de a 2, `exports` de a 2 | `platform/jobs` |
| Vida de subidas y exportaciones | 24 h | `domain` |
| Ping del streaming | 15 s | `inbound/rest` |
| Páginas del inicio, historial y conversación | 30, 50 y 100 | `inbound/rest` |
| Render | 2 trabajos a la vez; 60 s por trabajo; cuerpo de hasta 60 MB | `render` |

## Costos

Precios de `claude-opus-5-5`: 4 USD por millón de tokens de entrada, 20 de salida, 5 por escribir caché y 0,20 por leerla.

| Acción | Tokens medidos | Costo |
|---|---|---|
| Generar 10 diapositivas | 8 704 de escritura de caché, 54 534 de lectura, 7 366 de salida, 7 llamadas | 0,20 USD |
| Editar una diapositiva | 8 000 a 10 000 de escritura, 15 000 a 34 000 de lectura, 950 a 1 900 de salida | 0,06 a 0,09 USD |
| Responder un pedido imposible | 7 561 de escritura, 611 de salida | 0,05 USD |
| Hallazgos de una tabla | estimado como una edición con 3 consultas | 0,06 USD |
| Resumen de una fuente | estimado: 8 000 de entrada, 300 de salida | 0,04 USD |

Una presentación del criterio de éxito (generar, 3 ajustes, hallazgos de una tabla y el resumen de un documento) cuesta unos **0,50 USD**. Importar una plantilla, exportar y compartir no usan IA.

## Qué se reusa y qué se borra

El código de las notas de reuniones es la base: se conserva su forma y se reemplaza su negocio.

| Se reusa | Cambio |
|---|---|
| `platform/` entero (`httpx`, `server`, `session`, `database`, `failure`, `config`, `trace`, `recovery`, `ratelimit`, `jobs`) | `jobs` cambia sus carriles a `agent`, `ingest` y `exports`; se agrega `platform/events` (centro de eventos en memoria); `config` deja de leer modelos y lee `FILES_DIR` y `RENDER_URL` |
| `outbound/bcrypt`, `outbound/filesystem` | El almacén pasa a `uploads/`, `datasets/`, `assets/` y `exports/` |
| `outbound/anthropic`: `client.go` (parámetros, `checkStop`, errores, streaming acumulado, caché) | Bucle con herramientas y ejecución al cerrar cada bloque; llamadas nuevas: agente, hallazgos y resumen |
| `outbound/postgres`: `account`, `session`, la base de los repositorios, `fold` y `spanish_unaccent` | Repositorios nuevos y el compilador de consultas de datos |
| `inbound/rest`: `account`, `health`, `failure`, `api`, `dto`, el `eventStream` de SSE, `contract_test.go` y su arnés | Rutas nuevas, `access.go` para presentaciones y el streaming de respuestas |
| `domain`: `account`, `error`, `text`, `share`, `search` (plegado), `job` | Lo demás es nuevo |
| `testsupport`, `cmd/api` (con `healthcheck`), `internal/app`, el `Makefile` con la cobertura por capa | `cmd/api seed` y `cmd/evals` nuevos |
| La web: marco, `components/`, `lib/` (cliente, errores, flujo SSE, límites generados) | Ver [web.md](web.md) |

**Se borra:** en `domain`, `meeting`, `media`, `speaker`, `transcript`, `scene`, `notes`, `followup`, `clip`, `task`, `ask`, `markers` y `ai`; en `application`, `meeting`, `processing`, `transcript`, `notes`, `task`, `ask`, `clip`, `search`, `shared` y `resolve`; en `inbound/rest`, `meeting`, `ask`, `clip`, `task`, `edit`, `file`, `reads` y sus pruebas; en `outbound/postgres`, `meeting`, `speaker`, `segment`, `scene`, `notes`, `task`, `followup`, `clip` y `search`; en `outbound/anthropic`, `scenes`, `notes`, `followup`, `ask`, `prompt` y `schema`; los paquetes `outbound/ffmpeg`, `outbound/whisper` y `outbound/sherpa` con sus `testdata`; `api/testdata/speech.wav`, `api/.cache/` y las cuatro migraciones (la base empieza de cero). En la web, las features `record`, `clips`, `speakers`, `tasks`, `ask` y las utilidades de medios y tiempos de grabación.

**Cambios de infraestructura:**

- **`api/Dockerfile`:** sin cgo (`CGO_ENABLED=0`, compilación cruzada desde `$BUILDPLATFORM`), sin las etapas de whisper.cpp ni de modelos; la imagen final instala `poppler-utils` en lugar de `ffmpeg` y crea `/srv/files`.
- **`api/Makefile`:** sin la descarga de modelos ni sus variables `TEST_*_MODEL`.
- **`render/`** nuevo, con su `Dockerfile` (etapa de la web que compila `render.html` y etapa final con Node 24 y el Chromium headless shell de Playwright).
- **`compose.yaml`:** la API pierde `MEDIA_DIR`, `WHISPER_MODEL` y `DIARIZATION_*`, y recibe `FILES_DIR` y `RENDER_URL`; el volumen `media` pasa a `files`; se agrega el servicio `render` en la red `render`, con `read_only`, `tmpfs` en `/tmp` y 1 GB de memoria.
- **`infra/caddy/Caddyfile`:** `Permissions-Policy` vuelve a negar cámara, micrófono y captura de pantalla; `img-src` mantiene `data:` y `blob:` para las imágenes subidas y las miniaturas; se agrega `encode zstd gzip`.
