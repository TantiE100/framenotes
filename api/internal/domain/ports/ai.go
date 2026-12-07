package ports

import (
	"context"

	"framenotes/api/internal/domain"
)

type TaskWriter interface {
	Propose(ctx context.Context, input domain.TaskInput) (domain.TaskProposal, error)
}

type ChangeVerifier interface {
	Verify(ctx context.Context, input domain.VerificationInput) (domain.VerificationResult, error)
}

type Assistant interface {
	Answer(ctx context.Context, digest domain.ProjectDigest, conversation []domain.ChatMessage, emit func(delta string) error) error
}
