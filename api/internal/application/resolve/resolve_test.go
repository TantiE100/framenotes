package resolve_test

import (
	"context"
	"testing"

	"framenotes/api/internal/application/resolve"
	"framenotes/api/internal/domain"
	"framenotes/api/internal/testsupport"
)

func newResolver(env *testsupport.Env) resolve.Resolver {
	return resolve.Resolver{Meetings: env.Meetings, Speakers: env.Speakers, FollowUps: env.FollowUps}
}

func TestTaskViewsRenderMarkersOwnersAndFollowUps(t *testing.T) {
	env := testsupport.NewEnv(t)
	account := env.Account(t, "ana@example.com")
	older := env.Transcribed(t, account.ID, "Primera")
	newer := env.Transcribed(t, account.ID, "Segunda")
	ctx := context.Background()
	owner := older.Speakers[0].ID
	segment := older.Segments[0].ID
	if err := env.Notes.ReplaceNotes(ctx, older.Meeting.ID, domain.Notes{Summary: "x", Tasks: []domain.Task{{Text: "Revisar con " + domain.SpeakerMarker(owner), OwnerSpeakerID: &owner, SegmentID: &segment}}}); err != nil {
		t.Fatal(err)
	}
	tasks, _ := env.Tasks.ListByMeeting(ctx, older.Meeting.ID)
	if err := env.FollowUps.ReplaceForMeeting(ctx, newer.Meeting.ID, []domain.FollowUp{{TaskID: tasks[0].ID, MeetingID: newer.Meeting.ID, SegmentID: newer.Segments[0].ID, Status: domain.FollowUpStatusDone, Quote: "listo"}}); err != nil {
		t.Fatal(err)
	}
	if err := env.Speakers.Rename(ctx, owner, "Lucía"); err != nil {
		t.Fatal(err)
	}
	resolver := newResolver(env)
	views, err := resolver.TaskViews(ctx, account.ID, tasks, true)
	if err != nil || len(views) != 1 {
		t.Fatalf("views = %+v err=%v", views, err)
	}
	view := views[0]
	if view.Task.Text != "Revisar con Lucía" || view.Owner == nil || view.Owner.Label != "Lucía" || view.Meeting.Title != "Primera" {
		t.Fatalf("view = %+v", view)
	}
	if len(view.FollowUps) != 1 || view.FollowUps[0].Meeting.Title != "Segunda" {
		t.Fatalf("follow-ups = %+v", view.FollowUps)
	}
	without, err := resolver.TaskViews(ctx, account.ID, tasks, false)
	if err != nil || len(without[0].FollowUps) != 0 || without[0].FollowUps == nil {
		t.Fatalf("views = %+v err=%v", without, err)
	}
	empty, err := resolver.TaskViews(ctx, account.ID, nil, true)
	if err != nil || empty == nil || len(empty) != 0 {
		t.Fatalf("empty = %v err=%v", empty, err)
	}
}

func TestTaskViewsReportFailures(t *testing.T) {
	for _, table := range []string{"follow_up", "speaker"} {
		env := testsupport.NewEnv(t)
		account := env.Account(t, "ana@example.com")
		ready := env.Transcribed(t, account.ID, "Primera")
		ctx := context.Background()
		segment := ready.Segments[0].ID
		if err := env.Notes.ReplaceNotes(ctx, ready.Meeting.ID, domain.Notes{Summary: "x", Tasks: []domain.Task{{Text: "Algo", SegmentID: &segment}}}); err != nil {
			t.Fatal(err)
		}
		tasks, _ := env.Tasks.ListByMeeting(ctx, ready.Meeting.ID)
		env.Break(t, table)
		if _, err := newResolver(env).TaskViews(ctx, account.ID, tasks, true); err == nil {
			t.Fatalf("expected an error without %s", table)
		}
	}
	env := testsupport.NewEnv(t)
	account := env.Account(t, "ana@example.com")
	ready := env.Transcribed(t, account.ID, "Primera")
	ctx := context.Background()
	segment := ready.Segments[0].ID
	_ = env.Notes.ReplaceNotes(ctx, ready.Meeting.ID, domain.Notes{Summary: "x", Tasks: []domain.Task{{Text: "Algo", SegmentID: &segment}}})
	tasks, _ := env.Tasks.ListByMeeting(ctx, ready.Meeting.ID)
	env.Break(t, "meeting")
	if _, err := newResolver(env).TaskViews(ctx, account.ID, tasks, false); err == nil {
		t.Fatal("expected an error without meetings")
	}
}
