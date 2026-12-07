CREATE TABLE transcript_segment (
    id         BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    version_id BIGINT NOT NULL REFERENCES version (id),
    start_ms   BIGINT NOT NULL,
    end_ms     BIGINT NOT NULL,
    text       TEXT NOT NULL
);

CREATE INDEX transcript_segment_version_id_idx ON transcript_segment (version_id, start_ms, id);
