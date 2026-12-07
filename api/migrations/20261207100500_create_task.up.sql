CREATE TABLE task (
    id         BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    project_id BIGINT NOT NULL REFERENCES project (id),
    version_id BIGINT NOT NULL REFERENCES version (id),
    title      TEXT NOT NULL,
    at_ms      BIGINT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX task_project_id_idx ON task (project_id);
CREATE INDEX task_version_id_idx ON task (version_id);
