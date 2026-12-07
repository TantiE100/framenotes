package transcript_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"framenotes/api/internal/application/transcript"
	"framenotes/api/internal/domain"
	"framenotes/api/internal/testsupport"
)

type rig struct {
	env     *testsupport.Env
	service *transcript.Service
	account domain.Account
	ready   testsupport.Ready
}

func newRig(t *testing.T) rig {
	t.Helper()
	env := testsupport.NewEnv(t)
	service := transcript.NewService(transcript.Dependencies{Meetings: env.Meetings, Speakers: env.Speakers, Segments: env.Segments, Tx: env.DB, Now: env.Clock})
	account := env.Account(t, "ana@example.com")
	ready := env.Transcribed(t, account.ID, "Reunión")
	if err := env.Meetings.Advance(context.Background(), ready.Meeting.ID, domain.Progress{Next: ""}); err != nil {
		t.Fatal(err)
	}
	ready.Meeting = env.Reload(t, ready.Meeting.ID)
	return rig{env: env, service: service, account: account, ready: ready}
}

func ptr[T any](value T) *T { return &value }

func TestSegmentsAreEmptyUntilTranscribed(t *testing.T) {
	r := newRig(t)
	pending := r.env.Uploaded(t, r.account.ID, "Pendiente", true, true)
	segments, err := r.service.ListSegments(context.Background(), pending)
	if err != nil || len(segments) != 0 {
		t.Fatalf("segments = %v err=%v", segments, err)
	}
	segments, err = r.service.ListSegments(context.Background(), r.ready.Meeting)
	if err != nil || len(segments) != 3 {
		t.Fatalf("segments = %d err=%v", len(segments), err)
	}
}

func TestEditSegmentTextMarksNotesStale(t *testing.T) {
	r := newRig(t)
	segment := r.ready.Segments[0]
	updated, err := r.service.EditSegment(context.Background(), r.account.ID, r.ready.Meeting.ID, segment.ID, domain.SegmentEdit{Text: ptr("Hola, soy Lucía Pérez.")})
	if err != nil {
		t.Fatal(err)
	}
	if updated.Text != "Hola, soy Lucía Pérez." || updated.EditedAt == nil || len(updated.Words) != 4 {
		t.Fatalf("segment = %+v", updated)
	}
	meeting := r.env.Reload(t, r.ready.Meeting.ID)
	if meeting.TranscriptEditedAt == nil {
		t.Fatal("the meeting remembers the edit")
	}
}

func TestEditSegmentReassignsTheSpeaker(t *testing.T) {
	r := newRig(t)
	target := r.ready.Speakers[1]
	updated, err := r.service.EditSegment(context.Background(), r.account.ID, r.ready.Meeting.ID, r.ready.Segments[0].ID, domain.SegmentEdit{SpeakerID: &target.ID})
	if err != nil || updated.SpeakerID != target.ID {
		t.Fatalf("segment = %+v err=%v", updated, err)
	}
	both, err := r.service.EditSegment(context.Background(), r.account.ID, r.ready.Meeting.ID, r.ready.Segments[1].ID, domain.SegmentEdit{SpeakerID: &r.ready.Speakers[0].ID, Text: ptr("Hola Lucía")})
	if err != nil || both.SpeakerID != r.ready.Speakers[0].ID || both.Text != "Hola Lucía" {
		t.Fatalf("segment = %+v err=%v", both, err)
	}
}

