package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"framenotes/api/internal/domain"
	"framenotes/api/internal/platform/database"

	"github.com/jackc/pgx/v5"
)

const versionColumns = `id, project_id, number, status, COALESCE(failure, ''),
	COALESCE(duration_ms, 0), COALESCE(frame_rate_num, 0), COALESCE(frame_rate_den, 0),
	COALESCE(width, 0), COALESCE(height, 0), COALESCE(has_audio, FALSE), waveform,
	COALESCE(decision, ''), COALESCE(decided_by, ''), decided_at, COALESCE(tasks_status, ''),
	created_at, ready_at`

type VersionRepository struct {
	db *database.DB
}

func NewVersionRepository(db *database.DB) *VersionRepository {
	return &VersionRepository{db: db}
}

func scanVersion(row pgx.Row) (domain.Version, error) {
	var version domain.Version
	var status, decision, tasksStatus string
	var waveform []byte
	err := row.Scan(&version.ID, &version.ProjectID, &version.Number, &status, &version.Failure,
		&version.Media.DurationMs, &version.Media.FrameRate.Num, &version.Media.FrameRate.Den,
		&version.Media.Width, &version.Media.Height, &version.Media.HasAudio, &waveform,
		&decision, &version.DecidedBy, &version.DecidedAt, &tasksStatus,
		&version.CreatedAt, &version.ReadyAt)
	if err != nil {
		return domain.Version{}, err
	}
	version.Status = domain.VersionStatus(status)
	version.Decision = domain.Decision(decision)
	version.TasksStatus = domain.TasksStatus(tasksStatus)
	if waveform != nil {
		if err := json.Unmarshal(waveform, &version.Waveform); err != nil {
			return domain.Version{}, fmt.Errorf("decode waveform: %w", err)
		}
	}
	return version, nil
}

func (r *VersionRepository) find(ctx context.Context, query string, action string, arguments ...any) (domain.Version, error) {
	version, err := scanVersion(r.db.Conn(ctx).QueryRow(ctx, query, arguments...))
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Version{}, domain.ErrVersionNotFound
	}
	if err != nil {
		return domain.Version{}, fmt.Errorf("%s: %w", action, err)
	}
	return version, nil
}

func (r *VersionRepository) list(ctx context.Context, query string, action string, arguments ...any) ([]domain.Version, error) {
	rows, err := r.db.Conn(ctx).Query(ctx, query, arguments...)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", action, err)
	}
	defer rows.Close()
	var versions []domain.Version
	for rows.Next() {
		version, err := scanVersion(rows)
		if err != nil {
			return nil, fmt.Errorf("%s: scan: %w", action, err)
		}
		versions = append(versions, version)
	}
	return versions, rows.Err()
}

func (r *VersionRepository) Find(ctx context.Context, id int64) (domain.Version, error) {
	return r.find(ctx, `SELECT `+versionColumns+` FROM version WHERE id = $1`, "find version", id)
}

func (r *VersionRepository) FindForUpdate(ctx context.Context, id int64) (domain.Version, error) {
	return r.find(ctx, `SELECT `+versionColumns+` FROM version WHERE id = $1 FOR UPDATE`, "lock version", id)
}

func (r *VersionRepository) FindByNumber(ctx context.Context, projectID int64, number int) (domain.Version, error) {
	return r.find(ctx, `SELECT `+versionColumns+` FROM version WHERE project_id = $1 AND number = $2
		ORDER BY (status = 'failed'), id DESC LIMIT 1`, "find version by number", projectID, number)
}

func (r *VersionRepository) ListByProject(ctx context.Context, projectID int64) ([]domain.Version, error) {
	return r.list(ctx, `SELECT `+versionColumns+` FROM version WHERE project_id = $1 ORDER BY number, id`, "list versions", projectID)
}

func (r *VersionRepository) ListByProjects(ctx context.Context, projectIDs []int64) ([]domain.Version, error) {
	return r.list(ctx, `SELECT `+versionColumns+` FROM version WHERE project_id = ANY($1) ORDER BY project_id, number, id`, "list versions of projects", projectIDs)
}

func (r *VersionRepository) ListByStatus(ctx context.Context, status domain.VersionStatus) ([]domain.Version, error) {
	return r.list(ctx, `SELECT `+versionColumns+` FROM version WHERE status = $1 ORDER BY id`, "list versions by status", string(status))
}

func (r *VersionRepository) ListByTasksStatus(ctx context.Context, status domain.TasksStatus) ([]domain.Version, error) {
	return r.list(ctx, `SELECT `+versionColumns+` FROM version WHERE tasks_status = $1 ORDER BY id`, "list versions by tasks status", string(status))
}

func (r *VersionRepository) Create(ctx context.Context, projectID int64, number int) (domain.Version, error) {
	version, err := scanVersion(r.db.Conn(ctx).QueryRow(ctx, `
		INSERT INTO version (project_id, number, status) VALUES ($1, $2, 'processing')
		RETURNING `+versionColumns, projectID, number))
	if err != nil {
		return domain.Version{}, fmt.Errorf("create version: %w", err)
	}
	return version, nil
}

func (r *VersionRepository) change(ctx context.Context, action string, query string, arguments ...any) error {
	tag, err := r.db.Conn(ctx).Exec(ctx, query, arguments...)
	if err != nil {
		return fmt.Errorf("%s: %w", action, err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrVersionNotFound
	}
	return nil
}

func (r *VersionRepository) MarkReady(ctx context.Context, id int64, media domain.VersionMedia, waveform []float64) error {
	encoded, err := json.Marshal(waveform)
	if err != nil {
		return fmt.Errorf("encode waveform: %w", err)
	}
	return r.change(ctx, "mark version ready", `
		UPDATE version SET status = 'ready', failure = NULL, duration_ms = $2, frame_rate_num = $3, frame_rate_den = $4,
			width = $5, height = $6, has_audio = $7, waveform = $8, ready_at = NOW()
		WHERE id = $1`, id, media.DurationMs, media.FrameRate.Num, media.FrameRate.Den, media.Width, media.Height, media.HasAudio, encoded)
}

func (r *VersionRepository) MarkFailed(ctx context.Context, id int64, failure string) error {
	return r.change(ctx, "mark version failed", `UPDATE version SET status = 'failed', failure = $2 WHERE id = $1`, id, failure)
}

func (r *VersionRepository) Decide(ctx context.Context, id int64, decision domain.Decision, by string) error {
	return r.change(ctx, "decide version", `
		UPDATE version SET decision = $2, decided_by = $3, decided_at = NOW() WHERE id = $1`, id, string(decision), by)
}

func (r *VersionRepository) UpdateTasksStatus(ctx context.Context, id int64, status domain.TasksStatus) error {
	return r.change(ctx, "update tasks status", `UPDATE version SET tasks_status = NULLIF($2, '') WHERE id = $1`, id, string(status))
}
