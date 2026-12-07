package search_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"framenotes/api/internal/application/search"
	"framenotes/api/internal/domain"
	"framenotes/api/internal/testsupport"
)

func newRig(t *testing.T) (*search.Service, *testsupport.Env, domain.Account, testsupport.Ready) {
	t.Helper()
	env := testsupport.NewEnv(t)
	account := env.Account(t, "ana@example.com")
	ready := env.Transcribed(t, account.ID, "Ventas Q3")
	return search.NewService(env.Search, env.Meetings, env.Speakers), env, account, ready
}

func TestSearchFindsSpeechAndScreen(t *testing.T) {
	service, _, account, ready := newRig(t)
	page, err := service.Search(context.Background(), account.ID, "ventas", "")
	if err != nil {
		t.Fatal(err)
	}
	kinds := map[domain.SearchKind]bool{}
	for _, hit := range page.Items {
		kinds[hit.Hit.Kind] = true
		if hit.Meeting.ID != ready.Meeting.ID || len(hit.Hit.Highlights) == 0 {
			t.Fatalf("hit = %+v", hit)
		}
	}
	if !kinds[domain.SearchKindSpeech] || !kinds[domain.SearchKindScreen] {
		t.Fatalf("kinds = %v", kinds)
	}
	for _, hit := range page.Items {
		if hit.Hit.Kind == domain.SearchKindSpeech && (hit.Speaker == nil || hit.Hit.SegmentID == 0) {
			t.Fatalf("a speech hit carries its speaker: %+v", hit)
		}
		if hit.Hit.Kind == domain.SearchKindScreen && hit.Speaker != nil {
			t.Fatalf("a screen hit has no speaker: %+v", hit)
		}
	}
}

func TestSearchIgnoresAccentsAndCase(t *testing.T) {
	service, _, account, _ := newRig(t)
	page, err := service.Search(context.Background(), account.ID, "LUCIA", "")
	if err != nil || len(page.Items) == 0 {
		t.Fatalf("page = %+v err=%v", page, err)
	}
}

func TestSearchValidatesTheQueryAndCursor(t *testing.T) {
	service, _, account, _ := newRig(t)
	ctx := context.Background()
	if _, err := service.Search(ctx, account.ID, "a", ""); !errors.Is(err, domain.ErrSearchQueryTooShort) {
		t.Fatalf("err = %v", err)
	}
	if _, err := service.Search(ctx, account.ID, strings.Repeat("a", 101), ""); !errors.Is(err, domain.ErrSearchQueryTooLong) {
		t.Fatalf("err = %v", err)
	}
	if _, err := service.Search(ctx, account.ID, strings.Repeat("a", 100), ""); err != nil {
		t.Fatalf("the limit is accepted: %v", err)
	}
	if _, err := service.Search(ctx, account.ID, "ab", "###"); !errors.Is(err, domain.ErrCursorInvalid) {
		t.Fatalf("err = %v", err)
	}
	if _, err := service.Search(ctx, account.ID, "ab", "LTE"); !errors.Is(err, domain.ErrCursorInvalid) {
		t.Fatalf("a negative offset is invalid: %v", err)
	}
	if _, err := service.Search(ctx, account.ID, "ab", "YWJj"); !errors.Is(err, domain.ErrCursorInvalid) {
		t.Fatalf("a non numeric cursor is invalid: %v", err)
	}
}

func TestSearchPaginates(t *testing.T) {
	service, env, account, _ := newRig(t)
	for range domain.SearchPageSize {
		env.Transcribed(t, account.ID, "Más ventas")
	}
	ctx := context.Background()
	first, err := service.Search(ctx, account.ID, "ventas", "")
	if err != nil || len(first.Items) != domain.SearchPageSize || first.Next == "" {
		t.Fatalf("page = %d next=%q err=%v", len(first.Items), first.Next, err)
	}
	second, err := service.Search(ctx, account.ID, "ventas", first.Next)
	if err != nil || len(second.Items) == 0 || first.Items[0].Hit.SegmentID == second.Items[0].Hit.SegmentID && first.Items[0].Hit.SceneID == second.Items[0].Hit.SceneID && first.Items[0].Hit.Kind == second.Items[0].Hit.Kind {
		t.Fatalf("second page repeats the first: %v", err)
	}
}

func TestSearchIsPrivateAndReportsFailures(t *testing.T) {
	service, env, account, _ := newRig(t)
	other := env.Account(t, "other@example.com")
	page, err := service.Search(context.Background(), other.ID, "ventas", "")
	if err != nil || len(page.Items) != 0 || page.Items == nil {
		t.Fatalf("page = %+v err=%v", page, err)
	}
	env.Break(t, "speaker")
	if _, err := service.Search(context.Background(), account.ID, "ventas", ""); err == nil {
		t.Fatal("expected an error")
	}
	env.Break(t, "scene")
	if _, err := service.Search(context.Background(), account.ID, "ventas", ""); err == nil {
		t.Fatal("expected an error")
	}
}
