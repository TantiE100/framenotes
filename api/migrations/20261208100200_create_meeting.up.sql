CREATE TABLE meeting (
    id                   BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    account_id           BIGINT NOT NULL REFERENCES account (id) ON DELETE CASCADE,
    title                TEXT NOT NULL,
    source               TEXT NOT NULL,
    recorded_at          TIMESTAMPTZ NOT NULL,
    status               TEXT NOT NULL,
    stage                TEXT,
    failure              TEXT,
    duration_ms          BIGINT NOT NULL,
    has_video            BOOLEAN NOT NULL,
    has_audio            BOOLEAN NOT NULL,
    has_speech           BOOLEAN,
    width                INTEGER,
    height               INTEGER,
    waveform             JSONB NOT NULL DEFAULT '[]',
    speech_turns         JSONB NOT NULL DEFAULT '[]',
    summary              TEXT,
    suggested_questions  JSONB NOT NULL DEFAULT '[]',
    notes_generated_at   TIMESTAMPTZ,
    transcript_edited_at TIMESTAMPTZ,
    share_token          TEXT,
    created_at           TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at           TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX meeting_share_token_key ON meeting (share_token);
CREATE INDEX meeting_library_idx ON meeting (account_id, recorded_at DESC, id DESC);
CREATE INDEX meeting_processing_idx ON meeting (status) WHERE status = 'processing';

CREATE TABLE speaker (
    id         BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    meeting_id BIGINT NOT NULL REFERENCES meeting (id) ON DELETE CASCADE,
    number     INTEGER NOT NULL,
    name       TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (meeting_id, number)
);

CREATE TABLE transcript_segment (
    id         BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    meeting_id BIGINT NOT NULL REFERENCES meeting (id) ON DELETE CASCADE,
    speaker_id BIGINT NOT NULL REFERENCES speaker (id) ON DELETE CASCADE,
    start_ms   BIGINT NOT NULL,
    end_ms     BIGINT NOT NULL,
    text       TEXT NOT NULL,
    words      JSONB NOT NULL,
    edited_at  TIMESTAMPTZ,
    folded     TEXT GENERATED ALWAYS AS (fold(text)) STORED,
    search     TSVECTOR GENERATED ALWAYS AS (to_tsvector('spanish_unaccent', text)) STORED
);

CREATE INDEX transcript_segment_order_idx ON transcript_segment (meeting_id, start_ms);
CREATE INDEX transcript_segment_speaker_id_idx ON transcript_segment (speaker_id);
CREATE INDEX transcript_segment_folded_idx ON transcript_segment USING GIN (folded gin_trgm_ops);
CREATE INDEX transcript_segment_search_idx ON transcript_segment USING GIN (search);

CREATE TABLE speaker_suggestion (
    id         BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    speaker_id BIGINT NOT NULL REFERENCES speaker (id) ON DELETE CASCADE,
    segment_id BIGINT NOT NULL REFERENCES transcript_segment (id) ON DELETE CASCADE,
    name       TEXT NOT NULL,
    status     TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX speaker_suggestion_speaker_id_idx ON speaker_suggestion (speaker_id);
CREATE INDEX speaker_suggestion_segment_id_idx ON speaker_suggestion (segment_id);

CREATE TABLE scene (
    id           BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    meeting_id   BIGINT NOT NULL REFERENCES meeting (id) ON DELETE CASCADE,
    start_ms     BIGINT NOT NULL,
    frame_ms     BIGINT NOT NULL,
    change_score DOUBLE PRECISION NOT NULL,
    description  TEXT,
    visible_text TEXT,
    described_at TIMESTAMPTZ,
    folded       TEXT GENERATED ALWAYS AS (fold(coalesce(description, '') || ' ' || coalesce(visible_text, ''))) STORED,
    search       TSVECTOR GENERATED ALWAYS AS (to_tsvector('spanish_unaccent', coalesce(description, '') || ' ' || coalesce(visible_text, ''))) STORED
);

CREATE INDEX scene_order_idx ON scene (meeting_id, start_ms);
CREATE INDEX scene_folded_idx ON scene USING GIN (folded gin_trgm_ops);
CREATE INDEX scene_search_idx ON scene USING GIN (search);
