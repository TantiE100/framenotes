package bcrypt

import (
	"context"
	"strings"
	"testing"
)

func TestHashAndMatch(t *testing.T) {
	ctx := context.Background()
	hasher := NewHasher(MinCost)
	hash, err := hasher.Hash(ctx, "una contraseña")
	if err != nil || hash == "una contraseña" {
		t.Fatalf("%q %v", hash, err)
	}
	if !hasher.Matches(ctx, hash, "una contraseña") || hasher.Matches(ctx, hash, "otra") || hasher.Matches(ctx, "no es un hash", "una contraseña") {
		t.Fatal("matching")
	}
	other, _ := hasher.Hash(ctx, "una contraseña")
	if other == hash {
		t.Fatal("hashes are salted")
	}
}

func TestHashRejectsWhatBcryptCannotTake(t *testing.T) {
	if _, err := NewHasher(MinCost).Hash(context.Background(), strings.Repeat("a", 73)); err == nil {
		t.Fatal("more than 72 bytes fails")
	}
}