func TestEditSegmentRejections(t *testing.T) {
	r := newRig(t)
	ctx := context.Background()
	id := r.ready.Meeting.ID
	segment := r.ready.Segments[0].ID
	other := r.env.Account(t, "other@example.com")
	otherMeeting := r.env.Transcribed(t, other.ID, "Ajena")
	cases := []struct {
		name string
		run  func() error
		want error
	}{
		{"empty edit", func() error {
			_, err := r.service.EditSegment(ctx, r.account.ID, id, segment, domain.SegmentEdit{})
			return err
		}, domain.ErrSegmentEditEmpty},
		{"blank text", func() error {
			_, err := r.service.EditSegment(ctx, r.account.ID, id, segment, domain.SegmentEdit{Text: ptr("  ")})
			return err
		}, domain.ErrSegmentTextRequired},
		{"long text", func() error {
			_, err := r.service.EditSegment(ctx, r.account.ID, id, segment, domain.SegmentEdit{Text: ptr(strings.Repeat("a", 2001))})
			return err
		}, domain.ErrSegmentTextTooLong},
		{"other account", func() error {
			_, err := r.service.EditSegment(ctx, other.ID, id, segment, domain.SegmentEdit{Text: ptr("x")})
			return err
		}, domain.ErrMeetingNotFound},
		{"segment of another meeting", func() error {
			_, err := r.service.EditSegment(ctx, r.account.ID, id, otherMeeting.Segments[0].ID, domain.SegmentEdit{Text: ptr("x")})
			return err
		}, domain.ErrSegmentNotFound},
		{"speaker of another meeting", func() error {
			_, err := r.service.EditSegment(ctx, r.account.ID, id, segment, domain.SegmentEdit{SpeakerID: &otherMeeting.Speakers[0].ID})
			return err
		}, domain.ErrSpeakerNotFound},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.run(); !errors.Is(err, tc.want) {
				t.Fatalf("err = %v, want %v", err, tc.want)
			}
		})
	}
}

func TestEditingNeedsAReadyTranscript(t *testing.T) {
	r := newRig(t)
	ctx := context.Background()
	pending := r.env.Uploaded(t, r.account.ID, "Pendiente", true, true)
	if _, err := r.service.CreateSpeaker(ctx, r.account.ID, pending.ID); !errors.Is(err, domain.ErrMeetingProcessing) {
		t.Fatalf("err = %v", err)
	}
	if err := r.env.Meetings.MarkFailed(ctx, pending.ID, "Falló."); err != nil {
		t.Fatal(err)
	}
	if _, err := r.service.CreateSpeaker(ctx, r.account.ID, pending.ID); !errors.Is(err, domain.ErrTranscriptNotReady) {
		t.Fatalf("err = %v", err)
	}
	if err := r.env.Meetings.Resume(ctx, r.ready.Meeting.ID, domain.StepWriteNotes); err != nil {
		t.Fatal(err)
	}
	if _, err := r.service.CreateSpeaker(ctx, r.account.ID, r.ready.Meeting.ID); !errors.Is(err, domain.ErrMeetingProcessing) {
		t.Fatalf("err = %v", err)
	}
	if _, err := r.service.RenameSpeaker(ctx, r.account.ID, r.ready.Meeting.ID, r.ready.Speakers[0].ID, ptr("Lucía")); !errors.Is(err, domain.ErrMeetingProcessing) {
		t.Fatalf("err = %v", err)
	}
	if err := r.env.Meetings.MarkFailed(ctx, r.ready.Meeting.ID, "Falló."); err != nil {
		t.Fatal(err)
	}
	if _, err := r.service.CreateSpeaker(ctx, r.account.ID, r.ready.Meeting.ID); err != nil {
		t.Fatalf("a meeting failed in notes keeps its transcript editable: %v", err)
	}
}

func TestCreateSpeakerTakesTheNextNumber(t *testing.T) {
	r := newRig(t)
	created, err := r.service.CreateSpeaker(context.Background(), r.account.ID, r.ready.Meeting.ID)
	if err != nil || created.Speaker.Number != 3 || created.Speaker.Label() != "Hablante 3" || created.Speaker.SegmentCount != 0 {
		t.Fatalf("speaker = %+v err=%v", created, err)
	}
}

