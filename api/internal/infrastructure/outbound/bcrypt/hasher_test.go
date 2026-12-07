package bcrypt

import (
	"context"
	"strings"
	"testing"
)

func TestHashAndMatch(t *testing.T) {
	hasher := NewHasher(MinCost)
	hash, err := hasher.Hash(context.Background(), "admin-secret-1")
	if err != nil || hash == "admin-secret-1" || !strings.HasPrefix(hash, "$2") {
		t.Fatalf("the password must be stored as a bcrypt hash: %q %v", hash, err)
	}
	if !hasher.Matches(context.Background(), hash, "admin-secret-1") || hasher.Matches(context.Background(), hash, "admin-secret-2") || hasher.Matches(context.Background(), "not a hash", "admin-secret-1") {
		t.Fatal("only the original password matches")
	}
	if other, _ := hasher.Hash(context.Background(), "admin-secret-1"); other == hash {
		t.Fatal("each hash carries its own salt")
	}
	if _, err := hasher.Hash(context.Background(), strings.Repeat("a", 73)); err == nil {
		t.Fatal("bcrypt rejects passwords longer than 72 bytes")
	}
}
