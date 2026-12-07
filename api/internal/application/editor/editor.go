package editor

import (
	"context"
	"errors"
	"fmt"
	"io"

	"framenotes/api/internal/domain"
	"framenotes/api/internal/domain/ports"
)

const dummyPassword = "framenotes-timing-equalizer"

type UseCase struct {
	editors   ports.EditorRepository
	hasher    ports.PasswordHasher
	random    io.Reader
	dummyHash string
}

func NewUseCase(editors ports.EditorRepository, hasher ports.PasswordHasher, random io.Reader) (*UseCase, error) {
	dummyHash, err := hasher.Hash(context.Background(), dummyPassword)
	if err != nil {
		return nil, fmt.Errorf("prepare timing hash: %w", err)
	}
	return &UseCase{editors: editors, hasher: hasher, random: random, dummyHash: dummyHash}, nil
}

func (u *UseCase) Login(ctx context.Context, email, password string) (domain.Editor, error) {
	if err := domain.ValidateCredentials(email, password); err != nil {
		return domain.Editor{}, err
	}
	credentials, err := u.editors.FindCredentialsByEmail(ctx, domain.NormalizeEmail(email))
	if errors.Is(err, domain.ErrEditorNotFound) {
		u.hasher.Matches(ctx, u.dummyHash, password)
		return domain.Editor{}, domain.ErrInvalidCredentials
	}
	if err != nil {
		return domain.Editor{}, err
	}
	if !u.hasher.Matches(ctx, credentials.PasswordHash, password) {
		return domain.Editor{}, domain.ErrInvalidCredentials
	}
	return u.editors.Find(ctx, credentials.ID)
}

func (u *UseCase) Find(ctx context.Context, id int64) (domain.Editor, error) {
	return u.editors.Find(ctx, id)
}

func (u *UseCase) Create(ctx context.Context, profile domain.EditorProfile) (domain.Editor, string, error) {
	normalized, err := profile.Normalize()
	if err != nil {
		return domain.Editor{}, "", err
	}
	password, err := domain.NewPassword(u.random)
	if err != nil {
		return domain.Editor{}, "", err
	}
	hash, err := u.hasher.Hash(ctx, password)
	if err != nil {
		return domain.Editor{}, "", fmt.Errorf("hash password: %w", err)
	}
	created, err := u.editors.Create(ctx, normalized, hash)
	if err != nil {
		return domain.Editor{}, "", err
	}
	return created, password, nil
}
