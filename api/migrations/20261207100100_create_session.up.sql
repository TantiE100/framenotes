CREATE TABLE session (
    token_hash BYTEA PRIMARY KEY,
    editor_id  BIGINT NOT NULL REFERENCES editor (id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    expires_at TIMESTAMPTZ NOT NULL,
    revoked_at TIMESTAMPTZ
);

CREATE INDEX session_editor_id_idx ON session (editor_id);
