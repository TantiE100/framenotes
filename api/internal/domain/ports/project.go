package ports

import (
	"context"

	"framenotes/api/internal/domain"
)

type ProjectRepository interface {
	Find(ctx context.Context, id int64) (domain.Project, error)
	FindForUpdate(ctx context.Context, id int64) (domain.Project, error)
	FindByReviewToken(ctx context.Context, token string) (domain.Project, error)
	List(ctx context.Context) ([]domain.Project, error)
	Create(ctx context.Context, draft domain.ProjectDraft, reviewToken string, createdBy int64) (domain.Project, error)
	Touch(ctx context.Context, id int64) error
}
