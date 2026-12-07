package testsupport

import (
	"context"
	"strings"
	"testing"
	"time"

	"framenotes/api/internal/domain"
)

func (e *Env) Account(t *testing.T, email string) domain.Account {
	t.Helper()
	account, err := e.Accounts.Create(context.Background(), domain.AccountProfile{Name: "Ana", Email: email}, "hash:secret-123")
	if err != nil {
		t.Fatal(err)
	}
	return account
}

func (e *Env) Uploaded(t *testing.T, accountID int64, title string, hasVideo, hasAudio bool) domain.Meeting {
	t.Helper()
	ctx := context.Background()
	meeting, err := e.Meetings.Create(ctx, domain.MeetingDraft{
		AccountID: accountID, Title: title, Source: domain.SourceUpload, RecordedAt: e.Now, DurationMs: 60000, HasVideo: hasVideo, HasAudio: hasAudio,
	})
	if err != nil {
		t.Fatal(err)
	}
	path, err := e.Store.SaveUpload(ctx, strings.NewReader("source"))
	if err != nil {
		t.Fatal(err)
	}
	if err := e.Store.AdoptUpload(ctx, path, meeting.ID, "mp4"); err != nil {
		t.Fatal(err)
	}
	return meeting
}

func Words(texts ...string) []domain.Word {
	return WordsFrom(0, texts...)
}

func WordsFrom(startMs int64, texts ...string) []domain.Word {
	words := make([]domain.Word, 0, len(texts))
	for index, text := range texts {
		start := startMs + int64(index)*500
		words = append(words, domain.Word{Text: text, StartMs: start, EndMs: start + 400})
	}
	return words
}

type Ready struct {
	Meeting  domain.Meeting
	Speakers []domain.Speaker
	Segments []domain.Segment
	Scenes   []domain.Scene
}

func (e *Env) Transcribed(t *testing.T, accountID int64, title string) Ready {
	t.Helper()
	ctx := context.Background()
	meeting := e.Uploaded(t, accountID, title, true, true)
	hasSpeech := true
	prepared := domain.PreparedMedia{DurationMs: 60000, Width: 1280, Height: 720, Waveform: domain.FlatWaveform()}
	if err := e.Meetings.Advance(ctx, meeting.ID, domain.Progress{Next: domain.StepDiarize, Media: &prepared}); err != nil {
		t.Fatal(err)
	}
	if err := e.Segments.ReplaceTranscript(ctx, meeting.ID, []domain.SegmentDraft{
		{Number: 1, Words: WordsFrom(0, "Hola", "soy", "Lucía.")},
		{Number: 2, Words: WordsFrom(10000, "Hola", "Lucía,", "yo", "soy", "Martín.")},
		{Number: 1, Words: WordsFrom(20000, "Las", "ventas", "del", "trimestre", "fueron", "1.240", "unidades.")},
	}); err != nil {
		t.Fatal(err)
	}
	scenes, err := e.Scenes.ReplaceScenes(ctx, meeting.ID, []domain.SceneDraft{{StartMs: 0, FrameMs: 500}, {StartMs: 20000, FrameMs: 20500}})
	if err != nil {
		t.Fatal(err)
	}
	visible := "Ventas Q3: 1.240 unidades"
	if err := e.Scenes.SaveDescriptions(ctx, []domain.SceneDescription{
		{SceneID: scenes[0].ID, Description: "Portada de la presentación."},
		{SceneID: scenes[1].ID, Description: "Diapositiva de ventas.", VisibleText: visible},
	}, e.Now); err != nil {
		t.Fatal(err)
	}
	if err := e.Meetings.Advance(ctx, meeting.ID, domain.Progress{Next: domain.StepWriteNotes, HasSpeech: &hasSpeech}); err != nil {
		t.Fatal(err)
	}
	ready := e.reload(t, meeting.ID)
	ready.Scenes, ready.Segments = e.scenesOf(t, meeting.ID), e.segmentsOf(t, meeting.ID)
	return ready
}

