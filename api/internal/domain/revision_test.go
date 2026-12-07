package domain_test

import (
	"testing"
	"time"

	"framenotes/api/internal/domain"
)

func numbered(ids ...int64) []domain.Slide {
	slides := make([]domain.Slide, len(ids))
	for index, id := range ids {
		slides[index] = domain.EmptyCover("s")
		slides[index].ID = id
		slides[index].Position = index + 1
	}
	return slides
}

func TestDiffInvertApply(t *testing.T) {
	before := numbered(1, 2, 3)
	after := numbered(1, 3, 0)
	after[0].Content.Notes = "cambio"
	changes := domain.Diff(before, after)
	if len(changes) != 4 {
		t.Fatalf("%d", len(changes))
	}
	kinds := map[domain.ChangeKind]int{}
	for _, change := range changes {
		kinds[change.Kind]++
	}
	if kinds[domain.ChangeSlideCreated] != 1 || kinds[domain.ChangeSlideDeleted] != 1 || kinds[domain.ChangeSlideUpdated] != 2 {
		t.Fatalf("%v", kinds)
	}
	back := domain.InvertChanges(changes)
	restored := domain.ApplyChanges(after[:2], back)
	if len(restored) != 3 || restored[0].ID != 1 {
		t.Fatalf("%v", restored)
	}
	for _, change := range changes {
		inverse := change.Inverse()
		if change.Kind == domain.ChangeSlideCreated && inverse.Kind != domain.ChangeSlideDeleted {
			t.Fatal("created")
		}
		if change.Kind == domain.ChangeSlideDeleted && inverse.Kind != domain.ChangeSlideCreated {
			t.Fatal("deleted")
		}
	}
	revision := domain.Revision{Changes: changes}
	if ids := revision.SlideIDs(); len(ids) != 3 {
		t.Fatalf("%v", ids)
	}
	if positions := domain.SlidePositionsLabel(before, []int64{1, 3}); len(positions) != 2 {
		t.Fatal("positions")
	}
}

func TestMergeChanges(t *testing.T) {
	one, two := numbered(1)[0], numbered(1)[0]
	two.Content.Notes = "a"
	three := numbered(1)[0]
	three.Content.Notes = "b"
	state := &domain.PresentationState{Title: "x"}
	cases := []struct {
		name     string
		existing []domain.Change
		next     []domain.Change
		want     int
	}{
		{"new slide", nil, []domain.Change{{Kind: domain.ChangeSlideUpdated, SlideID: 1, Before: &one, After: &two}}, 1},
		{"same slide", []domain.Change{{Kind: domain.ChangeSlideUpdated, SlideID: 1, Before: &one, After: &two}}, []domain.Change{{Kind: domain.ChangeSlideUpdated, SlideID: 1, Before: &two, After: &three}}, 1},
		{"back to start", []domain.Change{{Kind: domain.ChangeSlideUpdated, SlideID: 1, Before: &one, After: &two}}, []domain.Change{{Kind: domain.ChangeSlideUpdated, SlideID: 1, Before: &two, After: &one}}, 0},
		{"created then deleted", []domain.Change{{Kind: domain.ChangeSlideCreated, SlideID: 1, After: &one}}, []domain.Change{{Kind: domain.ChangeSlideDeleted, SlideID: 1, Before: &one}}, 0},
		{"created then updated", []domain.Change{{Kind: domain.ChangeSlideCreated, SlideID: 1, After: &one}}, []domain.Change{{Kind: domain.ChangeSlideUpdated, SlideID: 1, Before: &one, After: &two}}, 1},
		{"updated then deleted", []domain.Change{{Kind: domain.ChangeSlideUpdated, SlideID: 1, Before: &one, After: &two}}, []domain.Change{{Kind: domain.ChangeSlideDeleted, SlideID: 1, Before: &two}}, 1},
		{"presentation", []domain.Change{{Kind: domain.ChangePresentationUpdated, BeforeState: state, AfterState: state}}, []domain.Change{{Kind: domain.ChangePresentationUpdated, BeforeState: state, AfterState: state}}, 1},
	}
	for _, item := range cases {
		if got := domain.MergeChanges(item.existing, item.next); len(got) != item.want {
			t.Errorf("%s: %d", item.name, len(got))
		}
	}
}

