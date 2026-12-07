package postgres_test

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"framenotes/api/internal/domain"
)

func TestCommentsKeepTheirDrawing(t *testing.T) {
	s := newStore(t)
	ctx := context.Background()
	version := s.readyVersion(t, s.project(t).ID, 1)
	drawing := []domain.Stroke{
		{Tool: domain.DrawingToolPen, Points: []domain.Point{{X: 0.1, Y: 0.2}, {X: 0.3, Y: 0.4}, {X: 0.5, Y: 0.25}}},
		{Tool: domain.DrawingToolRect, Points: []domain.Point{{X: 0, Y: 0}, {X: 1, Y: 1}}},
		{Tool: domain.DrawingToolArrow, Points: []domain.Point{{X: 0.9, Y: 0.1}, {X: 0.2, Y: 0.8}}},
	}
	created, err := s.comments.Create(ctx, version.ID, domain.CommentDraft{Frame: 45, Author: "Lucía Rojas", Body: "El logo se ve chico", Drawing: drawing})
	if err != nil {
		t.Fatal(err)
	}
	found, err := s.comments.Find(ctx, created.ID)
	if err != nil || !reflect.DeepEqual(found.Drawing, drawing) || found.Frame != 45 || found.Author != "Lucía Rojas" || found.NoChange {
		t.Fatalf("got %+v %v", found, err)
	}
	plain := s.comment(t, version.ID, 10)
	if plain.Drawing == nil || len(plain.Drawing) != 0 {
		t.Fatalf("no drawing is an empty list: %#v", plain.Drawing)
	}
}

func TestCommentsAreListedByFrame(t *testing.T) {
	s := newStore(t)
	ctx := context.Background()
	project := s.project(t)
	v1 := s.readyVersion(t, project.ID, 1)
	v2 := s.readyVersion(t, project.ID, 2)
	late, early, tie, other := s.comment(t, v1.ID, 90), s.comment(t, v1.ID, 30), s.comment(t, v1.ID, 30), s.comment(t, v2.ID, 5)
	byVersion, err := s.comments.ListByVersion(ctx, v1.ID)
	if err != nil || len(byVersion) != 3 || byVersion[0].ID != early.ID || byVersion[1].ID != tie.ID || byVersion[2].ID != late.ID {
		t.Fatalf("by version: %+v %v", byVersion, err)
	}
	byProject, err := s.comments.ListByProject(ctx, project.ID)
	if err != nil || len(byProject) != 4 || byProject[0].ID != early.ID || byProject[3].ID != other.ID {
		t.Fatalf("by project: %+v %v", byProject, err)
	}
	if empty, err := s.comments.ListByVersion(ctx, 9999); err != nil || len(empty) != 0 {
		t.Fatalf("nothing: %+v %v", empty, err)
	}
}

func TestUpdateChangesTheTextAndTheDrawingOnly(t *testing.T) {
	s := newStore(t)
	ctx := context.Background()
	version := s.readyVersion(t, s.project(t).ID, 1)
	original := s.comment(t, version.ID, 12)
	drawing := []domain.Stroke{{Tool: domain.DrawingToolRect, Points: []domain.Point{{X: 0.1, Y: 0.1}, {X: 0.4, Y: 0.4}}}}
	updated, err := s.comments.Update(ctx, original.ID, domain.CommentEdit{Body: "Texto nuevo", Drawing: drawing})
	if err != nil {
		t.Fatal(err)
	}
	if updated.Body != "Texto nuevo" || !reflect.DeepEqual(updated.Drawing, drawing) || updated.Frame != 12 || updated.Author != original.Author || !updated.UpdatedAt.After(original.UpdatedAt) {
		t.Fatalf("got %+v", updated)
	}
	if _, err := s.comments.Update(ctx, 9999, domain.CommentEdit{Body: "x"}); !errors.Is(err, domain.ErrCommentNotFound) {
		t.Fatalf("missing: %v", err)
	}
}

func TestDeleteAndMarkNoChange(t *testing.T) {
	s := newStore(t)
	ctx := context.Background()
	version := s.readyVersion(t, s.project(t).ID, 1)
	first, second, third := s.comment(t, version.ID, 1), s.comment(t, version.ID, 2), s.comment(t, version.ID, 3)
	if err := s.comments.Delete(ctx, first.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.comments.Find(ctx, first.ID); !errors.Is(err, domain.ErrCommentNotFound) {
		t.Fatalf("deleted: %v", err)
	}
	if err := s.comments.Delete(ctx, first.ID); !errors.Is(err, domain.ErrCommentNotFound) {
		t.Fatalf("deleting twice: %v", err)
	}
	if err := s.comments.MarkNoChange(ctx, []int64{second.ID}); err != nil {
		t.Fatal(err)
	}
	marked, _ := s.comments.Find(ctx, second.ID)
	untouched, _ := s.comments.Find(ctx, third.ID)
	if !marked.NoChange || untouched.NoChange {
		t.Fatalf("only the listed comments are marked: %+v %+v", marked, untouched)
	}
	if err := s.comments.MarkNoChange(ctx, nil); err != nil {
		t.Fatalf("nothing to mark: %v", err)
	}
}

func TestCommentOperationsReportDatabaseFailures(t *testing.T) {
	s := newStore(t)
	cancelled, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := s.comments.Find(cancelled, 1); err == nil || errors.Is(err, domain.ErrCommentNotFound) {
		t.Fatalf("find: %v", err)
	}
	if _, err := s.comments.ListByVersion(cancelled, 1); err == nil {
		t.Fatal("list")
	}
	if err := s.comments.Delete(cancelled, 1); err == nil || errors.Is(err, domain.ErrCommentNotFound) {
		t.Fatalf("delete: %v", err)
	}
	if err := s.comments.MarkNoChange(cancelled, []int64{1}); err == nil {
		t.Fatal("mark")
	}
	if _, err := s.comments.Create(context.Background(), 9999, domain.CommentDraft{Body: "x"}); err == nil {
		t.Fatal("a comment needs a version")
	}
}
