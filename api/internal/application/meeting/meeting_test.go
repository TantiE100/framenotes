package meeting_test

import (
	"bytes"
	"context"
	"crypto/rand"
	"errors"
	"os"
	"strings"
	"testing"

	"framenotes/api/internal/application/meeting"
	"framenotes/api/internal/domain"
	"framenotes/api/internal/testsupport"
)

type rig struct {
	env     *testsupport.Env
	service *meeting.Service
	account domain.Account
}

func newRig(t *testing.T) rig {
	t.Helper()
	env := testsupport.NewEnv(t)
	service := meeting.NewService(meeting.Dependencies{
		Meetings: env.Meetings, Speakers: env.Speakers, Scenes: env.Scenes, Store: env.Store, Processor: env.Processor,
		Queue: env.Queue, Tx: env.DB, Now: env.Clock, Random: rand.Reader,
	})
	return rig{env: env, service: service, account: env.Account(t, "ana@example.com")}
}

func (r rig) upload(title, filename string) (meeting.View, error) {
	return r.service.Upload(context.Background(), meeting.Upload{
		AccountID: r.account.ID, Title: title, Source: domain.SourceUpload, Filename: filename, Content: strings.NewReader("bytes"),
	})
}

func TestUploadCreatesTheMeetingAndEnqueuesPrepare(t *testing.T) {
	r := newRig(t)
	r.env.Processor.Info.CreationTime = "2026-12-01T10:00:00Z"
	view, err := r.upload("  Revisión  ", "grabacion.mp4")
	if err != nil {
		t.Fatal(err)
	}
	got := view.Meeting
	if got.Title != "Revisión" || got.Status != domain.MeetingStatusProcessing || got.Step != domain.StepPrepare || !got.HasVideo || !got.HasAudio {
		t.Fatalf("meeting = %+v", got)
	}
	if got.RecordedAt.Format("2006-01-02") != "2026-12-01" {
		t.Fatalf("recorded at = %v", got.RecordedAt)
	}
	jobs := r.env.Queue.Take()
	if len(jobs) != 1 || jobs[0] != domain.StepJob(domain.StepPrepare, got.ID) {
		t.Fatalf("jobs = %v", jobs)
	}
	if _, err := r.env.Store.SourcePath(context.Background(), got.ID); err != nil {
		t.Fatal(err)
	}
}

func TestUploadTitleFallsBackToFilenameAndRecordedAtToUploadTime(t *testing.T) {
	r := newRig(t)
	r.env.Processor.Info.CreationTime = "2099-01-01T00:00:00Z"
	view, err := r.upload("", "Reunión semanal.mp4")
	if err != nil {
		t.Fatal(err)
	}
	if view.Meeting.Title != "Reunión semanal" || !view.Meeting.RecordedAt.Equal(r.env.Now) {
		t.Fatalf("meeting = %+v", view.Meeting)
	}
}

func TestUploadRejectsWithoutLeavingFiles(t *testing.T) {
	cases := []struct {
		name    string
		arrange func(r rig)
		title   string
		file    string
		want    error
	}{
		{"format", func(r rig) {}, "", "nota.txt", domain.ErrMediaFormat},
		{"title too long", func(r rig) {}, strings.Repeat("a", 121), "a.mp4", domain.ErrMeetingTitleTooLong},
		{"unreadable", func(r rig) { r.env.Processor.Failures["Probe"] = testsupport.ErrInjected }, "", "a.mp4", domain.ErrMediaUnreadable},
		{"empty", func(r rig) { r.env.Processor.Info = domain.MediaInfo{Container: "mov", DurationMs: 1000} }, "", "a.mp4", domain.ErrMediaEmpty},
		{"too long", func(r rig) { r.env.Processor.Info.DurationMs = domain.RecordingMaxDurationMs + 1 }, "", "a.mp4", domain.ErrMediaTooLong},
		{"family", func(r rig) { r.env.Processor.Info.Container = "wav" }, "", "a.mp4", domain.ErrMediaFormat},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig(t)
			tc.arrange(r)
			if _, err := r.upload(tc.title, tc.file); !errors.Is(err, tc.want) {
				t.Fatalf("err = %v, want %v", err, tc.want)
			}
			page, _ := r.service.List(context.Background(), r.account.ID, nil)
			if len(page.Items) != 0 || len(r.env.Queue.Take()) != 0 {
				t.Fatal("a rejected upload creates no meeting and no job")
			}
			entries, _ := os.ReadDir(r.env.Root + "/uploads")
			if len(entries) != 0 {
				t.Fatalf("uploads left behind: %v", entries)
			}
		})
	}
}

