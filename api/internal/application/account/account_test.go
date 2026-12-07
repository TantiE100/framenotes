package account_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"framenotes/api/internal/application/account"
	"framenotes/api/internal/domain"
	"framenotes/api/internal/testsupport"
)

func newService(t *testing.T) (*account.Service, *testsupport.Env) {
	t.Helper()
	env := testsupport.NewEnv(t)
	return account.NewService(env.Accounts, env.Hasher), env
}

func TestSignupCreatesTheAccountWithNormalizedData(t *testing.T) {
	service, _ := newService(t)
	created, err := service.Signup(context.Background(), domain.Signup{Name: "  Ana Pérez ", Email: " ANA@Example.com ", Password: "secret-123"})
	if err != nil {
		t.Fatal(err)
	}
	if created.Name != "Ana Pérez" || created.Email != "ana@example.com" || created.ID == 0 {
		t.Fatalf("account = %+v", created)
	}
}

func TestSignupRejectsInvalidDataAndDuplicates(t *testing.T) {
	service, _ := newService(t)
	valid := domain.Signup{Name: "Ana", Email: "ana@example.com", Password: "secret-123"}
	cases := []struct {
		name   string
		mutate func(*domain.Signup)
		want   error
	}{
		{"empty name", func(s *domain.Signup) { s.Name = " " }, domain.ErrAccountNameRequired},
		{"long name", func(s *domain.Signup) { s.Name = strings.Repeat("a", 81) }, domain.ErrAccountNameTooLong},
		{"bad email", func(s *domain.Signup) { s.Email = "nope" }, domain.ErrEmailInvalid},
		{"short password", func(s *domain.Signup) { s.Password = "short" }, domain.ErrPasswordTooShort},
		{"long password", func(s *domain.Signup) { s.Password = strings.Repeat("a", 73) }, domain.ErrPasswordTooLong},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			input := valid
			tc.mutate(&input)
			if _, err := service.Signup(context.Background(), input); !errors.Is(err, tc.want) {
				t.Fatalf("err = %v, want %v", err, tc.want)
			}
		})
	}
	if _, err := service.Signup(context.Background(), valid); err != nil {
		t.Fatal(err)
	}
	if _, err := service.Signup(context.Background(), valid); !errors.Is(err, domain.ErrEmailTaken) {
		t.Fatalf("err = %v", err)
	}
}

func TestSignupAcceptsLimits(t *testing.T) {
	service, _ := newService(t)
	_, err := service.Signup(context.Background(), domain.Signup{Name: strings.Repeat("a", 80), Email: "limits@example.com", Password: strings.Repeat("a", 72)})
	if err != nil {
		t.Fatal(err)
	}
	_, err = service.Signup(context.Background(), domain.Signup{Name: "Ana", Email: "eight@example.com", Password: "12345678"})
	if err != nil {
		t.Fatal(err)
	}
}

func TestLoginChecksTheCredentials(t *testing.T) {
	service, _ := newService(t)
	signup := domain.Signup{Name: "Ana", Email: "ana@example.com", Password: "secret-123"}
	created, err := service.Signup(context.Background(), signup)
	if err != nil {
		t.Fatal(err)
	}
	got, err := service.Login(context.Background(), "ANA@example.com", "secret-123")
	if err != nil || got.ID != created.ID {
		t.Fatalf("login = %+v, %v", got, err)
	}
	for _, tc := range []struct{ email, password string }{{"ana@example.com", "wrong-pass"}, {"nobody@example.com", "secret-123"}} {
		if _, err := service.Login(context.Background(), tc.email, tc.password); !errors.Is(err, domain.ErrInvalidCredentials) {
			t.Fatalf("login(%s) = %v", tc.email, err)
		}
	}
	if _, err := service.Login(context.Background(), "", "secret-123"); !errors.Is(err, domain.ErrEmailRequired) {
		t.Fatalf("err = %v", err)
	}
}

func TestMeFindsTheAccount(t *testing.T) {
	service, env := newService(t)
	created := env.Account(t, "me@example.com")
	got, err := service.Me(context.Background(), created.ID)
	if err != nil || got.Email != "me@example.com" {
		t.Fatalf("me = %+v, %v", got, err)
	}
	if _, err := service.Me(context.Background(), 999); !errors.Is(err, domain.ErrAccountNotFound) {
		t.Fatalf("err = %v", err)
	}
}

func TestDatabaseFailuresAreReported(t *testing.T) {
	service, env := newService(t)
	env.Account(t, "down@example.com")
	env.Break(t, "account")
	if _, err := service.Login(context.Background(), "down@example.com", "secret-123"); err == nil || errors.Is(err, domain.ErrInvalidCredentials) {
		t.Fatalf("err = %v", err)
	}
}
