package task_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"framenotes/api/internal/application/task"
	"framenotes/api/internal/domain"
	"framenotes/api/internal/testsupport"
)

type rig struct {
	env     *testsupport.Env
	service *task.Service
	account domain.Account
	ready   testsupport.Ready
}

func newRig(t *testing.T) rig {
	t.Helper()
	env := testsupport.NewEnv(t)
	service := task.NewService(task.Dependencies{Meetings: env.Meetings, Speakers: env.Speakers, Tasks: env.Tasks, FollowUps: env.FollowUps, Tx: env.DB, Now: env.Clock})
	account := env.Account(t, "ana@example.com")
	ready := env.Transcribed(t, account.ID, "Reunión")
	owner := ready.Speakers[0].ID
	segment := ready.Segments[0].ID
	due := time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC)
	err := env.Notes.ReplaceNotes(context.Background(), ready.Meeting.ID, domain.Notes{
		Summary: "Resumen.",
		Tasks: []domain.Task{
			{Text: "Enviar informe de " + domain.SpeakerMarker(owner), OwnerSpeakerID: &owner, DueOn: &due, DueText: "el lunes", SegmentID: &segment},
			{Text: "Revisar contrato", OwnerName: "Pedro", SegmentID: &segment},
			{Text: "Sin dueño", SegmentID: &segment},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	return rig{env: env, service: service, account: account, ready: ready}
}

func TestListFiltersByStatusOwnerAndMeeting(t *testing.T) {
	r := newRig(t)
	ctx := context.Background()
	open, err := r.service.List(ctx, r.account.ID, domain.TaskFilter{Status: domain.TaskStatusOpen})
	if err != nil || len(open) != 3 {
		t.Fatalf("open = %d err=%v", len(open), err)
	}
	if open[0].Meeting.ID != r.ready.Meeting.ID || len(open[0].FollowUps) != 0 {
		t.Fatalf("view = %+v", open[0])
	}
	var withMarker string
	for _, view := range open {
		if strings.HasPrefix(view.Task.Text, "Enviar") {
			withMarker = view.Task.Text
		}
	}
	if withMarker != "Enviar informe de Hablante 1" {
		t.Fatalf("markers must be rendered: %q", withMarker)
	}
	for _, tc := range []struct {
		owner string
		want  int
	}{{"name:pedro", 1}, {domain.OwnerFilterNone, 1}, {"name:nadie", 0}} {
		got, err := r.service.List(ctx, r.account.ID, domain.TaskFilter{Status: domain.TaskStatusOpen, OwnerKey: tc.owner})
		if err != nil || len(got) != tc.want {
			t.Fatalf("owner %q: %d err=%v", tc.owner, len(got), err)
		}
	}
	byMeeting, _ := r.service.List(ctx, r.account.ID, domain.TaskFilter{Status: domain.TaskStatusOpen, MeetingID: 999})
	if len(byMeeting) != 0 {
		t.Fatal("a meeting without tasks lists none")
	}
}

func TestListRejectsInvalidFilters(t *testing.T) {
	r := newRig(t)
	if _, err := r.service.List(context.Background(), r.account.ID, domain.TaskFilter{Status: "weird"}); !errors.Is(err, domain.ErrTaskStatusInvalid) {
		t.Fatalf("err = %v", err)
	}
	if _, err := r.service.List(context.Background(), r.account.ID, domain.TaskFilter{Status: domain.TaskStatusOpen, OwnerKey: strings.Repeat("a", 81)}); !errors.Is(err, domain.ErrOwnerKeyTooLong) {
		t.Fatalf("err = %v", err)
	}
}

func TestSetDoneToggles(t *testing.T) {
	r := newRig(t)
	ctx := context.Background()
	open, _ := r.service.List(ctx, r.account.ID, domain.TaskFilter{Status: domain.TaskStatusOpen})
	id := open[0].Task.ID
	done, err := r.service.SetDone(ctx, r.account.ID, id, true)
	if err != nil || done.Task.DoneAt == nil || !done.Task.DoneAt.Equal(r.env.Now) {
		t.Fatalf("task = %+v err=%v", done.Task, err)
	}
	again, err := r.service.SetDone(ctx, r.account.ID, id, true)
	if err != nil || again.Task.DoneAt == nil {
		t.Fatalf("marking twice keeps it done: %v", err)
	}
	doneList, _ := r.service.List(ctx, r.account.ID, domain.TaskFilter{Status: domain.TaskStatusDone})
	if len(doneList) != 1 {
		t.Fatalf("done = %d", len(doneList))
	}
	reopened, err := r.service.SetDone(ctx, r.account.ID, id, false)
	if err != nil || reopened.Task.DoneAt != nil {
		t.Fatalf("task = %+v err=%v", reopened.Task, err)
	}
}

func TestSetDoneIsPrivate(t *testing.T) {
	r := newRig(t)
	open, _ := r.service.List(context.Background(), r.account.ID, domain.TaskFilter{Status: domain.TaskStatusOpen})
	other := r.env.Account(t, "other@example.com")
	if _, err := r.service.SetDone(context.Background(), other.ID, open[0].Task.ID, true); !errors.Is(err, domain.ErrTaskNotFound) {
		t.Fatalf("err = %v", err)
	}
	if got, _ := r.service.List(context.Background(), other.ID, domain.TaskFilter{Status: domain.TaskStatusOpen}); len(got) != 0 {
		t.Fatal("another account lists no tasks")
	}
}

func TestFiltersCountOpenTasks(t *testing.T) {
	r := newRig(t)
	filters, err := r.service.Filters(context.Background(), r.account.ID)
	if err != nil || len(filters.Meetings) != 1 || filters.Meetings[0].OpenCount != 3 || len(filters.Owners) == 0 {
		t.Fatalf("filters = %+v err=%v", filters, err)
	}
}

func TestDatabaseFailuresAreReported(t *testing.T) {
	r := newRig(t)
	ctx := context.Background()
	r.env.Break(t, "follow_up")
	if _, err := r.service.List(ctx, r.account.ID, domain.TaskFilter{Status: domain.TaskStatusOpen}); err == nil {
		t.Fatal("list must fail")
	}
	if _, err := r.service.Filters(ctx, r.account.ID); err == nil {
		t.Fatal("filters must fail")
	}
	r.env.Break(t, "task")
	if _, err := r.service.SetDone(ctx, r.account.ID, 1, true); err == nil {
		t.Fatal("set done must fail")
	}
}
