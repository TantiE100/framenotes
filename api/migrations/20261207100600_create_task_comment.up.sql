CREATE TABLE task_comment (
    task_id    BIGINT NOT NULL REFERENCES task (id),
    comment_id BIGINT NOT NULL REFERENCES comment (id),
    PRIMARY KEY (task_id, comment_id)
);

CREATE INDEX task_comment_comment_id_idx ON task_comment (comment_id);
