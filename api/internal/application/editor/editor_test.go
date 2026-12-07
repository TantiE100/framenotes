package editor_test

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"

	"framenotes/api/internal/application/editor"
	"framenotes/api/internal/domain"
	"framenotes/api/internal/testsupport"
)

var errDatabase = errors.New("database unavailable")

type fixture struct {
	world   *testsupport.World
	useCase *editor.UseCase
}

func newFixture(t *testing.T) fixture {
	t.Helper()
	world := testsupport.NewWorld()
	useCase, err := editor.NewUseCase(world.Editors, world.Hasher, bytes.NewReader(bytes.Repeat([]byte{3, 77, 150}, 200)))
	if err != nil {
		t.Fatal(err)
	}
	world.Editors.Seed(domain.EditorProfile{Name: "Lucía Rojas", Email: "editor@framenotes.local"}, testsupport.HashOf("secret-1"))
	return fixture{world: world, useCase: useCase}
}

func TestLoginWithTheRightCredentials(t *testing.T) {
	f := newFixture(t)
	got, err := f.useCase.Login(context.Background(), "  EDITOR@framenotes.local ", "secret-1")
	if err != nil || got.Email != "editor@framenotes.local" || got.Name != "Lucía Rojas" {
		t.Fatalf("got %+v %v", got, err)
	}
}

func TestLoginNeverRevealsWhichFieldWasWrong(t *testing.T) {
	f := newFixture(t)
	cases := map[string][2]string{
		"wrong password": {"editor@framenotes.local", "nope"},
		"unknown email":  {"nobody@framenotes.local", "secret-1"},
	}
	for name, credentials := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := f.useCase.Login(context.Background(), credentials[0], credentials[1])
			if !errors.Is(err, domain.ErrInvalidCredentials) {
				t.Fatalf("got %v", err)
			}
		})
	}
}

func TestLoginRejectsEmptyFieldsWithTheirField(t *testing.T) {
	f := newFixture(t)
	if _, err := f.useCase.Login(context.Background(), "", "x"); !errors.Is(err, domain.ErrEmailRequired) {
		t.Fatalf("email: %v", err)
	}
	if _, err := f.useCase.Login(context.Background(), "a@b.co", ""); !errors.Is(err, domain.ErrPasswordRequired) {
		t.Fatalf("password: %v", err)
	}
}

func TestLoginReportsStoreFailuresAsFailures(t *testing.T) {
	f := newFixture(t)
	f.world.Editors.Fail("FindCredentialsByEmail", errDatabase)
	if _, err := f.useCase.Login(context.Background(), "editor@framenotes.local", "secret-1"); !errors.Is(err, errDatabase) {
		t.Fatalf("credentials: %v", err)
	}
	f.world.Editors.Heal("FindCredentialsByEmail")
	f.world.Editors.Fail("Find", errDatabase)
	if _, err := f.useCase.Login(context.Background(), "editor@framenotes.local", "secret-1"); !errors.Is(err, errDatabase) {
		t.Fatalf("find: %v", err)
	}
}

func TestFindReturnsTheEditorOrNotFound(t *testing.T) {
	f := newFixture(t)
	if got, err := f.useCase.Find(context.Background(), 1); err != nil || got.Name != "Lucía Rojas" {
		t.Fatalf("got %+v %v", got, err)
	}
	if _, err := f.useCase.Find(context.Background(), 9); !errors.Is(err, domain.ErrEditorNotFound) {
		t.Fatalf("got %v", err)
	}
}

func TestCreateReturnsAPasswordThatLogsIn(t *testing.T) {
	f := newFixture(t)
	created, password, err := f.useCase.Create(context.Background(), domain.EditorProfile{Name: " Mateo Vega ", Email: "Mateo@Framenotes.local"})
	if err != nil || created.Email != "mateo@framenotes.local" || created.Name != "Mateo Vega" || len(password) != domain.EditorPasswordLength {
		t.Fatalf("got %+v %q %v", created, password, err)
	}
	if _, err := f.useCase.Login(context.Background(), "mateo@framenotes.local", password); err != nil {
		t.Fatalf("the printed password must log in: %v", err)
	}
	if strings.Contains(created.Email, " ") {
		t.Fatal("email not normalized")
	}
}

func TestCreateRejectsWhatTheDomainRejects(t *testing.T) {
	f := newFixture(t)
	if _, _, err := f.useCase.Create(context.Background(), domain.EditorProfile{Name: "", Email: "a@b.co"}); !errors.Is(err, domain.ErrEditorNameRequired) {
		t.Fatalf("name: %v", err)
	}
	if _, _, err := f.useCase.Create(context.Background(), domain.EditorProfile{Name: "A", Email: "editor@framenotes.local"}); !errors.Is(err, domain.ErrEmailTaken) {
		t.Fatalf("taken: %v", err)
	}
}

func TestCreateFailsWhenRandomOrHashingFail(t *testing.T) {
	f := newFixture(t)
	short, err := editor.NewUseCase(f.world.Editors, f.world.Hasher, bytes.NewReader([]byte{1}))
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := short.Create(context.Background(), domain.EditorProfile{Name: "A", Email: "a@b.co"}); err == nil {
		t.Fatal("random ran out")
	}
	f.world.Hasher.Fail("Hash", errDatabase)
	if _, _, err := f.useCase.Create(context.Background(), domain.EditorProfile{Name: "A", Email: "a@b.co"}); !errors.Is(err, errDatabase) {
		t.Fatalf("hash: %v", err)
	}
	if f.world.Editors.Count() != 1 {
		t.Fatal("nothing is stored when hashing fails")
	}
}

func TestNewUseCaseFailsWhenHashingFails(t *testing.T) {
	world := testsupport.NewWorld()
	world.Hasher.Fail("Hash", errDatabase)
	if _, err := editor.NewUseCase(world.Editors, world.Hasher, bytes.NewReader(nil)); !errors.Is(err, errDatabase) {
		t.Fatalf("got %v", err)
	}
}