func TestConflicts(t *testing.T) {
	one, two := numbered(1)[0], numbered(1)[0]
	two.Content.Notes = "a"
	position := two
	position.Position = 5
	mine := []domain.Change{{Kind: domain.ChangeSlideUpdated, SlideID: 1, Before: &one, After: &two}}
	positionOnly := []domain.Change{{Kind: domain.ChangeSlideUpdated, SlideID: 1, Before: &one, After: &one}}
	if !domain.ConflictsWith(mine, [][]domain.Change{mine}) || domain.ConflictsWith(mine, [][]domain.Change{positionOnly}) || domain.ConflictsWith(mine, nil) {
		t.Fatal("conflicts")
	}
	if !domain.ContentTouched([]domain.Change{{Kind: domain.ChangePresentationUpdated}})[0] {
		t.Fatal("presentation touched")
	}
}

func TestRevisionMergeable(t *testing.T) {
	now := time.Now()
	revision := domain.Revision{Author: domain.AuthorUser, Summary: "s", UpdatedAt: now, Changes: []domain.Change{{Kind: domain.ChangeSlideUpdated, SlideID: 1}}}
	if !revision.MergeableWith(domain.AuthorUser, "s", 1, now) {
		t.Fatal("mergeable")
	}
	cases := []struct {
		name   string
		mutate func(*domain.Revision)
		author domain.Author
		slide  int64
		at     time.Time
	}{
		{"agent", func(r *domain.Revision) {}, domain.AuthorAgent, 1, now},
		{"undone", func(r *domain.Revision) { r.UndoneAt = &now }, domain.AuthorUser, 1, now},
		{"summary", func(r *domain.Revision) { r.Summary = "otro" }, domain.AuthorUser, 1, now},
		{"old", func(r *domain.Revision) {}, domain.AuthorUser, 1, now.Add(24 * time.Hour)},
		{"slide", func(r *domain.Revision) {}, domain.AuthorUser, 2, now},
		{"kind", func(r *domain.Revision) { r.Changes[0].Kind = domain.ChangeSlideCreated }, domain.AuthorUser, 1, now},
	}
	for _, item := range cases {
		copied := revision
		copied.Changes = append([]domain.Change{}, revision.Changes...)
		item.mutate(&copied)
		if copied.MergeableWith(item.author, "s", item.slide, item.at) {
			t.Errorf("%s", item.name)
		}
	}
}

func TestSlideOperations(t *testing.T) {
	slides := numbered(1, 2, 3)
	inserted, err := domain.InsertSlide(slides, 2, numbered(9)[0])
	if err != nil || inserted[1].ID != 9 || inserted[3].Position != 4 {
		t.Fatalf("%v", err)
	}
	appended, _ := domain.InsertSlide(slides, 99, numbered(9)[0])
	if appended[3].ID != 9 {
		t.Fatal("append")
	}
	if _, err := domain.InsertSlide(make([]domain.Slide, domain.MaxSlides), 1, domain.Slide{}); err == nil {
		t.Fatal("limit")
	}
	moved, err := domain.MoveSlide(slides, 3, 1)
	if err != nil || moved[0].ID != 3 {
		t.Fatalf("%v", err)
	}
	if moved, _ := domain.MoveSlide(slides, 1, 99); moved[2].ID != 1 {
		t.Fatal("clamp")
	}
	if _, err := domain.MoveSlide(slides, 8, 1); err == nil {
		t.Fatal("missing")
	}
	kept, err := domain.DeleteSlides(slides, []int64{2})
	if err != nil || len(kept) != 2 || kept[1].Position != 2 {
		t.Fatalf("%v", err)
	}
	if _, err := domain.DeleteSlides(slides, []int64{8}); err == nil {
		t.Fatal("none deleted")
	}
	if _, err := domain.DeleteSlides(slides, []int64{1, 2, 3}); err == nil {
		t.Fatal("last")
	}
	ordered, err := domain.ReorderSlides(slides, []int64{3, 1, 2})
	if err != nil || ordered[0].ID != 3 {
		t.Fatalf("%v", err)
	}
	if _, err := domain.ReorderSlides(slides, []int64{1}); err == nil {
		t.Fatal("length")
	}
	if _, err := domain.ReorderSlides(slides, []int64{1, 2, 7}); err == nil {
		t.Fatal("unknown id")
	}
}
