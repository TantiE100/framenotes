# Framenotes · Base de datos

PostgreSQL 17. El esquema vive en [`api/migrations/`](../api/migrations) y la API lo aplica al arrancar. Son 18 tablas en tres archivos: búsqueda sin acentos (`create_search`), cuenta (`create_account`) y presentaciones (`create_presentation`).

```mermaid
erDiagram
    account ||--o{ session : "inicia"
    account ||--o{ upload : "sube"
    account ||--o{ template : "importa"
    account ||--o{ presentation : "crea"
    account ||--o{ asset : "posee"
    account ||--o{ preference : "guarda"
    account ||--o{ preference_offer : "recibe"
    account }o--o| template : "favorita"
    template }o--o| asset : "logo"
    presentation }o--o| template : "usa"
    presentation ||--o{ slide : "contiene"
    presentation ||--o{ asset : "imágenes"
    presentation ||--o{ source : "fuentes"
    presentation ||--o{ dataset : "tablas"
    presentation ||--o{ agent_run : "respuestas"
    presentation ||--o{ revision : "historial"
    presentation ||--o{ export : "exporta"
    presentation |o--o{ preference : "origen"
    presentation ||--o{ preference_offer : "propone"
    source ||--o{ source_chunk : "pasajes"
    dataset ||--o{ data_row : "filas"
    agent_run ||--o{ agent_step : "pasos"
    agent_run ||--o{ preference_offer : "ofrece"
    agent_run |o--o| revision : "deja"
    revision ||--o{ revision_change : "cambios"

    account {
        bigint id PK
        text name
        text email
        text password_hash
        bigint favorite_template_id FK
    }
    session {
        bytea token_hash PK
        bigint account_id FK
        timestamptz expires_at
        timestamptz revoked_at
    }
    upload {
        bigint id PK
        bigint account_id FK
        text kind
        text name
        jsonb meta
        timestamptz expires_at
    }
    template {
        bigint id PK
        bigint account_id FK
        text builtin_key
        text name
        jsonb theme
        bigint logo_asset_id FK
        text origin
    }
    presentation {
        bigint id PK
        bigint account_id FK
        bigint template_id FK
        text title
        jsonb theme
        bigint revision
        text share_token
    }
    asset {
        bigint id PK
        bigint account_id FK
        bigint presentation_id FK
        text kind
        int width
        int height
        text sha256
    }
    slide {
        bigint id PK
        bigint presentation_id FK
        int position
        text layout
        jsonb content
    }
    source {
        bigint id PK
        bigint presentation_id FK
        text name
        int page_count
        jsonb outline
        text status
    }
    source_chunk {
        bigint id PK
        bigint source_id FK
        int page
        text section
        tsvector search
    }
    dataset {
        bigint id PK
        bigint presentation_id FK
        text name
        jsonb columns
        int row_count
        jsonb findings
    }
    data_row {
        bigint dataset_id PK
        int position PK
        jsonb cells
    }
    agent_run {
        bigint id PK
        bigint presentation_id FK
        text kind
        text status
        text request
        bigint revision_id FK
        bigint input_tokens
        bigint output_tokens
    }
    agent_step {
        bigint id PK
        bigint run_id FK
        text tool
        text status
        text error
    }
    revision {
        bigint id PK
        bigint presentation_id FK
        bigint run_id FK
        bigint number
        text author
        timestamptz undone_at
    }
    revision_change {
        bigint id PK
        bigint revision_id FK
        text kind
        jsonb before
        jsonb after
    }
    preference {
        bigint id PK
        bigint account_id FK
        bigint presentation_id FK
        text category
        text text
    }
    preference_offer {
        bigint id PK
        bigint run_id FK
        bigint account_id FK
        bigint presentation_id FK
        text status
    }
    export {
        bigint id PK
        bigint presentation_id FK
        bigint revision
        text format
        text status
    }
```

| Tabla | Qué guarda |
|---|---|
| `account`, `session` | La cuenta y sus sesiones; la cookie lleva un token y la base solo su hash |
| `upload` | Archivos subidos que todavía no se adjuntaron; vencen a las 24 horas |
| `template` | Las 5 plantillas incluidas (`builtin_key`) y las importadas desde PPTX, con su tema en JSONB |
| `presentation`, `slide` | La presentación y sus diapositivas; cada diapositiva es un diseño y su contenido en JSONB, sin posiciones |
| `asset` | Imágenes de la presentación y logos de plantillas |
| `source`, `source_chunk` | Documentos (PDF, DOCX, Markdown, texto) partidos en pasajes con búsqueda de texto completo en español sin acentos |
| `dataset`, `data_row` | Tablas CSV y XLSX: columnas tipadas y una fila por registro en JSONB; las consultas se traducen a SQL parametrizado |
| `agent_run`, `agent_step` | Cada respuesta del agente, sus pasos (herramientas) y los tokens que gastó |
| `revision`, `revision_change` | Una revisión por acción del usuario o respuesta del agente, con el antes y el después de cada diapositiva, para deshacer |
| `preference`, `preference_offer` | Preferencias guardadas y las que el agente propone; solo se guardan si la persona las acepta |
| `export` | Exportaciones a PDF y PPTX de una revisión |

El acceso es con `pgx` y SQL escrito a mano en `api/internal/infrastructure/outbound/postgres/`, sin ORM: las consultas de datos, la búsqueda de texto completo y las restricciones diferidas de orden se expresan mejor en SQL directo.
