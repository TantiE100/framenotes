CREATE TABLE chapter (
    id         BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    meeting_id BIGINT NOT NULL REFERENCES meeting (id) ON DELETE CASCADE,
    position   INTEGER NOT NULL,
    title      TEXT NOT NULL,
    summary    TEXT NOT NULL,
    segment_id BIGINT NOT NULL REFERENCES transcript_segment (id) ON DELETE CASCADE,
    scene_id   BIGINT REFERENCES scene (id) ON DELETE SET NULL
);

CREATE INDEX chapter_meeting_id_idx ON chapter (meeting_id, position);
CREATE INDEX chapter_segment_id_idx ON chapter (segment_id);
CREATE INDEX chapter_scene_id_idx ON chapter (scene_id);

CREATE TABLE decision (
    id         BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    meeting_id BIGINT NOT NULL REFERENCES meeting (id) ON DELETE CASCADE,
    text       TEXT NOT NULL,
    segment_id BIGINT REFERENCES transcript_segment (id) ON DELETE SET NULL,
    scene_id   BIGINT REFERENCES scene (id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX decision_meeting_id_idx ON decision (meeting_id);
CREATE INDEX decision_segment_id_idx ON decision (segment_id);
CREATE INDEX decision_scene_id_idx ON decision (scene_id);

CREATE TABLE task (
    id               BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    meeting_id       BIGINT NOT NULL REFERENCES meeting (id) ON DELETE CASCADE,
    text             TEXT NOT NULL,
    owner_speaker_id BIGINT REFERENCES speaker (id) ON DELETE SET NULL,
    owner_name       TEXT,
    due_on           DATE,
    due_text         TEXT,
    segment_id       BIGINT REFERENCES transcript_segment (id) ON DELETE SET NULL,
    scene_id         BIGINT REFERENCES scene (id) ON DELETE SET NULL,
    done_at          TIMESTAMPTZ,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX task_open_idx ON task (meeting_id) WHERE done_at IS NULL;
CREATE INDEX task_meeting_id_idx ON task (meeting_id);
CREATE INDEX task_owner_speaker_id_idx ON task (owner_speaker_id);
CREATE INDEX task_segment_id_idx ON task (segment_id);
CREATE INDEX task_scene_id_idx ON task (scene_id);

CREATE TABLE follow_up (
    id         BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    task_id    BIGINT NOT NULL REFERENCES task (id) ON DELETE CASCADE,
    meeting_id BIGINT NOT NULL REFERENCES meeting (id) ON DELETE CASCADE,
    segment_id BIGINT NOT NULL REFERENCES transcript_segment (id) ON DELETE CASCADE,
    status     TEXT NOT NULL,
    quote      TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (task_id, meeting_id)
);

CREATE INDEX follow_up_meeting_id_idx ON follow_up (meeting_id);
CREATE INDEX follow_up_segment_id_idx ON follow_up (segment_id);

CREATE TABLE clip (
    id          BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    meeting_id  BIGINT NOT NULL REFERENCES meeting (id) ON DELETE CASCADE,
    title       TEXT NOT NULL,
    start_ms    BIGINT NOT NULL,
    end_ms      BIGINT NOT NULL,
    status      TEXT NOT NULL,
    failure     TEXT,
    share_token TEXT,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    ready_at    TIMESTAMPTZ
);

CREATE UNIQUE INDEX clip_share_token_key ON clip (share_token);
CREATE INDEX clip_meeting_id_idx ON clip (meeting_id);
CREATE INDEX clip_processing_idx ON clip (status) WHERE status = 'processing';
