package domain

import (
	"errors"
	"strings"
	"testing"
)

func TestSignupNormalize(t *testing.T) {
	cases := []struct {
		name   string
		input  Signup
		want   error
		wanted AccountProfile
	}{
		{"valid", Signup{Name: "  Lucía Rivas ", Email: " Lucia@Example.com ", Password: "cuaderno-de-notas"}, nil, AccountProfile{Name: "Lucía Rivas", Email: "lucia@example.com"}},
		{"name empty", Signup{Name: " ", Email: "a@example.com", Password: "12345678"}, ErrAccountNameRequired, AccountProfile{}},
		{"name control", Signup{Name: "A\x00", Email: "a@example.com", Password: "12345678"}, ErrAccountNameRequired, AccountProfile{}},
		{"name at limit", Signup{Name: strings.Repeat("a", 80), Email: "a@example.com", Password: "12345678"}, nil, AccountProfile{Name: strings.Repeat("a", 80), Email: "a@example.com"}},
		{"name over limit", Signup{Name: strings.Repeat("a", 81), Email: "a@example.com", Password: "12345678"}, ErrAccountNameTooLong, AccountProfile{}},
		{"email empty", Signup{Name: "A", Email: "", Password: "12345678"}, ErrEmailRequired, AccountProfile{}},
		{"email invalid", Signup{Name: "A", Email: "sin-arroba", Password: "12345678"}, ErrEmailInvalid, AccountProfile{}},
		{"email without domain dot", Signup{Name: "A", Email: "a@localhost", Password: "12345678"}, ErrEmailInvalid, AccountProfile{}},
		{"email display name", Signup{Name: "A", Email: "Ana <a@example.com>", Password: "12345678"}, ErrEmailInvalid, AccountProfile{}},
		{"email too long", Signup{Name: "A", Email: strings.Repeat("a", 250) + "@e.co", Password: "12345678"}, ErrEmailTooLong, AccountProfile{}},
		{"password empty", Signup{Name: "A", Email: "a@example.com", Password: ""}, ErrPasswordRequired, AccountProfile{}},
		{"password short", Signup{Name: "A", Email: "a@example.com", Password: "1234567"}, ErrPasswordTooShort, AccountProfile{}},
		{"password at minimum", Signup{Name: "A", Email: "a@example.com", Password: "12345678"}, nil, AccountProfile{Name: "A", Email: "a@example.com"}},
		{"password at maximum", Signup{Name: "A", Email: "a@example.com", Password: strings.Repeat("a", 72)}, nil, AccountProfile{Name: "A", Email: "a@example.com"}},
		{"password over maximum", Signup{Name: "A", Email: "a@example.com", Password: strings.Repeat("a", 73)}, ErrPasswordTooLong, AccountProfile{}},
		{"password counts bytes", Signup{Name: "A", Email: "a@example.com", Password: strings.Repeat("ñ", 37)}, ErrPasswordTooLong, AccountProfile{}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := c.input.Normalize()
			if !errors.Is(err, c.want) && err != c.want {
				t.Fatalf("expected %v, got %v", c.want, err)
			}
			if err == nil && got != c.wanted {
				t.Fatalf("expected %+v, got %+v", c.wanted, got)
			}
		})
	}
}

func TestValidateCredentials(t *testing.T) {
	cases := []struct {
		email, password string
		want            error
	}{
		{"a@example.com", "x", nil},
		{" ", "x", ErrEmailRequired},
		{strings.Repeat("a", 255), "x", ErrEmailTooLong},
		{"a@example.com", "", ErrPasswordRequired},
		{"a@example.com", strings.Repeat("a", 73), ErrPasswordTooLong},
	}
	for _, c := range cases {
		if got := ValidateCredentials(c.email, c.password); got != c.want {
			t.Errorf("%q: expected %v, got %v", c.email, c.want, got)
		}
	}
}

func TestEmailTakenIsAFieldConflict(t *testing.T) {
	if ErrEmailTaken.Kind != ErrorKindConflict || ErrEmailTaken.Code != "email_taken" || ErrEmailTaken.Field != "email" {
		t.Fatalf("unexpected error %+v", ErrEmailTaken)
	}
}
