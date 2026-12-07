package postgres_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"framenotes/api/internal/domain"
)

func TestEditorsAreCreatedAndFound(t *testing.T) {
	s := newStore(t)
	ctx := context.Background()
	created, err := s.editors.Create(ctx, domain.EditorProfile{Name: "Lucía Rojas", Email: "lucia@framenotes.local"}, "hash-1")
	if err != nil || created.ID == 0 || created.CreatedAt.IsZero() {
		t.Fatalf("create: %+v %v", created, err)
	}
	found, err := s.editors.Find(ctx, created.ID)
	if err != nil || found.Name != "Lucía Rojas" || found.Email != "lucia@framenotes.local" {
		t.Fatalf("find: %+v %v", found, err)
	}
	credentials, err := s.editors.FindCredentialsByEmail(ctx, "LUCIA@Framenotes.local")
	if err != nil || credentials.ID != created.ID || credentials.PasswordHash != "hash-1" {
		t.Fatalf("credentials are found without regard to case: %+v %v", credentials, err)
	}
}

func TestEditorLookupsReportMissingEditors(t *testing.T) {
	s := newStore(t)
	ctx := context.Background()
	if _, err := s.editors.Find(ctx, 999); !errors.Is(err, domain.ErrEditorNotFound) {
		t.Fatalf("find: %v", err)
	}
	if _, err := s.editors.FindCredentialsByEmail(ctx, "nobody@framenotes.local"); !errors.Is(err, domain.ErrEditorNotFound) {
		t.Fatalf("credentials: %v", err)
	}
}

func TestTheEmailOfAnEditorIsUniqueWithoutRegardToCase(t *testing.T) {
	s := newStore(t)
	ctx := context.Background()
	if _, err := s.editors.Create(ctx, domain.EditorProfile{Name: "A", Email: "dup@framenotes.local"}, "h"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.editors.Create(ctx, domain.EditorProfile{Name: "B", Email: "DUP@framenotes.local"}, "h"); !errors.Is(err, domain.ErrEmailTaken) {
		t.Fatalf("got %v", err)
	}
}

func TestSessionsLiveUntilExpiredOrRevoked(t *testing.T) {
	s := newStore(t)
	ctx := context.Background()
	live, expired, revoked := []byte("live"), []byte("expired"), []byte("revoked")
	if err := s.sessions.Create(ctx, live, s.editorID, time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if err := s.sessions.Create(ctx, expired, s.editorID, time.Now().Add(-time.Hour)); err != nil {
		t.Fatal(err)
	}
	if err := s.sessions.Create(ctx, revoked, s.editorID, time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if err := s.sessions.Revoke(ctx, revoked); err != nil {
		t.Fatal(err)
	}
	if id, found, err := s.sessions.Find(ctx, live); err != nil || !found || id != s.editorID {
		t.Fatalf("live: %d %v %v", id, found, err)
	}
	for name, hash := range map[string][]byte{"expired": expired, "revoked": revoked, "unknown": []byte("nope")} {
		if _, found, err := s.sessions.Find(ctx, hash); err != nil || found {
			t.Fatalf("%s must not be found: %v %v", name, found, err)
		}
	}
	if err := s.sessions.Create(ctx, []byte("another"), s.editorID, time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	var stored int
	if err := s.db.Conn(ctx).QueryRow(ctx, `SELECT count(*) FROM session WHERE token_hash = $1`, expired).Scan(&stored); err != nil || stored != 0 {
		t.Fatalf("creating a session sweeps the expired ones: %d %v", stored, err)
	}
}

func TestSessionOperationsReportDatabaseFailures(t *testing.T) {
	s := newStore(t)
	ctx := context.Background()
	if err := s.sessions.Create(ctx, []byte("orphan"), 9999, time.Now().Add(time.Hour)); err == nil {
		t.Fatal("a session needs an editor")
	}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if _, _, err := s.sessions.Find(cancelled, []byte("x")); err == nil {
		t.Fatal("find with a cancelled context")
	}
	if err := s.sessions.Revoke(cancelled, []byte("x")); err == nil {
		t.Fatal("revoke with a cancelled context")
	}
}
