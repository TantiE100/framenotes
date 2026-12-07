package ports

import (
	"context"
	"errors"

	"framenotes/api/internal/domain"
)

var (
	ErrAIRefused     = errors.New("the AI refused the request")
	ErrAIInvalid     = errors.New("the AI answer does not meet its schema")
	ErrAIUnavailable = errors.New("the AI did not answer")
)

type SceneDescriber interface {
	Describe(ctx context.Context, batch domain.SceneBatch) ([]domain.SceneDescription, error)
}

type NoteWriter interface {
	Write(ctx context.Context, input domain.NotesInput) (domain.NotesDraft, error)
}

type FollowUpFinder interface {
	Find(ctx context.Context, input domain.FollowUpInput) ([]domain.FollowUpDraft, error)
}

type Answerer interface {
	Answer(ctx context.Context, input domain.AskInput, emit func(delta string) error) error
}
