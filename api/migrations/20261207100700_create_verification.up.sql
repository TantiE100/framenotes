CREATE TABLE verification (
    id           BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    task_id      BIGINT NOT NULL REFERENCES task (id),
    version_id   BIGINT NOT NULL REFERENCES version (id),
    status       TEXT NOT NULL,
    verdict      TEXT,
    explanation  TEXT,
    confirmation TEXT,
    confirmed_by TEXT,
    confirmed_at TIMESTAMPTZ,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (task_id, version_id)
);

CREATE INDEX verification_version_id_idx ON verification (version_id);
CREATE INDEX verification_status_idx ON verification (status);
