package account

import (
	"context"
	"errors"

	"framenotes/api/internal/domain"
	"framenotes/api/internal/domain/ports"
)

type Service struct {
	accounts ports.AccountRepository
	hasher   ports.PasswordHasher
}

func New(accounts ports.AccountRepository, hasher ports.PasswordHasher) *Service {
	return &Service{accounts: accounts, hasher: hasher}
}

func (s *Service) Signup(ctx context.Context, input domain.Signup) (domain.Account, error) {
	profile, err := input.Normalize()
	if err != nil {
		return domain.Account{}, err
	}
	hash, err := s.hasher.Hash(ctx, input.Password)
	if err != nil {
		return domain.Account{}, err
	}
	return s.accounts.Create(ctx, profile, hash)
}

func (s *Service) Login(ctx context.Context, email, password string) (domain.Account, error) {
	if err := domain.ValidateCredentials(email, password); err != nil {
		return domain.Account{}, err
	}
	credentials, err := s.accounts.FindCredentialsByEmail(ctx, domain.NormalizeEmail(email))
	if errors.Is(err, domain.ErrAccountNotFound) {
		s.hasher.Matches(ctx, dummyHash, password)
		return domain.Account{}, domain.ErrInvalidCredentials
	}
	if err != nil {
		return domain.Account{}, err
	}
	if !s.hasher.Matches(ctx, credentials.PasswordHash, password) {
		return domain.Account{}, domain.ErrInvalidCredentials
	}
	return s.accounts.Find(ctx, credentials.ID)
}

func (s *Service) Me(ctx context.Context, id int64) (domain.Account, error) {
	return s.accounts.Find(ctx, id)
}

const dummyHash = "$2a$10$7EqJtq98hPqEX7fNZaFWoOa5H7hQ5rQk5Vf0m0Yb4m4m4m4m4m4m4"