func (e *Env) reload(t *testing.T, id int64) Ready {
	t.Helper()
	meeting, err := e.Meetings.Get(context.Background(), id)
	if err != nil {
		t.Fatal(err)
	}
	speakers, err := e.Speakers.ListByMeeting(context.Background(), id)
	if err != nil {
		t.Fatal(err)
	}
	return Ready{Meeting: meeting, Speakers: speakers}
}

func (e *Env) scenesOf(t *testing.T, id int64) []domain.Scene {
	t.Helper()
	scenes, err := e.Scenes.ListByMeeting(context.Background(), id)
	if err != nil {
		t.Fatal(err)
	}
	return scenes
}

func (e *Env) segmentsOf(t *testing.T, id int64) []domain.Segment {
	t.Helper()
	segments, err := e.Segments.ListByMeeting(context.Background(), id)
	if err != nil {
		t.Fatal(err)
	}
	return segments
}

func (e *Env) Reload(t *testing.T, id int64) domain.Meeting {
	t.Helper()
	return e.reload(t, id).Meeting
}

func (e *Env) Files(t *testing.T, ready Ready) {
	t.Helper()
	paths := []string{e.Store.MediaPath(ready.Meeting.ID), e.Store.PosterPath(ready.Meeting.ID)}
	for _, scene := range ready.Scenes {
		paths = append(paths, e.Store.ScenePath(ready.Meeting.ID, scene.ID), e.Store.SceneThumbnailPath(ready.Meeting.ID, scene.ID))
	}
	for _, path := range paths {
		if err := write(path, strings.Repeat("0123456789", 20)); err != nil {
			t.Fatal(err)
		}
	}
}

func (e *Env) Finished(t *testing.T, accountID int64, title string) Ready {
	t.Helper()
	ctx := context.Background()
	ready := e.Transcribed(t, accountID, title)
	first, second := ready.Speakers[0].ID, ready.Speakers[1].ID
	opening, middle, closing := ready.Segments[0].ID, ready.Segments[1].ID, ready.Segments[2].ID
	slide := ready.Scenes[1].ID
	due := time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC)
	err := e.Notes.ReplaceNotes(ctx, ready.Meeting.ID, domain.Notes{
		Summary:   "Hablaron " + domain.SpeakerMarker(first) + " y " + domain.SpeakerMarker(second) + " de las ventas.",
		Chapters:  []domain.Chapter{{Title: "Presentaciones", Summary: "Se presentan.", SegmentID: opening}, {Title: "Ventas", Summary: "Cifras del trimestre.", SegmentID: closing, SceneID: &slide}},
		Decisions: []domain.Decision{{Text: domain.SpeakerMarker(first) + " seguirá con el plan.", SegmentID: &closing, SceneID: &slide}},
		Tasks:     []domain.Task{{Text: "Enviar el informe", OwnerSpeakerID: &first, DueOn: &due, DueText: "el lunes", SegmentID: &middle, SceneID: &slide}},
		Suggestions: []domain.SpeakerSuggestion{
			{SpeakerID: first, SegmentID: opening, Name: "Lucía", Status: domain.SuggestionStatusPending},
			{SpeakerID: second, SegmentID: middle, Name: "Martín", Status: domain.SuggestionStatusPending},
		},
		Questions: []string{"¿Cuántas unidades se vendieron?"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := e.Meetings.SaveNotesSummary(ctx, ready.Meeting.ID, "Hablaron "+domain.SpeakerMarker(first)+" y "+domain.SpeakerMarker(second)+" de las ventas.", []string{"¿Cuántas unidades se vendieron?"}, e.Now); err != nil {
		t.Fatal(err)
	}
	if err := e.Meetings.Advance(ctx, ready.Meeting.ID, domain.Progress{}); err != nil {
		t.Fatal(err)
	}
	ready.Meeting = e.Reload(t, ready.Meeting.ID)
	e.Files(t, ready)
	return ready
}
