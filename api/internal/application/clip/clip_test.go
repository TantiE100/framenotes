package clip_test

import (
	"context"
	"crypto/rand"
	"errors"
	"os"
	"strings"
	"testing"

	"framenotes/api/internal/application/clip"
	"framenotes/api/internal/domain"
	"framenotes/api/internal/testsupport"
)

type rig struct {
	env     *testsupport.Env
	service *clip.Service
	account domain.Account
	ready   testsupport.Ready
}

func newRig(t *testing.T) rig {
	t.Helper()
	env := testsupport.NewEnv(t)
	service := clip.NewService(clip.Dependencies{Meetings: env.Meetings, Segments: env.Segments, Clips: env.Clips, Store: env.Store, Queue: env.Queue, Tx: env.DB, Random: rand.Reader})
	account := env.Account(t, "ana@example.com")
	ready := env.Transcribed(t, account.ID, "Reunión")
	if err := env.Meetings.Advance(context.Background(), ready.Meeting.ID, domain.Progress{}); err != nil {
		t.Fatal(err)
	}
	return rig{env: env, service: service, account: account, ready: ready}
}

func (r rig) input() clip.Input {
	return clip.Input{
		Title: "  Las ventas ",
		Start: domain.ClipBound{SegmentID: r.ready.Segments[0].ID, Word: 0},
		End:   domain.ClipBound{SegmentID: r.ready.Segments[2].ID, Word: 6},
	}
}

func TestCreateResolvesTheRangeAndEnqueuesTheRender(t *testing.T) {
	r := newRig(t)
	created, err := r.service.Create(context.Background(), r.account.ID, r.ready.Meeting.ID, r.input())
	if err != nil {
		t.Fatal(err)
	}
	if created.Title != "Las ventas" || created.Status != domain.ClipStatusProcessing || created.StartMs != 0 || created.EndMs <= created.StartMs {
		t.Fatalf("clip = %+v", created)
	}
	jobs := r.env.Queue.Take()
	if len(jobs) != 1 || jobs[0] != domain.ClipJob(created.ID) {
		t.Fatalf("jobs = %v", jobs)
	}
}

func TestCreateRejections(t *testing.T) {
	r := newRig(t)
	ctx := context.Background()
	id := r.ready.Meeting.ID
	other := r.env.Account(t, "other@example.com")
	foreign := r.env.Transcribed(t, other.ID, "Ajena")
	mutate := func(change func(*clip.Input)) clip.Input {
		input := r.input()
		change(&input)
		return input
	}
	cases := []struct {
		name  string
		owner int64
		input clip.Input
		want  error
	}{
		{"blank title", r.account.ID, mutate(func(i *clip.Input) { i.Title = " " }), domain.ErrClipTitleRequired},
		{"long title", r.account.ID, mutate(func(i *clip.Input) { i.Title = strings.Repeat("a", 121) }), domain.ErrClipTitleTooLong},
		{"start segment of another meeting", r.account.ID, mutate(func(i *clip.Input) { i.Start.SegmentID = foreign.Segments[0].ID }), domain.ErrClipStartInvalid},
		{"word out of range", r.account.ID, mutate(func(i *clip.Input) { i.End.Word = 99 }), domain.ErrClipEndInvalid},
		{"reversed", r.account.ID, mutate(func(i *clip.Input) { i.Start, i.End = i.End, i.Start }), domain.ErrClipOrder},
		{"too short", r.account.ID, mutate(func(i *clip.Input) { i.End = domain.ClipBound{SegmentID: r.ready.Segments[0].ID, Word: 2} }), domain.ErrClipTooShort},
		{"another account", other.ID, r.input(), domain.ErrMeetingNotFound},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := r.service.Create(ctx, tc.owner, id, tc.input); !errors.Is(err, tc.want) {
				t.Fatalf("err = %v, want %v", err, tc.want)
			}
		})
	}
	if jobs := r.env.Queue.Take(); len(jobs) != 0 {
		t.Fatalf("rejections enqueue nothing: %v", jobs)
	}
}

func TestCreateNeedsATranscript(t *testing.T) {
	r := newRig(t)
	pending := r.env.Uploaded(t, r.account.ID, "Pendiente", true, true)
	if _, err := r.service.Create(context.Background(), r.account.ID, pending.ID, r.input()); !errors.Is(err, domain.ErrMeetingProcessing) {
		t.Fatalf("err = %v", err)
	}
}

