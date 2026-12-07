CREATE TABLE presentation (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    account_id BIGINT NOT NULL REFERENCES account (id) ON DELETE CASCADE,
    title TEXT NOT NULL,
    template_id BIGINT REFERENCES template (id) ON DELETE SET NULL,
    theme JSONB NOT NULL,
    revision BIGINT NOT NULL DEFAULT 0,
    prompt TEXT NOT NULL,
    share_token TEXT UNIQUE,
    search_text TEXT NOT NULL DEFAULT '',
    folded TEXT GENERATED ALWAYS AS (fold(title || ' ' || search_text)) STORED,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX presentation_account_updated_idx ON presentation (account_id, updated_at DESC, id DESC);
CREATE INDEX presentation_template_id_idx ON presentation (template_id);
CREATE INDEX presentation_folded_idx ON presentation USING GIN (folded gin_trgm_ops);

CREATE TABLE asset (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    account_id BIGINT NOT NULL REFERENCES account (id) ON DELETE CASCADE,
    presentation_id BIGINT REFERENCES presentation (id) ON DELETE CASCADE,
    kind TEXT NOT NULL,
    name TEXT NOT NULL,
    media_type TEXT NOT NULL,
    width INT NOT NULL,
    height INT NOT NULL,
    byte_size BIGINT NOT NULL,
    sha256 TEXT NOT NULL,
    path TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX asset_account_id_idx ON asset (account_id);
CREATE INDEX asset_presentation_id_idx ON asset (presentation_id);

ALTER TABLE template
    ADD CONSTRAINT template_logo_asset_id_fkey FOREIGN KEY (logo_asset_id) REFERENCES asset (id) ON DELETE SET NULL;
CREATE INDEX template_logo_asset_id_idx ON template (logo_asset_id);

CREATE TABLE slide (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    presentation_id BIGINT NOT NULL REFERENCES presentation (id) ON DELETE CASCADE,
    position INT NOT NULL,
    layout TEXT NOT NULL,
    content JSONB NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT slide_position_key UNIQUE (presentation_id, position) DEFERRABLE INITIALLY DEFERRED
);

CREATE TABLE source (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    presentation_id BIGINT NOT NULL REFERENCES presentation (id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    kind TEXT NOT NULL,
    byte_size BIGINT NOT NULL,
    page_count INT,
    token_count INT NOT NULL,
    summary TEXT,
    outline JSONB NOT NULL,
    status TEXT NOT NULL,
    failure TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX source_presentation_id_idx ON source (presentation_id);

CREATE TABLE source_chunk (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    source_id BIGINT NOT NULL REFERENCES source (id) ON DELETE CASCADE,
    position INT NOT NULL,
    page INT,
    section TEXT NOT NULL,
    text TEXT NOT NULL,
    search TSVECTOR GENERATED ALWAYS AS (to_tsvector('spanish_unaccent'::regconfig, section || ' ' || text)) STORED
);
CREATE INDEX source_chunk_source_id_idx ON source_chunk (source_id);
CREATE INDEX source_chunk_search_idx ON source_chunk USING GIN (search);

CREATE TABLE dataset (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    presentation_id BIGINT NOT NULL REFERENCES presentation (id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    file_name TEXT NOT NULL,
    media_type TEXT NOT NULL,
    path TEXT NOT NULL,
    sheet TEXT,
    sheets JSONB NOT NULL,
    columns JSONB NOT NULL,
    row_count INT NOT NULL,
    version INT NOT NULL DEFAULT 1,
    findings JSONB NOT NULL DEFAULT '[]',
    findings_status TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX dataset_presentation_id_idx ON dataset (presentation_id);

CREATE TABLE data_row (
    dataset_id BIGINT NOT NULL REFERENCES dataset (id) ON DELETE CASCADE,
    position INT NOT NULL,
    cells JSONB NOT NULL,
    PRIMARY KEY (dataset_id, position)
);

CREATE TABLE agent_run (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    presentation_id BIGINT NOT NULL REFERENCES presentation (id) ON DELETE CASCADE,
    kind TEXT NOT NULL,
    status TEXT NOT NULL,
    request TEXT NOT NULL,
    selection JSONB,
    confirmed BOOLEAN NOT NULL DEFAULT FALSE,
    text TEXT NOT NULL DEFAULT '',
    outline JSONB,
    slide_ids JSONB NOT NULL DEFAULT '[]',
    applied_preference_ids JSONB NOT NULL DEFAULT '[]',
    suggestions JSONB NOT NULL DEFAULT '[]',
    confirmation JSONB,
    failure_message TEXT,
    failure_code TEXT,
    revision_id BIGINT,
    model TEXT NOT NULL,
    turns INT NOT NULL DEFAULT 0,
    input_tokens BIGINT NOT NULL DEFAULT 0,
    output_tokens BIGINT NOT NULL DEFAULT 0,
    cache_write_tokens BIGINT NOT NULL DEFAULT 0,
    cache_read_tokens BIGINT NOT NULL DEFAULT 0,
    started_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    finished_at TIMESTAMPTZ
);
CREATE INDEX agent_run_presentation_id_idx ON agent_run (presentation_id, id DESC);
CREATE INDEX agent_run_active_idx ON agent_run (presentation_id) WHERE status IN ('running', 'awaiting_confirmation');

CREATE TABLE revision (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    presentation_id BIGINT NOT NULL REFERENCES presentation (id) ON DELETE CASCADE,
    number BIGINT NOT NULL,
    author TEXT NOT NULL,
    run_id BIGINT REFERENCES agent_run (id) ON DELETE SET NULL,
    summary TEXT NOT NULL,
    undone_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (presentation_id, number)
);
CREATE INDEX revision_presentation_number_idx ON revision (presentation_id, number DESC);
CREATE INDEX revision_run_id_idx ON revision (run_id);

ALTER TABLE agent_run
    ADD CONSTRAINT agent_run_revision_id_fkey FOREIGN KEY (revision_id) REFERENCES revision (id) ON DELETE SET NULL;
CREATE INDEX agent_run_revision_id_idx ON agent_run (revision_id);

CREATE TABLE revision_change (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    revision_id BIGINT NOT NULL REFERENCES revision (id) ON DELETE CASCADE,
    position INT NOT NULL,
    kind TEXT NOT NULL,
    slide_id BIGINT,
    before JSONB,
    after JSONB
);
CREATE INDEX revision_change_revision_id_idx ON revision_change (revision_id, position);

CREATE TABLE agent_step (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    run_id BIGINT NOT NULL REFERENCES agent_run (id) ON DELETE CASCADE,
    position INT NOT NULL,
    tool TEXT NOT NULL,
    summary TEXT NOT NULL,
    status TEXT NOT NULL,
    slide_ids JSONB NOT NULL DEFAULT '[]',
    error TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    finished_at TIMESTAMPTZ
);
CREATE INDEX agent_step_run_id_idx ON agent_step (run_id, position);

CREATE TABLE preference (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    account_id BIGINT NOT NULL REFERENCES account (id) ON DELETE CASCADE,
    category TEXT NOT NULL,
    text TEXT NOT NULL,
    origin TEXT NOT NULL,
    presentation_id BIGINT REFERENCES presentation (id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX preference_account_id_idx ON preference (account_id);
CREATE INDEX preference_presentation_id_idx ON preference (presentation_id);

CREATE TABLE preference_offer (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    run_id BIGINT NOT NULL REFERENCES agent_run (id) ON DELETE CASCADE,
    account_id BIGINT NOT NULL REFERENCES account (id) ON DELETE CASCADE,
    presentation_id BIGINT NOT NULL REFERENCES presentation (id) ON DELETE CASCADE,
    category TEXT NOT NULL,
    text TEXT NOT NULL,
    status TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    decided_at TIMESTAMPTZ
);
CREATE INDEX preference_offer_run_id_idx ON preference_offer (run_id);
CREATE INDEX preference_offer_account_id_idx ON preference_offer (account_id);
CREATE INDEX preference_offer_presentation_id_idx ON preference_offer (presentation_id);

CREATE TABLE export (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    presentation_id BIGINT NOT NULL REFERENCES presentation (id) ON DELETE CASCADE,
    revision BIGINT NOT NULL,
    format TEXT NOT NULL,
    status TEXT NOT NULL,
    failure TEXT,
    path TEXT,
    byte_size BIGINT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    finished_at TIMESTAMPTZ,
    expires_at TIMESTAMPTZ
);
CREATE INDEX export_presentation_id_idx ON export (presentation_id);
CREATE INDEX export_expires_at_idx ON export (expires_at);
