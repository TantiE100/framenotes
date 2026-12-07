package notes_test

import (
	"context"
	"errors"
	"testing"

	"framenotes/api/internal/application/notes"
	"framenotes/api/internal/domain"
	"framenotes/api/internal/testsupport"
)

type rig struct {
	env     *testsupport.Env
	service *notes.Service
	account domain.Account
	ready   testsupport.Ready
}

func newRig(t *testing.T) rig {
	t.Helper()
	env := testsupport.NewEnv(t)
	service := notes.NewService(notes.Dependencies{
		Meetings: env.Meetings, Speakers: env.Speakers, Notes: env.Notes, Tasks: env.Tasks, FollowUps: env.FollowUps, Queue: env.Queue, Tx: env.DB,
	})
	account := env.Account(t, "ana@example.com")
	ready := env.Transcribed(t, account.ID, "Reunión")
	return rig{env: env, service: service, account: account, ready: ready}
}

func (r rig) finish(t *testing.T) {
	t.Helper()
	owner := r.ready.Speakers[0].ID
	segment := r.ready.Segments[2].ID
	scene := r.ready.Scenes[1].ID
	marker := domain.SpeakerMarker(owner)
	err := r.env.Notes.ReplaceNotes(context.Background(), r.ready.Meeting.ID, domain.Notes{
		Summary:   "Habló " + marker + " de las ventas.",
		Chapters:  []domain.Chapter{{Title: "Ventas de " + marker, Summary: "Resumen de " + marker, SegmentID: segment, SceneID: &scene}},
		Decisions: []domain.Decision{{Text: marker + " decidió seguir.", SegmentID: &segment}},
		Tasks:     []domain.Task{{Text: "Enviar informe, dijo " + marker, OwnerSpeakerID: &owner, SegmentID: &segment}},
		Questions: []string{"¿Cuántas unidades?"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := r.env.Meetings.SaveNotesSummary(context.Background(), r.ready.Meeting.ID, "Habló "+marker+" de las ventas.", []string{"¿Cuántas unidades?"}, r.env.Now); err != nil {
		t.Fatal(err)
	}
	if err := r.env.Meetings.Advance(context.Background(), r.ready.Meeting.ID, domain.Progress{}); err != nil {
		t.Fatal(err)
	}
}

func TestViewRendersCurrentSpeakerNames(t *testing.T) {
	r := newRig(t)
	r.finish(t)
	ctx := context.Background()
	meeting := r.env.Reload(t, r.ready.Meeting.ID)
	view, err := r.service.View(ctx, meeting, true)
	if err != nil {
		t.Fatal(err)
	}
	if view.Summary == nil || *view.Summary != "Habló Hablante 1 de las ventas." || view.Chapters[0].Title != "Ventas de Hablante 1" || view.Decisions[0].Text != "Hablante 1 decidió seguir." {
		t.Fatalf("view = %+v", view)
	}
	if len(view.Tasks) != 1 || view.Tasks[0].Task.Text != "Enviar informe, dijo Hablante 1" || view.Tasks[0].Owner == nil || view.Tasks[0].Owner.Label != "Hablante 1" {
		t.Fatalf("tasks = %+v", view.Tasks)
	}
	if err := r.env.Speakers.Rename(ctx, r.ready.Speakers[0].ID, "Lucía"); err != nil {
		t.Fatal(err)
	}
	view, _ = r.service.View(ctx, meeting, false)
	if *view.Summary != "Habló Lucía de las ventas." || view.Tasks[0].Owner.Label != "Lucía" || len(view.Tasks[0].FollowUps) != 0 {
		t.Fatalf("view = %+v", view)
	}
}

func TestViewWithoutNotes(t *testing.T) {
	r := newRig(t)
	view, err := r.service.View(context.Background(), r.ready.Meeting, true)
	if err != nil || view.Summary != nil || len(view.Chapters) != 0 || len(view.Tasks) != 0 {
		t.Fatalf("view = %+v err=%v", view, err)
	}
}

func TestViewReportsStaleNotes(t *testing.T) {
	r := newRig(t)
	r.finish(t)
	if err := r.env.Meetings.MarkTranscriptEdited(context.Background(), r.ready.Meeting.ID, r.env.Now.Add(3600e9)); err != nil {
		t.Fatal(err)
	}
	view, _ := r.service.View(context.Background(), r.env.Reload(t, r.ready.Meeting.ID), false)
	if !view.Stale {
		t.Fatal("notes are stale after a transcript edit")
	}
}

func TestRegenerateEnqueuesWriteNotes(t *testing.T) {
	r := newRig(t)
	r.finish(t)
	ctx := context.Background()
	if err := r.service.Regenerate(ctx, r.account.ID, r.ready.Meeting.ID); err != nil {
		t.Fatal(err)
	}
	jobs := r.env.Queue.Take()
	if len(jobs) != 1 || jobs[0] != domain.StepJob(domain.StepWriteNotes, r.ready.Meeting.ID) {
		t.Fatalf("jobs = %v", jobs)
	}
	if err := r.service.Regenerate(ctx, r.account.ID, r.ready.Meeting.ID); !errors.Is(err, domain.ErrMeetingProcessing) {
		t.Fatalf("regenerating while processing = %v", err)
	}
}

func TestRegenerateRejections(t *testing.T) {
	r := newRig(t)
	ctx := context.Background()
	silent := r.env.Uploaded(t, r.account.ID, "Silencio", true, true)
	hasSpeech := false
	if err := r.env.Meetings.Advance(ctx, silent.ID, domain.Progress{HasSpeech: &hasSpeech}); err != nil {
		t.Fatal(err)
	}
	if err := r.service.Regenerate(ctx, r.account.ID, silent.ID); !errors.Is(err, domain.ErrNotesUnavailable) {
		t.Fatalf("silent meeting = %v", err)
	}
	other := r.env.Account(t, "other@example.com")
	r.finish(t)
	if err := r.service.Regenerate(ctx, other.ID, r.ready.Meeting.ID); !errors.Is(err, domain.ErrMeetingNotFound) {
		t.Fatalf("another account = %v", err)
	}
}

func TestDatabaseFailuresAreReported(t *testing.T) {
	r := newRig(t)
	r.finish(t)
	ctx := context.Background()
	meeting := r.env.Reload(t, r.ready.Meeting.ID)
	for _, table := range []string{"chapter", "decision", "task"} {
		fresh := newRig(t)
		fresh.finish(t)
		fresh.env.Break(t, table)
		if _, err := fresh.service.View(ctx, fresh.env.Reload(t, fresh.ready.Meeting.ID), true); err == nil {
			t.Fatalf("view must fail without %s", table)
		}
	}
	r.env.Break(t, "speaker")
	if _, err := r.service.View(ctx, meeting, true); err == nil {
		t.Fatal("view must fail without speakers")
	}
}
