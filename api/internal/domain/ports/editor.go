package ports

import (
	"context"

	"framenotes/api/internal/domain"
)

type EditorRepository interface {
	Find(ctx context.Context, id int64) (domain.Editor, error)
	FindCredentialsByEmail(ctx context.Context, email string) (domain.EditorCredentials, error)
	Create(ctx context.Context, profile domain.EditorProfile, passwordHash string) (domain.Editor, error)
}

type PasswordHasher interface {
	Hash(ctx context.Context, password string) (string, error)
	Matches(ctx context.Context, hash, password string) bool
}
