CREATE TABLE version (
    id             BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    project_id     BIGINT NOT NULL REFERENCES project (id),
    number         INTEGER NOT NULL,
    status         TEXT NOT NULL,
    failure        TEXT,
    duration_ms    BIGINT,
    frame_rate_num INTEGER,
    frame_rate_den INTEGER,
    width          INTEGER,
    height         INTEGER,
    has_audio      BOOLEAN,
    waveform       JSONB,
    decision       TEXT,
    decided_by     TEXT,
    decided_at     TIMESTAMPTZ,
    tasks_status   TEXT,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    ready_at       TIMESTAMPTZ
);

CREATE INDEX version_project_id_idx ON version (project_id);
CREATE UNIQUE INDEX version_project_number_key ON version (project_id, number) WHERE status <> 'failed';
CREATE INDEX version_status_idx ON version (status);
CREATE INDEX version_tasks_status_idx ON version (tasks_status) WHERE tasks_status IS NOT NULL;