func TestUploadAcceptsTheDurationLimit(t *testing.T) {
	r := newRig(t)
	r.env.Processor.Info.DurationMs = domain.RecordingMaxDurationMs
	if _, err := r.upload("", "a.mp4"); err != nil {
		t.Fatal(err)
	}
}

func TestUploadCancelledReportsTheContext(t *testing.T) {
	r := newRig(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	r.env.Processor.Failures["Probe"] = testsupport.ErrInjected
	_, err := r.service.Upload(ctx, meeting.Upload{AccountID: r.account.ID, Source: domain.SourceUpload, Filename: "a.mp4", Content: bytes.NewReader([]byte("x"))})
	if err == nil {
		t.Fatal("expected an error")
	}
}

func TestUploadRejectsUnknownSource(t *testing.T) {
	r := newRig(t)
	_, err := r.service.Upload(context.Background(), meeting.Upload{AccountID: r.account.ID, Source: "dream", Filename: "a.mp4", Content: strings.NewReader("x")})
	if !errors.Is(err, domain.ErrSourceInvalid) {
		t.Fatalf("err = %v", err)
	}
}

func TestListPaginatesNewestFirst(t *testing.T) {
	r := newRig(t)
	for range domain.LibraryPageSize + 1 {
		r.env.Uploaded(t, r.account.ID, "Reunión", true, true)
		r.env.Now = r.env.Now.Add(60e9)
	}
	first, err := r.service.List(context.Background(), r.account.ID, nil)
	if err != nil || len(first.Items) != domain.LibraryPageSize || first.Next == nil {
		t.Fatalf("page = %d next=%v err=%v", len(first.Items), first.Next, err)
	}
	second, err := r.service.List(context.Background(), r.account.ID, first.Next)
	if err != nil || len(second.Items) != 1 || second.Next != nil {
		t.Fatalf("page = %d next=%v err=%v", len(second.Items), second.Next, err)
	}
	if !first.Items[0].Meeting.RecordedAt.After(second.Items[0].Meeting.RecordedAt) {
		t.Fatal("newest first")
	}
}

func TestListIncludesSpeakers(t *testing.T) {
	r := newRig(t)
	ready := r.env.Transcribed(t, r.account.ID, "Con voces")
	page, err := r.service.List(context.Background(), r.account.ID, nil)
	if err != nil || len(page.Items) != 1 || len(page.Items[0].Speakers) != len(ready.Speakers) || len(ready.Speakers) == 0 {
		t.Fatalf("page = %+v err=%v", page, err)
	}
}

func TestOtherAccountsSeeNothing(t *testing.T) {
	r := newRig(t)
	owned := r.env.Uploaded(t, r.account.ID, "Mía", true, true)
	other := r.env.Account(t, "other@example.com")
	ctx := context.Background()
	if _, err := r.service.Get(ctx, other.ID, owned.ID); !errors.Is(err, domain.ErrMeetingNotFound) {
		t.Fatalf("get = %v", err)
	}
	if _, err := r.service.Rename(ctx, other.ID, owned.ID, "Robada"); !errors.Is(err, domain.ErrMeetingNotFound) {
		t.Fatalf("rename = %v", err)
	}
	if err := r.service.Delete(ctx, other.ID, owned.ID); !errors.Is(err, domain.ErrMeetingNotFound) {
		t.Fatalf("delete = %v", err)
	}
	if _, err := r.service.Share(ctx, other.ID, owned.ID, true); !errors.Is(err, domain.ErrMeetingNotFound) {
		t.Fatalf("share = %v", err)
	}
	if _, err := r.service.Retry(ctx, other.ID, owned.ID); !errors.Is(err, domain.ErrMeetingNotFound) {
		t.Fatalf("retry = %v", err)
	}
	page, _ := r.service.List(ctx, other.ID, nil)
	if len(page.Items) != 0 {
		t.Fatal("the other account lists nothing")
	}
}

func TestRenameValidatesAndSaves(t *testing.T) {
	r := newRig(t)
	owned := r.env.Uploaded(t, r.account.ID, "Vieja", true, true)
	view, err := r.service.Rename(context.Background(), r.account.ID, owned.ID, "  Nueva ")
	if err != nil || view.Meeting.Title != "Nueva" {
		t.Fatalf("view = %+v err=%v", view, err)
	}
	if _, err := r.service.Rename(context.Background(), r.account.ID, owned.ID, " "); !errors.Is(err, domain.ErrMeetingTitleRequired) {
		t.Fatalf("err = %v", err)
	}
	if _, err := r.service.Rename(context.Background(), r.account.ID, owned.ID, strings.Repeat("a", 120)); err != nil {
		t.Fatalf("the title limit is accepted: %v", err)
	}
}

func TestDeleteRemovesTheMeetingAndItsFiles(t *testing.T) {
	r := newRig(t)
	owned := r.env.Uploaded(t, r.account.ID, "Borrar", true, true)
	if err := r.service.Delete(context.Background(), r.account.ID, owned.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := r.service.Get(context.Background(), r.account.ID, owned.ID); !errors.Is(err, domain.ErrMeetingNotFound) {
		t.Fatalf("err = %v", err)
	}
	if _, err := r.env.Store.SourcePath(context.Background(), owned.ID); !errors.Is(err, domain.ErrMediaMissing) {
		t.Fatalf("files must be gone: %v", err)
	}
}

func TestRetryResumesTheFailedStep(t *testing.T) {
	r := newRig(t)
	ready := r.env.Transcribed(t, r.account.ID, "Falló")
	ctx := context.Background()
	if _, err := r.service.Retry(ctx, r.account.ID, ready.Meeting.ID); !errors.Is(err, domain.ErrMeetingNotFailed) {
		t.Fatalf("a meeting that did not fail cannot retry: %v", err)
	}
	if err := r.env.Meetings.MarkFailed(ctx, ready.Meeting.ID, "Falló la IA."); err != nil {
		t.Fatal(err)
	}
	view, err := r.service.Retry(ctx, r.account.ID, ready.Meeting.ID)
	if err != nil || view.Meeting.Status != domain.MeetingStatusProcessing || view.Meeting.Failure != "" {
		t.Fatalf("view = %+v err=%v", view.Meeting, err)
	}
	jobs := r.env.Queue.Take()
	if len(jobs) != 1 || jobs[0] != domain.StepJob(domain.StepWriteNotes, ready.Meeting.ID) {
		t.Fatalf("jobs = %v", jobs)
	}
}

func TestShareTokenLifecycle(t *testing.T) {
	r := newRig(t)
	owned := r.env.Uploaded(t, r.account.ID, "Compartida", true, true)
	ctx := context.Background()
	on, err := r.service.Share(ctx, r.account.ID, owned.ID, true)
	if err != nil || len(on.Meeting.ShareToken) < 40 {
		t.Fatalf("token = %q err=%v", on.Meeting.ShareToken, err)
	}
	again, _ := r.service.Share(ctx, r.account.ID, owned.ID, true)
	if again.Meeting.ShareToken != on.Meeting.ShareToken {
		t.Fatal("enabling twice keeps the token")
	}
	off, _ := r.service.Share(ctx, r.account.ID, owned.ID, false)
	if off.Meeting.ShareToken != "" {
		t.Fatal("disabling clears the token")
	}
	if _, err := r.env.Meetings.FindByShareToken(ctx, on.Meeting.ShareToken); !errors.Is(err, domain.ErrShareInvalid) {
		t.Fatalf("the old token must stop working: %v", err)
	}
	renewed, _ := r.service.Share(ctx, r.account.ID, owned.ID, true)
	if renewed.Meeting.ShareToken == "" || renewed.Meeting.ShareToken == on.Meeting.ShareToken {
		t.Fatal("reactivating creates a new token")
	}
	if _, err := r.service.Share(ctx, r.account.ID, owned.ID, false); err != nil {
		t.Fatal(err)
	}
	if _, err := r.service.Share(ctx, r.account.ID, owned.ID, false); err != nil {
		t.Fatalf("disabling twice is harmless: %v", err)
	}
}

type brokenReader struct{}

func (brokenReader) Read([]byte) (int, error) { return 0, testsupport.ErrInjected }

func TestShareReportsRandomFailure(t *testing.T) {
	r := newRig(t)
	owned := r.env.Uploaded(t, r.account.ID, "Compartida", true, true)
	service := meeting.NewService(meeting.Dependencies{Meetings: r.env.Meetings, Speakers: r.env.Speakers, Tx: r.env.DB, Random: brokenReader{}})
	if _, err := service.Share(context.Background(), r.account.ID, owned.ID, true); err == nil {
		t.Fatal("expected an error")
	}
}

func TestMediaPosterAndFramesNeedTheirFiles(t *testing.T) {
	r := newRig(t)
	ready := r.env.Transcribed(t, r.account.ID, "Archivos")
	ctx := context.Background()
	if _, err := r.service.Media(ctx, ready.Meeting); !errors.Is(err, domain.ErrMediaMissing) {
		t.Fatalf("media before prepare = %v", err)
	}
	if _, err := r.service.Poster(ctx, ready.Meeting); !errors.Is(err, domain.ErrMediaMissing) {
		t.Fatalf("poster before prepare = %v", err)
	}
	for _, path := range []string{r.env.Store.MediaPath(ready.Meeting.ID), r.env.Store.PosterPath(ready.Meeting.ID), r.env.Store.ScenePath(ready.Meeting.ID, ready.Scenes[0].ID), r.env.Store.SceneThumbnailPath(ready.Meeting.ID, ready.Scenes[0].ID)} {
		if err := os.MkdirAll(path[:strings.LastIndex(path, "/")], 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("x"), 0o640); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := r.service.Media(ctx, ready.Meeting); err != nil {
		t.Fatal(err)
	}
	if _, err := r.service.Poster(ctx, ready.Meeting); err != nil {
		t.Fatal(err)
	}
	for _, thumbnail := range []bool{false, true} {
		if _, err := r.service.SceneFrame(ctx, ready.Meeting, ready.Scenes[0].ID, thumbnail); err != nil {
			t.Fatalf("thumbnail=%v: %v", thumbnail, err)
		}
	}
	if _, err := r.service.SceneFrame(ctx, ready.Meeting, 999999, false); !errors.Is(err, domain.ErrSceneNotFound) {
		t.Fatalf("err = %v", err)
	}
	audio := ready.Meeting
	audio.HasVideo = false
	if _, err := r.service.Poster(ctx, audio); !errors.Is(err, domain.ErrMediaMissing) {
		t.Fatalf("an audio-only meeting has no poster: %v", err)
	}
}

func TestListScenesAndSpeakers(t *testing.T) {
	r := newRig(t)
	ready := r.env.Transcribed(t, r.account.ID, "Listas")
	scenes, err := r.service.ListScenes(context.Background(), ready.Meeting)
	if err != nil || len(scenes) != 2 {
		t.Fatalf("scenes = %v err=%v", scenes, err)
	}
	speakers, err := r.service.ListSpeakers(context.Background(), ready.Meeting)
	if err != nil || len(speakers) != 2 {
		t.Fatalf("speakers = %v err=%v", speakers, err)
	}
}

func TestLimitsDescribeTheRecordingRules(t *testing.T) {
	r := newRig(t)
	limits := r.service.Limits()
	if limits.RecordingMaxBytes != domain.RecordingMaxBytes || limits.ClipMinDurationMs != domain.ClipMinDurationMs || len(limits.Extensions) == 0 || len(limits.MediaTypes) == 0 {
		t.Fatalf("limits = %+v", limits)
	}
}

func TestDatabaseFailuresAreReported(t *testing.T) {
	r := newRig(t)
	owned := r.env.Uploaded(t, r.account.ID, "Rota", true, true)
	r.env.Break(t, "speaker")
	ctx := context.Background()
	if _, err := r.service.Get(ctx, r.account.ID, owned.ID); err == nil {
		t.Fatal("get must fail")
	}
	if _, err := r.service.List(ctx, r.account.ID, nil); err == nil {
		t.Fatal("list must fail")
	}
	if _, err := r.service.Rename(ctx, r.account.ID, owned.ID, "x"); err == nil {
		t.Fatal("rename must fail")
	}
	if _, err := r.service.ListSpeakers(ctx, owned); err == nil {
		t.Fatal("speakers must fail")
	}
}

func TestSceneAndMeetingFailuresAreReported(t *testing.T) {
	r := newRig(t)
	owned := r.env.Uploaded(t, r.account.ID, "Rota", true, true)
	r.env.Break(t, "scene")
	ctx := context.Background()
	if _, err := r.service.ListScenes(ctx, owned); err == nil {
		t.Fatal("scenes must fail")
	}
	r.env.Break(t, "meeting")
	if err := r.service.Delete(ctx, r.account.ID, owned.ID); err == nil {
		t.Fatal("delete must fail")
	}
	if _, err := r.upload("", "a.mp4"); err == nil {
		t.Fatal("upload must fail without the table")
	}
}
