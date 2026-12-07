package shared_test

import (
	"context"
	"errors"
	"testing"

	"framenotes/api/internal/application/shared"
	"framenotes/api/internal/domain"
	"framenotes/api/internal/testsupport"
)

func TestMeetingTokenResolution(t *testing.T) {
	env := testsupport.NewEnv(t)
	service := shared.NewService(env.Meetings, env.Clips)
	account := env.Account(t, "ana@example.com")
	meeting := env.Uploaded(t, account.ID, "Compartida", true, true)
	ctx := context.Background()
	if err := env.Meetings.SetShareToken(ctx, meeting.ID, "token-1"); err != nil {
		t.Fatal(err)
	}
	got, err := service.Meeting(ctx, "token-1")
	if err != nil || got.ID != meeting.ID {
		t.Fatalf("meeting = %+v err=%v", got, err)
	}
	for _, token := range []string{"", "other"} {
		if _, err := service.Meeting(ctx, token); !errors.Is(err, domain.ErrShareInvalid) {
			t.Fatalf("token %q = %v", token, err)
		}
	}
	if err := env.Meetings.SetShareToken(ctx, meeting.ID, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := service.Meeting(ctx, "token-1"); !errors.Is(err, domain.ErrShareInvalid) {
		t.Fatalf("a deactivated link gives no access: %v", err)
	}
}

func TestClipTokenResolution(t *testing.T) {
	env := testsupport.NewEnv(t)
	service := shared.NewService(env.Meetings, env.Clips)
	account := env.Account(t, "ana@example.com")
	ready := env.Transcribed(t, account.ID, "Reunión")
	ctx := context.Background()
	clip, err := env.Clips.Create(ctx, domain.ClipDraft{MeetingID: ready.Meeting.ID, Title: "Clip", StartMs: 0, EndMs: 8000})
	if err != nil {
		t.Fatal(err)
	}
	if err := env.Clips.SetShareToken(ctx, clip.ID, "clip-token"); err != nil {
		t.Fatal(err)
	}
	if _, err := service.Clip(ctx, "clip-token"); !errors.Is(err, domain.ErrShareInvalid) {
		t.Fatalf("a clip still rendering gives no access: %v", err)
	}
	if err := env.Clips.MarkReady(ctx, clip.ID, env.Now); err != nil {
		t.Fatal(err)
	}
	got, err := service.Clip(ctx, "clip-token")
	if err != nil || got.Clip.ID != clip.ID || got.Meeting.ID != ready.Meeting.ID {
		t.Fatalf("clip = %+v err=%v", got, err)
	}
	if _, err := service.Meeting(ctx, "clip-token"); !errors.Is(err, domain.ErrShareInvalid) {
		t.Fatalf("a clip link does not open the meeting: %v", err)
	}
	for _, token := range []string{"", "unknown"} {
		if _, err := service.Clip(ctx, token); !errors.Is(err, domain.ErrShareInvalid) {
			t.Fatalf("token %q = %v", token, err)
		}
	}
	env.Break(t, "meeting")
	if _, err := service.Clip(ctx, "clip-token"); err == nil {
		t.Fatal("expected an error")
	}
}
