package postgres

import (
	"context"
	"errors"
	"fmt"

	"framenotes/api/internal/domain"
	"framenotes/api/internal/platform/database"

	"github.com/jackc/pgx/v5"
)

const taskColumns = `t.id, t.project_id, t.version_id, t.title, t.at_ms,
	ARRAY(SELECT tc.comment_id FROM task_comment tc WHERE tc.task_id = t.id ORDER BY tc.comment_id), t.created_at`

type TaskRepository struct {
	db *database.DB
}

func NewTaskRepository(db *database.DB) *TaskRepository {
	return &TaskRepository{db: db}
}

func scanTask(row pgx.Row) (domain.Task, error) {
	var task domain.Task
	err := row.Scan(&task.ID, &task.ProjectID, &task.VersionID, &task.Title, &task.AtMs, &task.CommentIDs, &task.CreatedAt)
	return task, err
}

func (r *TaskRepository) Find(ctx context.Context, id int64) (domain.Task, error) {
	task, err := scanTask(r.db.Conn(ctx).QueryRow(ctx, `SELECT `+taskColumns+` FROM task t WHERE t.id = $1`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Task{}, domain.ErrTaskNotFound
	}
	if err != nil {
		return domain.Task{}, fmt.Errorf("find task %d: %w", id, err)
	}
	return task, nil
}

func (r *TaskRepository) ListByProject(ctx context.Context, projectID int64) ([]domain.Task, error) {
	rows, err := r.db.Conn(ctx).Query(ctx, `SELECT `+taskColumns+` FROM task t WHERE t.project_id = $1 ORDER BY t.at_ms, t.id`, projectID)
	if err != nil {
		return nil, fmt.Errorf("list tasks: %w", err)
	}
	defer rows.Close()
	var tasks []domain.Task
	for rows.Next() {
		task, err := scanTask(rows)
		if err != nil {
			return nil, fmt.Errorf("scan task: %w", err)
		}
		tasks = append(tasks, task)
	}
	return tasks, rows.Err()
}

func (r *TaskRepository) Create(ctx context.Context, draft domain.TaskDraft) (domain.Task, error) {
	task, err := scanTask(r.db.Conn(ctx).QueryRow(ctx, `
		WITH t AS (
			INSERT INTO task (project_id, version_id, title, at_ms) VALUES ($1, $2, $3, $4)
			RETURNING id, project_id, version_id, title, at_ms, created_at
		), linked AS (
			INSERT INTO task_comment (task_id, comment_id) SELECT t.id, UNNEST($5::bigint[]) FROM t
			RETURNING task_id, comment_id
		)
		SELECT t.id, t.project_id, t.version_id, t.title, t.at_ms,
			ARRAY(SELECT linked.comment_id FROM linked ORDER BY linked.comment_id), t.created_at
		FROM t`, draft.ProjectID, draft.VersionID, draft.Title, draft.AtMs, draft.CommentIDs))
	if err != nil {
		return domain.Task{}, fmt.Errorf("create task: %w", err)
	}
	return task, nil
}
