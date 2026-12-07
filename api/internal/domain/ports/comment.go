package ports

import (
	"context"

	"framenotes/api/internal/domain"
)

type CommentRepository interface {
	Find(ctx context.Context, id int64) (domain.Comment, error)
	ListByVersion(ctx context.Context, versionID int64) ([]domain.Comment, error)
	ListByProject(ctx context.Context, projectID int64) ([]domain.Comment, error)
	Create(ctx context.Context, versionID int64, draft domain.CommentDraft) (domain.Comment, error)
	Update(ctx context.Context, id int64, edit domain.CommentEdit) (domain.Comment, error)
	Delete(ctx context.Context, id int64) error
	MarkNoChange(ctx context.Context, ids []int64) error
}
