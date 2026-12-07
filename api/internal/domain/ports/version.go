package ports

import (
	"context"

	"framenotes/api/internal/domain"
)

type VersionRepository interface {
	Find(ctx context.Context, id int64) (domain.Version, error)
	FindForUpdate(ctx context.Context, id int64) (domain.Version, error)
	FindByNumber(ctx context.Context, projectID int64, number int) (domain.Version, error)
	ListByProject(ctx context.Context, projectID int64) ([]domain.Version, error)
	ListByProjects(ctx context.Context, projectIDs []int64) ([]domain.Version, error)
	ListByStatus(ctx context.Context, status domain.VersionStatus) ([]domain.Version, error)
	ListByTasksStatus(ctx context.Context, status domain.TasksStatus) ([]domain.Version, error)
	Create(ctx context.Context, projectID int64, number int) (domain.Version, error)
	MarkReady(ctx context.Context, id int64, media domain.VersionMedia, waveform []float64) error
	MarkFailed(ctx context.Context, id int64, failure string) error
	Decide(ctx context.Context, id int64, decision domain.Decision, by string) error
	UpdateTasksStatus(ctx context.Context, id int64, status domain.TasksStatus) error
}
