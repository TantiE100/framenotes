package ports

import (
	"context"

	"framenotes/api/internal/domain"
)

type TaskRepository interface {
	Find(ctx context.Context, id int64) (domain.Task, error)
	ListByProject(ctx context.Context, projectID int64) ([]domain.Task, error)
	Create(ctx context.Context, draft domain.TaskDraft) (domain.Task, error)
}

type VerificationRepository interface {
	Find(ctx context.Context, id int64) (domain.Verification, error)
	FindForUpdate(ctx context.Context, id int64) (domain.Verification, error)
	FindByTaskAndVersion(ctx context.Context, taskID, versionID int64) (domain.Verification, error)
	ListByProject(ctx context.Context, projectID int64) ([]domain.Verification, error)
	ListByStatus(ctx context.Context, status domain.VerificationStatus) ([]domain.Verification, error)
	Create(ctx context.Context, taskID, versionID int64) (domain.Verification, error)
	Complete(ctx context.Context, id int64, result domain.VerificationResult) error
	MarkFailed(ctx context.Context, id int64, reason string) error
	MarkPending(ctx context.Context, id int64) error
	Confirm(ctx context.Context, id int64, confirmation domain.Confirmation, by string) error
}

type TranscriptRepository interface {
	ListByVersion(ctx context.Context, versionID int64) ([]domain.TranscriptSegment, error)
	Replace(ctx context.Context, versionID int64, segments []domain.TranscriptSegment) error
}
