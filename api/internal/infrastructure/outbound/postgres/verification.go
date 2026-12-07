package postgres

import (
	"context"
	"errors"
	"fmt"

	"framenotes/api/internal/domain"
	"framenotes/api/internal/platform/database"

	"github.com/jackc/pgx/v5"
)

const verificationColumns = `id, task_id, version_id, status, COALESCE(verdict, ''), COALESCE(explanation, ''),
	COALESCE(confirmation, ''), COALESCE(confirmed_by, ''), confirmed_at, created_at, updated_at`

type VerificationRepository struct {
	db *database.DB
}

func NewVerificationRepository(db *database.DB) *VerificationRepository {
	return &VerificationRepository{db: db}
}

func scanVerification(row pgx.Row) (domain.Verification, error) {
	var verification domain.Verification
	var status, verdict, confirmation string
	err := row.Scan(&verification.ID, &verification.TaskID, &verification.VersionID, &status, &verdict, &verification.Explanation,
		&confirmation, &verification.ConfirmedBy, &verification.ConfirmedAt, &verification.CreatedAt, &verification.UpdatedAt)
	verification.Status = domain.VerificationStatus(status)
	verification.Verdict = domain.Verdict(verdict)
	verification.Confirmation = domain.Confirmation(confirmation)
	return verification, err
}

func (r *VerificationRepository) one(ctx context.Context, action, query string, arguments ...any) (domain.Verification, error) {
	verification, err := scanVerification(r.db.Conn(ctx).QueryRow(ctx, query, arguments...))
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Verification{}, domain.ErrVerificationNotFound
	}
	if err != nil {
		return domain.Verification{}, fmt.Errorf("%s: %w", action, err)
	}
	return verification, nil
}

func (r *VerificationRepository) many(ctx context.Context, action, query string, arguments ...any) ([]domain.Verification, error) {
	rows, err := r.db.Conn(ctx).Query(ctx, query, arguments...)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", action, err)
	}
	defer rows.Close()
	var verifications []domain.Verification
	for rows.Next() {
		verification, err := scanVerification(rows)
		if err != nil {
			return nil, fmt.Errorf("%s: scan: %w", action, err)
		}
		verifications = append(verifications, verification)
	}
	return verifications, rows.Err()
}

func (r *VerificationRepository) change(ctx context.Context, action, query string, arguments ...any) error {
	tag, err := r.db.Conn(ctx).Exec(ctx, query, arguments...)
	if err != nil {
		return fmt.Errorf("%s: %w", action, err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrVerificationNotFound
	}
	return nil
}

func (r *VerificationRepository) Find(ctx context.Context, id int64) (domain.Verification, error) {
	return r.one(ctx, "find verification", `SELECT `+verificationColumns+` FROM verification WHERE id = $1`, id)
}

func (r *VerificationRepository) FindForUpdate(ctx context.Context, id int64) (domain.Verification, error) {
	return r.one(ctx, "lock verification", `SELECT `+verificationColumns+` FROM verification WHERE id = $1 FOR UPDATE`, id)
}

func (r *VerificationRepository) FindByTaskAndVersion(ctx context.Context, taskID, versionID int64) (domain.Verification, error) {
	return r.one(ctx, "find verification by task and version", `
		SELECT `+verificationColumns+` FROM verification WHERE task_id = $1 AND version_id = $2`, taskID, versionID)
}

func (r *VerificationRepository) ListByProject(ctx context.Context, projectID int64) ([]domain.Verification, error) {
	return r.many(ctx, "list verifications of project", `
		SELECT v.id, v.task_id, v.version_id, v.status, COALESCE(v.verdict, ''), COALESCE(v.explanation, ''),
			COALESCE(v.confirmation, ''), COALESCE(v.confirmed_by, ''), v.confirmed_at, v.created_at, v.updated_at
		FROM verification v JOIN task t ON t.id = v.task_id
		WHERE t.project_id = $1 ORDER BY v.id`, projectID)
}

func (r *VerificationRepository) ListByStatus(ctx context.Context, status domain.VerificationStatus) ([]domain.Verification, error) {
	return r.many(ctx, "list verifications by status", `SELECT `+verificationColumns+` FROM verification WHERE status = $1 ORDER BY id`, string(status))
}

func (r *VerificationRepository) Create(ctx context.Context, taskID, versionID int64) (domain.Verification, error) {
	verification, err := scanVerification(r.db.Conn(ctx).QueryRow(ctx, `
		INSERT INTO verification (task_id, version_id, status) VALUES ($1, $2, 'pending')
		RETURNING `+verificationColumns, taskID, versionID))
	if err != nil {
		return domain.Verification{}, fmt.Errorf("create verification: %w", err)
	}
	return verification, nil
}

func (r *VerificationRepository) Complete(ctx context.Context, id int64, result domain.VerificationResult) error {
	return r.change(ctx, "complete verification", `
		UPDATE verification SET status = 'done', verdict = $2, explanation = $3, updated_at = NOW() WHERE id = $1`,
		id, string(result.Verdict), result.Explanation)
}

func (r *VerificationRepository) MarkFailed(ctx context.Context, id int64, reason string) error {
	return r.change(ctx, "mark verification failed", `
		UPDATE verification SET status = 'failed', verdict = NULL, explanation = $2, updated_at = NOW() WHERE id = $1`, id, reason)
}

func (r *VerificationRepository) MarkPending(ctx context.Context, id int64) error {
	return r.change(ctx, "mark verification pending", `
		UPDATE verification SET status = 'pending', verdict = NULL, explanation = NULL, updated_at = NOW() WHERE id = $1`, id)
}

func (r *VerificationRepository) Confirm(ctx context.Context, id int64, confirmation domain.Confirmation, by string) error {
	return r.change(ctx, "confirm verification", `
		UPDATE verification SET confirmation = $2, confirmed_by = $3, confirmed_at = NOW(), updated_at = NOW() WHERE id = $1`,
		id, string(confirmation), by)
}
