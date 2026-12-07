package ports

import (
	"context"

	"framenotes/api/internal/domain"
)

type JobQueue interface {
	Enqueue(ctx context.Context, job domain.Job)
}

type RunEvents interface {
	Open(run domain.Run)
	Update(runID int64, mutate func(run *domain.Run), event *domain.RunEvent)
	Close(runID int64)
}
