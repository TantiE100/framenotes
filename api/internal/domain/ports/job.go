package ports

import (
	"context"

	"framenotes/api/internal/domain"
)

type JobQueue interface {
	Enqueue(ctx context.Context, job domain.Job)
}
