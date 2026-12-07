package postgres_test

import (
	"context"
	"errors"
	"testing"

	"framenotes/api/internal/domain"
)

type scenario struct {
	project domain.Project
	v1, v2  domain.Version
	task    domain.Task
}

func newScenario(t *testing.T, s *store) scenario {
	t.Helper()
	ctx := context.Background()
	project := s.project(t)
	v1 := s.readyVersion(t, project.ID, 1)
	v2 := s.readyVersion(t, project.ID, 2)
	comment := s.comment(t, v1.ID, 30)
	task, err := s.tasks.Create(ctx, domain.TaskDraft{ProjectID: project.ID, VersionID: v1.ID, Title: "Cambiar la música", AtMs: 1000, CommentIDs: []int64{comment.ID}})
	if err != nil {
		t.Fatal(err)
	}
	return scenario{project: project, v1: v1, v2: v2, task: task}
}

func TestAVerificationStartsPendingAndIsUniquePerTaskAndVersion(t *testing.T) {
	s := newStore(t)
	ctx := context.Background()
	sc := newScenario(t, s)
	created, err := s.verifications.Create(ctx, sc.task.ID, sc.v2.ID)
	if err != nil {
		t.Fatal(err)
	}
	if created.Status != domain.VerificationStatusPending || created.Verdict != domain.VerdictNone || created.Confirmation != domain.ConfirmationNone || created.ConfirmedAt != nil || created.Explanation != "" {
		t.Fatalf("got %+v", created)
	}
	if _, err := s.verifications.Create(ctx, sc.task.ID, sc.v2.ID); err == nil {
		t.Fatal("one verification per task and version")
	}
	byPair, err := s.verifications.FindByTaskAndVersion(ctx, sc.task.ID, sc.v2.ID)
	if err != nil || byPair.ID != created.ID {
		t.Fatalf("by pair: %+v %v", byPair, err)
	}
	locked, err := s.verifications.FindForUpdate(ctx, created.ID)
	if err != nil || locked.ID != created.ID {
		t.Fatalf("for update: %+v %v", locked, err)
	}
}

func TestAVerificationCompletesFailsRetriesAndIsConfirmed(t *testing.T) {
	s := newStore(t)
	ctx := context.Background()
	sc := newScenario(t, s)
	created, _ := s.verifications.Create(ctx, sc.task.ID, sc.v2.ID)

	if err := s.verifications.MarkFailed(ctx, created.ID, "La IA no pudo verificar esta tarea."); err != nil {
		t.Fatal(err)
	}
	failed, _ := s.verifications.Find(ctx, created.ID)
	if failed.Status != domain.VerificationStatusFailed || failed.Explanation != "La IA no pudo verificar esta tarea." || failed.Verdict != domain.VerdictNone {
		t.Fatalf("failed: %+v", failed)
	}
	if err := s.verifications.MarkPending(ctx, created.ID); err != nil {
		t.Fatal(err)
	}
	pending, _ := s.verifications.Find(ctx, created.ID)
	if pending.Status != domain.VerificationStatusPending || pending.Explanation != "" {
		t.Fatalf("pending again: %+v", pending)
	}
	if err := s.verifications.Complete(ctx, created.ID, domain.VerificationResult{Verdict: domain.VerdictResolved, Explanation: "El logo ahora es más grande."}); err != nil {
		t.Fatal(err)
	}
	if err := s.verifications.Confirm(ctx, created.ID, domain.ConfirmationClosed, "Lucía Rojas"); err != nil {
		t.Fatal(err)
	}
	done, _ := s.verifications.Find(ctx, created.ID)
	if done.Status != domain.VerificationStatusDone || done.Verdict != domain.VerdictResolved || done.Explanation != "El logo ahora es más grande." ||
		done.Confirmation != domain.ConfirmationClosed || done.ConfirmedBy != "Lucía Rojas" || done.ConfirmedAt == nil || !done.UpdatedAt.After(done.CreatedAt) {
		t.Fatalf("done: %+v", done)
	}
}

func TestVerificationListings(t *testing.T) {
	s := newStore(t)
	ctx := context.Background()
	sc := newScenario(t, s)
	otherProject := s.project(t)
	otherVersion := s.readyVersion(t, otherProject.ID, 1)
	otherComment := s.comment(t, otherVersion.ID, 1)
	otherTask, _ := s.tasks.Create(ctx, domain.TaskDraft{ProjectID: otherProject.ID, VersionID: otherVersion.ID, Title: "x", CommentIDs: []int64{otherComment.ID}})
	mine, _ := s.verifications.Create(ctx, sc.task.ID, sc.v2.ID)
	foreign, _ := s.verifications.Create(ctx, otherTask.ID, otherVersion.ID)
	if err := s.verifications.Complete(ctx, foreign.ID, domain.VerificationResult{Verdict: domain.VerdictUnconfirmed, Explanation: "x"}); err != nil {
		t.Fatal(err)
	}
	byProject, err := s.verifications.ListByProject(ctx, sc.project.ID)
	if err != nil || len(byProject) != 1 || byProject[0].ID != mine.ID {
		t.Fatalf("by project: %+v %v", byProject, err)
	}
	pending, err := s.verifications.ListByStatus(ctx, domain.VerificationStatusPending)
	if err != nil || len(pending) != 1 || pending[0].ID != mine.ID {
		t.Fatalf("by status: %+v %v", pending, err)
	}
}

func TestMissingVerificationsAreNotFound(t *testing.T) {
	s := newStore(t)
	ctx := context.Background()
	sc := newScenario(t, s)
	if _, err := s.verifications.Find(ctx, 9999); !errors.Is(err, domain.ErrVerificationNotFound) {
		t.Fatalf("find: %v", err)
	}
	if _, err := s.verifications.FindForUpdate(ctx, 9999); !errors.Is(err, domain.ErrVerificationNotFound) {
		t.Fatalf("for update: %v", err)
	}
	if _, err := s.verifications.FindByTaskAndVersion(ctx, sc.task.ID, sc.v2.ID); !errors.Is(err, domain.ErrVerificationNotFound) {
		t.Fatalf("by pair: %v", err)
	}
	for name, err := range map[string]error{
		"complete": s.verifications.Complete(ctx, 9999, domain.VerificationResult{Verdict: domain.VerdictResolved, Explanation: "x"}),
		"failed":   s.verifications.MarkFailed(ctx, 9999, "x"),
		"pending":  s.verifications.MarkPending(ctx, 9999),
		"confirm":  s.verifications.Confirm(ctx, 9999, domain.ConfirmationClosed, "x"),
	} {
		if !errors.Is(err, domain.ErrVerificationNotFound) {
			t.Fatalf("%s: %v", name, err)
		}
	}
}

func TestVerificationOperationsReportDatabaseFailures(t *testing.T) {
	s := newStore(t)
	cancelled, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := s.verifications.Find(cancelled, 1); err == nil || errors.Is(err, domain.ErrVerificationNotFound) {
		t.Fatalf("find: %v", err)
	}
	if _, err := s.verifications.ListByStatus(cancelled, domain.VerificationStatusPending); err == nil {
		t.Fatal("list")
	}
	if err := s.verifications.Confirm(cancelled, 1, domain.ConfirmationClosed, "x"); err == nil || errors.Is(err, domain.ErrVerificationNotFound) {
		t.Fatalf("confirm: %v", err)
	}
	if _, err := s.verifications.Create(context.Background(), 9999, 9999); err == nil {
		t.Fatal("a verification needs a task and a version")
	}
}