func TestListGetDeleteAreScopedToTheOwner(t *testing.T) {
	r := newRig(t)
	ctx := context.Background()
	created, _ := r.service.Create(ctx, r.account.ID, r.ready.Meeting.ID, r.input())
	clips, err := r.service.List(ctx, r.account.ID, r.ready.Meeting.ID)
	if err != nil || len(clips) != 1 {
		t.Fatalf("clips = %v err=%v", clips, err)
	}
	other := r.env.Account(t, "other@example.com")
	if _, err := r.service.List(ctx, other.ID, r.ready.Meeting.ID); !errors.Is(err, domain.ErrMeetingNotFound) {
		t.Fatalf("list = %v", err)
	}
	if _, err := r.service.Get(ctx, other.ID, r.ready.Meeting.ID, created.ID); !errors.Is(err, domain.ErrClipNotFound) {
		t.Fatalf("get = %v", err)
	}
	if err := r.service.Delete(ctx, other.ID, r.ready.Meeting.ID, created.ID); !errors.Is(err, domain.ErrClipNotFound) {
		t.Fatalf("delete = %v", err)
	}
	if _, err := r.service.Share(ctx, other.ID, r.ready.Meeting.ID, created.ID, true); !errors.Is(err, domain.ErrClipNotFound) {
		t.Fatalf("share = %v", err)
	}
	if _, err := r.service.Get(ctx, r.account.ID, r.ready.Meeting.ID, created.ID); err != nil {
		t.Fatal(err)
	}
	if err := r.service.Delete(ctx, r.account.ID, r.ready.Meeting.ID, created.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := r.service.Get(ctx, r.account.ID, r.ready.Meeting.ID, created.ID); !errors.Is(err, domain.ErrClipNotFound) {
		t.Fatalf("get after delete = %v", err)
	}
}

func (r rig) readyClip(t *testing.T) domain.Clip {
	t.Helper()
	created, err := r.service.Create(context.Background(), r.account.ID, r.ready.Meeting.ID, r.input())
	if err != nil {
		t.Fatal(err)
	}
	if err := r.env.Clips.MarkReady(context.Background(), created.ID, r.env.Now); err != nil {
		t.Fatal(err)
	}
	created.Status = domain.ClipStatusReady
	return created
}

func TestShareNeedsAReadyClipAndRotatesTheToken(t *testing.T) {
	r := newRig(t)
	ctx := context.Background()
	pending, _ := r.service.Create(ctx, r.account.ID, r.ready.Meeting.ID, r.input())
	if _, err := r.service.Share(ctx, r.account.ID, r.ready.Meeting.ID, pending.ID, true); !errors.Is(err, domain.ErrClipNotReady) {
		t.Fatalf("err = %v", err)
	}
	ready := r.readyClip(t)
	on, err := r.service.Share(ctx, r.account.ID, r.ready.Meeting.ID, ready.ID, true)
	if err != nil || on.ShareToken == "" {
		t.Fatalf("clip = %+v err=%v", on, err)
	}
	again, _ := r.service.Share(ctx, r.account.ID, r.ready.Meeting.ID, ready.ID, true)
	if again.ShareToken != on.ShareToken {
		t.Fatal("enabling twice keeps the token")
	}
	off, _ := r.service.Share(ctx, r.account.ID, r.ready.Meeting.ID, ready.ID, false)
	if off.ShareToken != "" {
		t.Fatal("disabling clears the token")
	}
	if _, err := r.env.Clips.FindByShareToken(ctx, on.ShareToken); !errors.Is(err, domain.ErrShareInvalid) {
		t.Fatalf("the old link must stop working: %v", err)
	}
	renewed, _ := r.service.Share(ctx, r.account.ID, r.ready.Meeting.ID, ready.ID, true)
	if renewed.ShareToken == on.ShareToken {
		t.Fatal("reactivating creates a new token")
	}
	if _, err := r.service.Share(ctx, r.account.ID, r.ready.Meeting.ID, pending.ID, false); err != nil {
		t.Fatalf("disabling a pending clip is harmless: %v", err)
	}
}

func TestVideoNeedsAReadyClipWithItsFile(t *testing.T) {
	r := newRig(t)
	ctx := context.Background()
	pending, _ := r.service.Create(ctx, r.account.ID, r.ready.Meeting.ID, r.input())
	if _, err := r.service.Video(ctx, pending); !errors.Is(err, domain.ErrClipNotReady) {
		t.Fatalf("err = %v", err)
	}
	ready := r.readyClip(t)
	if _, err := r.service.Video(ctx, ready); !errors.Is(err, domain.ErrMediaMissing) {
		t.Fatalf("err = %v", err)
	}
	path := r.env.Store.ClipPath(ready.MeetingID, ready.ID)
	if err := os.MkdirAll(path[:strings.LastIndex(path, "/")], 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("clip"), 0o640); err != nil {
		t.Fatal(err)
	}
	if got, err := r.service.Video(ctx, ready); err != nil || got != path {
		t.Fatalf("path = %q err=%v", got, err)
	}
	if err := r.service.Delete(ctx, r.account.ID, r.ready.Meeting.ID, ready.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("the file is deleted with the clip: %v", err)
	}
}

type brokenReader struct{}

func (brokenReader) Read([]byte) (int, error) { return 0, testsupport.ErrInjected }

func TestShareReportsRandomFailure(t *testing.T) {
	r := newRig(t)
	ready := r.readyClip(t)
	service := clip.NewService(clip.Dependencies{Meetings: r.env.Meetings, Segments: r.env.Segments, Clips: r.env.Clips, Store: r.env.Store, Queue: r.env.Queue, Tx: r.env.DB, Random: brokenReader{}})
	if _, err := service.Share(context.Background(), r.account.ID, r.ready.Meeting.ID, ready.ID, true); err == nil {
		t.Fatal("expected an error")
	}
}

func TestDatabaseFailuresAreReported(t *testing.T) {
	r := newRig(t)
	ctx := context.Background()
	r.env.Break(t, "transcript_segment")
	if _, err := r.service.Create(ctx, r.account.ID, r.ready.Meeting.ID, r.input()); err == nil {
		t.Fatal("create must fail")
	}
	r.env.Break(t, "clip")
	if _, err := r.service.List(ctx, r.account.ID, r.ready.Meeting.ID); err == nil {
		t.Fatal("list must fail")
	}
}
