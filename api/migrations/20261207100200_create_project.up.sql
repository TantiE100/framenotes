CREATE TABLE project (
    id           BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name         TEXT NOT NULL,
    client       TEXT NOT NULL,
    review_token TEXT NOT NULL UNIQUE,
    created_by   BIGINT NOT NULL REFERENCES editor (id),
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX project_created_by_idx ON project (created_by);
CREATE INDEX project_updated_at_idx ON project (updated_at DESC);
