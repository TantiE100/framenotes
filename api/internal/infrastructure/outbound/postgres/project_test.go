package postgres_test

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"framenotes/api/internal/domain"
)

func TestProjectsAreCreatedAndFoundByIdAndToken(t *testing.T) {
	s := newStore(t)
	ctx := context.Background()
	created, err := s.projects.Create(ctx, domain.ProjectDraft{Name: "Spot Verano", Client: "Andina Films"}, "review-token-1", s.editorID)
	if err != nil || created.ID == 0 || created.CreatedBy != s.editorID {
		t.Fatalf("create: %+v %v", created, err)
	}
	byID, err := s.projects.Find(ctx, created.ID)
	if err != nil || byID != created {
		t.Fatalf("by id: %+v %v", byID, err)
	}
	byToken, err := s.projects.FindByReviewToken(ctx, "review-token-1")
	if err != nil || byToken.ID != created.ID {
		t.Fatalf("by token: %+v %v", byToken, err)
	}
	locked, err := s.projects.FindForUpdate(ctx, created.ID)
	if err != nil || locked.ID != created.ID {
		t.Fatalf("for update: %+v %v", locked, err)
	}
}

func TestMissingProjectsReportTheRightErrors(t *testing.T) {
	s := newStore(t)
	ctx := context.Background()
	if _, err := s.projects.Find(ctx, 999); !errors.Is(err, domain.ErrProjectNotFound) {
		t.Fatalf("find: %v", err)
	}
	if _, err := s.projects.FindForUpdate(ctx, 999); !errors.Is(err, domain.ErrProjectNotFound) {
		t.Fatalf("for update: %v", err)
	}
	if _, err := s.projects.FindByReviewToken(ctx, "missing"); !errors.Is(err, domain.ErrReviewLinkInvalid) {
		t.Fatalf("token: %v", err)
	}
	if err := s.projects.Touch(ctx, 999); !errors.Is(err, domain.ErrProjectNotFound) {
		t.Fatalf("touch: %v", err)
	}
}

func TestProjectsAreListedByLastActivity(t *testing.T) {
	s := newStore(t)
	ctx := context.Background()
	first, second, third := s.project(t), s.project(t), s.project(t)
	time.Sleep(5 * time.Millisecond)
	if err := s.projects.Touch(ctx, first.ID); err != nil {
		t.Fatal(err)
	}
	listed, err := s.projects.List(ctx)
	if err != nil || len(listed) != 3 {
		t.Fatalf("list: %+v %v", listed, err)
	}
	if listed[0].ID != first.ID || listed[1].ID != third.ID || listed[2].ID != second.ID {
		t.Fatalf("the touched project first, then the newest: %d %d %d", listed[0].ID, listed[1].ID, listed[2].ID)
	}
	if !listed[0].UpdatedAt.After(first.UpdatedAt) {
		t.Fatal("touch moves updated_at")
	}
}

func TestReviewTokensAreUnique(t *testing.T) {
	s := newStore(t)
	ctx := context.Background()
	if _, err := s.projects.Create(ctx, domain.ProjectDraft{Name: "A", Client: "B"}, "same", s.editorID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.projects.Create(ctx, domain.ProjectDraft{Name: "A", Client: "B"}, "same", s.editorID); err == nil {
		t.Fatal("a token cannot repeat")
	}
}

func TestFindForUpdateMakesAConcurrentLockWait(t *testing.T) {
	s := newStore(t)
	project := s.project(t)
	holding, release := make(chan struct{}), make(chan struct{})
	var secondAcquired atomic.Bool
	done := make(chan error, 2)
	go func() {
		done <- s.db.InTx(context.Background(), func(ctx context.Context) error {
			if _, err := s.projects.FindForUpdate(ctx, project.ID); err != nil {
				return err
			}
			close(holding)
			<-release
			return nil
		})
	}()
	<-holding
	go func() {
		done <- s.db.InTx(context.Background(), func(ctx context.Context) error {
			_, err := s.projects.FindForUpdate(ctx, project.ID)
			secondAcquired.Store(true)
			return err
		})
	}()
	time.Sleep(200 * time.Millisecond)
	if secondAcquired.Load() {
		t.Fatal("the second lock must wait for the first transaction")
	}
	close(release)
	for range 2 {
		if err := <-done; err != nil {
			t.Fatal(err)
		}
	}
	if !secondAcquired.Load() {
		t.Fatal("the second lock proceeds once the first ends")
	}
}

func TestListingProjectsReportsDatabaseFailures(t *testing.T) {
	s := newStore(t)
	cancelled, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := s.projects.List(cancelled); err == nil {
		t.Fatal("cancelled list")
	}
	if _, err := s.projects.Find(cancelled, 1); err == nil || errors.Is(err, domain.ErrProjectNotFound) {
		t.Fatalf("a technical failure is not a not-found: %v", err)
	}
	if err := s.projects.Touch(cancelled, 1); err == nil {
		t.Fatal("cancelled touch")
	}
	if _, err := s.projects.Create(context.Background(), domain.ProjectDraft{Name: "x", Client: "y"}, "t", 9999); err == nil {
		t.Fatal("a project needs an editor")
	}
}
