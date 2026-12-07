CREATE TABLE comment (
    id         BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    version_id BIGINT NOT NULL REFERENCES version (id),
    frame      INTEGER NOT NULL,
    author     TEXT NOT NULL,
    body       TEXT NOT NULL,
    drawing    JSONB NOT NULL,
    no_change  BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX comment_version_id_idx ON comment (version_id, frame, id);