func TestRenameSpeakerAndClear(t *testing.T) {
	r := newRig(t)
	ctx := context.Background()
	speaker := r.ready.Speakers[0]
	named, err := r.service.RenameSpeaker(ctx, r.account.ID, r.ready.Meeting.ID, speaker.ID, ptr("  Lucía  "))
	if err != nil || named.Speaker.Name != "Lucía" || named.Speaker.Label() != "Lucía" {
		t.Fatalf("speaker = %+v err=%v", named, err)
	}
	cleared, err := r.service.RenameSpeaker(ctx, r.account.ID, r.ready.Meeting.ID, speaker.ID, nil)
	if err != nil || cleared.Speaker.Name != "" || cleared.Speaker.Label() != "Hablante 1" {
		t.Fatalf("speaker = %+v err=%v", cleared, err)
	}
	if _, err := r.service.RenameSpeaker(ctx, r.account.ID, r.ready.Meeting.ID, speaker.ID, ptr(" ")); !errors.Is(err, domain.ErrSpeakerNameRequired) {
		t.Fatalf("err = %v", err)
	}
	if _, err := r.service.RenameSpeaker(ctx, r.account.ID, r.ready.Meeting.ID, speaker.ID, ptr(strings.Repeat("a", 61))); !errors.Is(err, domain.ErrSpeakerNameTooLong) {
		t.Fatalf("err = %v", err)
	}
	if _, err := r.service.RenameSpeaker(ctx, r.account.ID, r.ready.Meeting.ID, speaker.ID, ptr(strings.Repeat("a", 60))); err != nil {
		t.Fatalf("the 60 character limit is accepted: %v", err)
	}
	if _, err := r.service.RenameSpeaker(ctx, r.account.ID, r.ready.Meeting.ID, 999999, ptr("x")); !errors.Is(err, domain.ErrSpeakerNotFound) {
		t.Fatalf("err = %v", err)
	}
}

func (r rig) suggest(t *testing.T) []domain.SpeakerSuggestion {
	t.Helper()
	notes := domain.Notes{
		Summary: "Resumen.",
		Suggestions: []domain.SpeakerSuggestion{
			{SpeakerID: r.ready.Speakers[0].ID, SegmentID: r.ready.Segments[0].ID, Name: "Lucía", Status: domain.SuggestionStatusPending},
			{SpeakerID: r.ready.Speakers[0].ID, SegmentID: r.ready.Segments[2].ID, Name: "Lu", Status: domain.SuggestionStatusPending},
			{SpeakerID: r.ready.Speakers[1].ID, SegmentID: r.ready.Segments[1].ID, Name: "Martín", Status: domain.SuggestionStatusPending},
		},
	}
	if err := r.env.Notes.ReplaceNotes(context.Background(), r.ready.Meeting.ID, notes); err != nil {
		t.Fatal(err)
	}
	suggestions, err := r.env.Speakers.ListSuggestions(context.Background(), r.ready.Meeting.ID)
	if err != nil || len(suggestions) != 3 {
		t.Fatalf("suggestions = %v err=%v", suggestions, err)
	}
	return suggestions
}

func TestSpeakersListPendingSuggestions(t *testing.T) {
	r := newRig(t)
	r.suggest(t)
	details, err := r.service.ListSpeakers(context.Background(), r.ready.Meeting)
	if err != nil || len(details) != 2 || len(details[0].Suggestions) != 2 || len(details[1].Suggestions) != 1 {
		t.Fatalf("details = %+v err=%v", details, err)
	}
}

func TestAcceptingASuggestionNamesTheSpeakerAndClosesTheRest(t *testing.T) {
	r := newRig(t)
	suggestions := r.suggest(t)
	ctx := context.Background()
	accepted, err := r.service.AcceptSuggestion(ctx, r.account.ID, r.ready.Meeting.ID, suggestions[0].SpeakerID, suggestions[0].ID)
	if err != nil || accepted.Speaker.Name != suggestions[0].Name || len(accepted.Suggestions) != 0 {
		t.Fatalf("speaker = %+v err=%v", accepted, err)
	}
	if _, err := r.service.AcceptSuggestion(ctx, r.account.ID, r.ready.Meeting.ID, suggestions[0].SpeakerID, suggestions[1].ID); !errors.Is(err, domain.ErrSuggestionNotFound) {
		t.Fatalf("a closed suggestion cannot be accepted: %v", err)
	}
	if _, err := r.service.AcceptSuggestion(ctx, r.account.ID, r.ready.Meeting.ID, suggestions[2].SpeakerID, suggestions[0].ID); !errors.Is(err, domain.ErrSuggestionNotFound) {
		t.Fatalf("a suggestion of another speaker is not found: %v", err)
	}
}

