package bcrypt

import (
	"context"
	"fmt"

	crypto "golang.org/x/crypto/bcrypt"
)

const (
	DefaultCost = crypto.DefaultCost
	MinCost     = crypto.MinCost
)

type Hasher struct {
	cost int
}

func NewHasher(cost int) *Hasher {
	return &Hasher{cost: cost}
}

func (h *Hasher) Hash(_ context.Context, password string) (string, error) {
	hash, err := crypto.GenerateFromPassword([]byte(password), h.cost)
	if err != nil {
		return "", fmt.Errorf("hash password: %w", err)
	}
	return string(hash), nil
}

func (h *Hasher) Matches(_ context.Context, hash, password string) bool {
	return crypto.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}
