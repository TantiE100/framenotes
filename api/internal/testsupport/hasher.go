package testsupport

import (
	"context"
	"strings"
)

const hashPrefix = "hashed:"

type Hasher struct {
	Failures
}

func (h *Hasher) Hash(_ context.Context, password string) (string, error) {
	if err := h.check("Hash"); err != nil {
		return "", err
	}
	return hashPrefix + password, nil
}

func (h *Hasher) Matches(_ context.Context, hash, password string) bool {
	return strings.TrimPrefix(hash, hashPrefix) == password && strings.HasPrefix(hash, hashPrefix)
}

func HashOf(password string) string {
	return hashPrefix + password
}