func TestDismissingASuggestion(t *testing.T) {
	r := newRig(t)
	suggestions := r.suggest(t)
	ctx := context.Background()
	if err := r.service.DismissSuggestion(ctx, r.account.ID, r.ready.Meeting.ID, suggestions[2].SpeakerID, suggestions[2].ID); err != nil {
		t.Fatal(err)
	}
	if err := r.service.DismissSuggestion(ctx, r.account.ID, r.ready.Meeting.ID, suggestions[2].SpeakerID, suggestions[2].ID); !errors.Is(err, domain.ErrSuggestionNotFound) {
		t.Fatalf("dismissing twice = %v", err)
	}
	other := r.env.Account(t, "other@example.com")
	if err := r.service.DismissSuggestion(ctx, other.ID, r.ready.Meeting.ID, suggestions[0].SpeakerID, suggestions[0].ID); !errors.Is(err, domain.ErrSuggestionNotFound) {
		t.Fatalf("another account = %v", err)
	}
}

func TestDatabaseFailuresAreReported(t *testing.T) {
	r := newRig(t)
	ctx := context.Background()
	r.env.Break(t, "speaker_suggestion")
	if _, err := r.service.ListSpeakers(ctx, r.ready.Meeting); err == nil {
		t.Fatal("speakers must fail")
	}
	if _, err := r.service.RenameSpeaker(ctx, r.account.ID, r.ready.Meeting.ID, r.ready.Speakers[0].ID, ptr("x")); err == nil {
		t.Fatal("rename must fail when suggestions cannot be read")
	}
	r.env.Break(t, "transcript_segment")
	if _, err := r.service.ListSegments(ctx, r.ready.Meeting); err == nil {
		t.Fatal("segments must fail")
	}
	r.env.Break(t, "speaker")
	if _, err := r.service.CreateSpeaker(ctx, r.account.ID, r.ready.Meeting.ID); err == nil {
		t.Fatal("create must fail")
	}
}

func TestWriteFailuresAreReported(t *testing.T) {
	ctx := context.Background()
	cases := []struct {
		table string
		run   func(r rig, suggestion domain.SpeakerSuggestion) error
	}{
		{"transcript_segment", func(r rig, _ domain.SpeakerSuggestion) error {
			_, err := r.service.EditSegment(ctx, r.account.ID, r.ready.Meeting.ID, r.ready.Segments[0].ID, domain.SegmentEdit{Text: ptr("x")})
			return err
		}},
		{"speaker", func(r rig, _ domain.SpeakerSuggestion) error {
			_, err := r.service.EditSegment(ctx, r.account.ID, r.ready.Meeting.ID, r.ready.Segments[0].ID, domain.SegmentEdit{SpeakerID: &r.ready.Speakers[1].ID})
			return err
		}},
		{"speaker", func(r rig, s domain.SpeakerSuggestion) error {
			_, err := r.service.AcceptSuggestion(ctx, r.account.ID, r.ready.Meeting.ID, s.SpeakerID, s.ID)
			return err
		}},
		{"speaker_suggestion", func(r rig, s domain.SpeakerSuggestion) error {
			return r.service.DismissSuggestion(ctx, r.account.ID, r.ready.Meeting.ID, s.SpeakerID, s.ID)
		}},
		{"speaker_suggestion", func(r rig, s domain.SpeakerSuggestion) error {
			_, err := r.service.AcceptSuggestion(ctx, r.account.ID, r.ready.Meeting.ID, s.SpeakerID, s.ID)
			return err
		}},
	}
	for _, tc := range cases {
		t.Run(tc.table, func(t *testing.T) {
			r := newRig(t)
			suggestion := r.suggest(t)[0]
			r.env.Break(t, tc.table)
			if err := tc.run(r, suggestion); err == nil {
				t.Fatal("expected an error")
			}
		})
	}
}
