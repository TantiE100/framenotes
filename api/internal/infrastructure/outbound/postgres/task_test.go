package postgres_test

import (
	"context"
	"errors"
	"testing"

	"framenotes/api/internal/domain"
)

func TestATaskIsCreatedWithItsComments(t *testing.T) {
	s := newStore(t)
	ctx := context.Background()
	project := s.project(t)
	version := s.readyVersion(t, project.ID, 1)
	first, second := s.comment(t, version.ID, 30), s.comment(t, version.ID, 60)
	created, err := s.tasks.Create(ctx, domain.TaskDraft{ProjectID: project.ID, VersionID: version.ID, Title: "Subir el logo", AtMs: 1000, CommentIDs: []int64{second.ID, first.ID}})
	if err != nil {
		t.Fatal(err)
	}
	if created.ID == 0 || created.Title != "Subir el logo" || created.AtMs != 1000 || len(created.CommentIDs) != 2 || created.CommentIDs[0] != first.ID || created.CommentIDs[1] != second.ID {
		t.Fatalf("created: %+v", created)
	}
	found, err := s.tasks.Find(ctx, created.ID)
	if err != nil || found.Title != created.Title || len(found.CommentIDs) != 2 || found.CommentIDs[0] != first.ID {
		t.Fatalf("find: %+v %v", found, err)
	}
}

func TestATaskWithAnUnknownCommentIsRejectedWhole(t *testing.T) {
	s := newStore(t)
	ctx := context.Background()
	project := s.project(t)
	version := s.readyVersion(t, project.ID, 1)
	if _, err := s.tasks.Create(ctx, domain.TaskDraft{ProjectID: project.ID, VersionID: version.ID, Title: "x", CommentIDs: []int64{9999}}); err == nil {
		t.Fatal("the comment must exist")
	}
	listed, err := s.tasks.ListByProject(ctx, project.ID)
	if err != nil || len(listed) != 0 {
		t.Fatalf("the task row must not survive: %+v %v", listed, err)
	}
}

func TestTasksAreListedByTimeWithTheirComments(t *testing.T) {
	s := newStore(t)
	ctx := context.Background()
	project, other := s.project(t), s.project(t)
	version := s.readyVersion(t, project.ID, 1)
	otherVersion := s.readyVersion(t, other.ID, 1)
	comment := s.comment(t, version.ID, 1)
	otherComment := s.comment(t, otherVersion.ID, 1)
	late, _ := s.tasks.Create(ctx, domain.TaskDraft{ProjectID: project.ID, VersionID: version.ID, Title: "tarde", AtMs: 5000, CommentIDs: []int64{comment.ID}})
	early, _ := s.tasks.Create(ctx, domain.TaskDraft{ProjectID: project.ID, VersionID: version.ID, Title: "temprano", AtMs: 1000, CommentIDs: []int64{comment.ID}})
	if _, err := s.tasks.Create(ctx, domain.TaskDraft{ProjectID: other.ID, VersionID: otherVersion.ID, Title: "ajena", CommentIDs: []int64{otherComment.ID}}); err != nil {
		t.Fatal(err)
	}
	listed, err := s.tasks.ListByProject(ctx, project.ID)
	if err != nil || len(listed) != 2 || listed[0].ID != early.ID || listed[1].ID != late.ID || len(listed[0].CommentIDs) != 1 {
		t.Fatalf("got %+v %v", listed, err)
	}
	if _, err := s.tasks.Find(ctx, 9999); !errors.Is(err, domain.ErrTaskNotFound) {
		t.Fatalf("missing: %v", err)
	}
}

func TestTaskOperationsReportDatabaseFailures(t *testing.T) {
	s := newStore(t)
	cancelled, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := s.tasks.Find(cancelled, 1); err == nil || errors.Is(err, domain.ErrTaskNotFound) {
		t.Fatalf("find: %v", err)
	}
	if _, err := s.tasks.ListByProject(cancelled, 1); err == nil {
		t.Fatal("list")
	}
}
