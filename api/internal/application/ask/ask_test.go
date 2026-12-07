package ask_test

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"testing"

	"framenotes/api/internal/application/ask"
	"framenotes/api/internal/domain"
	"framenotes/api/internal/domain/ports"
	"framenotes/api/internal/testsupport"
)

type sink struct {
	text  strings.Builder
	cited []ask.Cited
	fail  error
}

func (s *sink) Delta(text string) error {
	s.text.WriteString(text)
	return s.fail
}

func (s *sink) Cite(cited ask.Cited) error {
	s.cited = append(s.cited, cited)
	return s.fail
}

type rig struct {
	env     *testsupport.Env
	service *ask.Service
	account domain.Account
	ready   testsupport.Ready
}

func newRig(t *testing.T) rig {
	t.Helper()
	env := testsupport.NewEnv(t)
	service := ask.NewService(ask.Dependencies{
		Meetings: env.Meetings, Speakers: env.Speakers, Segments: env.Segments, Scenes: env.Scenes, Notes: env.Notes, Tasks: env.Tasks, Search: env.Search, Answerer: env.Answerer,
	})
	account := env.Account(t, "ana@example.com")
	ready := env.Transcribed(t, account.ID, "Ventas Q3")
	owner := ready.Speakers[0].ID
	segment := ready.Segments[2].ID
	if err := env.Notes.ReplaceNotes(context.Background(), ready.Meeting.ID, domain.Notes{
		Summary:   "Habló " + domain.SpeakerMarker(owner) + ".",
		Decisions: []domain.Decision{{Text: "Seguir.", SegmentID: &segment}},
		Tasks:     []domain.Task{{Text: "Enviar informe", OwnerSpeakerID: &owner, DueText: "el lunes", SegmentID: &segment}},
		Questions: []string{"¿Cuántas unidades?", "Otra"},
	}); err != nil {
		t.Fatal(err)
	}
	if err := env.Meetings.SaveNotesSummary(context.Background(), ready.Meeting.ID, "Habló "+domain.SpeakerMarker(owner)+".", []string{"¿Cuántas unidades?", "Otra"}, env.Now); err != nil {
		t.Fatal(err)
	}
	if err := env.Meetings.Advance(context.Background(), ready.Meeting.ID, domain.Progress{}); err != nil {
		t.Fatal(err)
	}
	ready.Meeting = env.Reload(t, ready.Meeting.ID)
	return rig{env: env, service: service, account: account, ready: ready}
}

func question(text string) []domain.ChatMessage {
	return []domain.ChatMessage{{Role: domain.ChatRoleUser, Content: text}}
}

func TestMeetingContextHasTranscriptScreenNotesAndTasks(t *testing.T) {
	r := newRig(t)
	prepared, err := r.service.PrepareMeeting(context.Background(), r.account.ID, r.ready.Meeting.ID, question("¿Qué se vendió?"))
	if err != nil {
		t.Fatal(err)
	}
	r.env.Answerer.Chunks = []string{"Se vendieron 1.240 unidades [Ventas Q3 · 00:", "20]."}
	var out sink
	if err := prepared.Run(context.Background(), &out); err != nil {
		t.Fatal(err)
	}
	input := r.env.Answerer.Inputs[0]
	meeting := input.Meetings[0]
	if meeting.Label != "Ventas Q3" || meeting.Summary != "Habló Hablante 1." || len(meeting.Decisions) != 1 || len(meeting.Tasks) != 1 || meeting.Tasks[0].Owner != "Hablante 1" {
		t.Fatalf("meeting = %+v", meeting)
	}
	var screen, speech int
	for index, line := range meeting.Lines {
		if line.Screen {
			screen++
		} else {
			speech++
		}
		if index > 0 && line.AtMs < meeting.Lines[index-1].AtMs {
			t.Fatal("lines are in time order")
		}
	}
	if screen != 2 || speech != 3 {
		t.Fatalf("screen=%d speech=%d", screen, speech)
	}
	if len(input.Passages) != 0 {
		t.Fatal("a meeting conversation has no passages")
	}
	if out.text.String() != "Se vendieron 1.240 unidades [Ventas Q3 · 00:20]." || len(out.cited) != 1 {
		t.Fatalf("text = %q cited = %+v", out.text.String(), out.cited)
	}
	cited := out.cited[0]
	if cited.Citation.AtMs != 20000 || cited.Citation.MeetingID != r.ready.Meeting.ID || cited.SceneID == nil || *cited.SceneID != r.ready.Scenes[1].ID {
		t.Fatalf("cited = %+v", cited)
	}
}

func TestInvalidCitationsAreDropped(t *testing.T) {
	r := newRig(t)
	r.env.Answerer.Chunks = []string{"Dato [Otra reunión · 00:10] y [Ventas Q3 · 59:00] y bien [Ventas Q3 · 00:05]."}
	prepared, _ := r.service.PrepareMeeting(context.Background(), r.account.ID, r.ready.Meeting.ID, question("¿Qué?"))
	var out sink
	if err := prepared.Run(context.Background(), &out); err != nil {
		t.Fatal(err)
	}
	if len(out.cited) != 1 || out.cited[0].Citation.AtMs != 5000 || strings.Contains(out.text.String(), "Otra reunión") || strings.Contains(out.text.String(), "59:00") {
		t.Fatalf("text = %q cited = %+v", out.text.String(), out.cited)
	}
}

func TestMeetingConversationRules(t *testing.T) {
	r := newRig(t)
	ctx := context.Background()
	if _, err := r.service.PrepareMeeting(ctx, r.account.ID, r.ready.Meeting.ID, nil); !errors.Is(err, domain.ErrConversationEmpty) {
		t.Fatalf("err = %v", err)
	}
	if _, err := r.service.PrepareMeeting(ctx, r.account.ID, 999999, question("x")); !errors.Is(err, domain.ErrMeetingNotFound) {
		t.Fatalf("err = %v", err)
	}
	other := r.env.Account(t, "other@example.com")
	if _, err := r.service.PrepareMeeting(ctx, other.ID, r.ready.Meeting.ID, question("x")); !errors.Is(err, domain.ErrMeetingNotFound) {
		t.Fatalf("another account = %v", err)
	}
	pending := r.env.Uploaded(t, r.account.ID, "Pendiente", true, true)
	if _, err := r.service.PrepareMeeting(ctx, r.account.ID, pending.ID, question("x")); !errors.Is(err, domain.ErrTranscriptNotReady) {
		t.Fatalf("err = %v", err)
	}
}

func TestMeetingWithOnlyScenesCanBeAsked(t *testing.T) {
	r := newRig(t)
	silent := r.env.Uploaded(t, r.account.ID, "Mudo", true, false)
	scenes, err := r.env.Scenes.ReplaceScenes(context.Background(), silent.ID, []domain.SceneDraft{{StartMs: 0, FrameMs: 500}})
	if err != nil {
		t.Fatal(err)
	}
	if err := r.env.Scenes.SaveDescriptions(context.Background(), []domain.SceneDescription{{SceneID: scenes[0].ID, Description: "Una tabla."}}, r.env.Now); err != nil {
		t.Fatal(err)
	}
	if _, err := r.service.PrepareMeeting(context.Background(), r.account.ID, silent.ID, question("¿Qué se ve?")); err != nil {
		t.Fatal(err)
	}
}

func TestLibraryContextHasCatalogAndPassages(t *testing.T) {
	r := newRig(t)
	second := r.env.Transcribed(t, r.account.ID, "Ventas Q3")
	if err := r.env.Meetings.Advance(context.Background(), second.Meeting.ID, domain.Progress{}); err != nil {
		t.Fatal(err)
	}
	prepared, err := r.service.PrepareLibrary(context.Background(), r.account.ID, question("¿Cuántas unidades de ventas?"))
	if err != nil {
		t.Fatal(err)
	}
	var out sink
	r.env.Answerer.Chunks = []string{"Ok."}
	if err := prepared.Run(context.Background(), &out); err != nil {
		t.Fatal(err)
	}
	input := r.env.Answerer.Inputs[0]
	if len(input.Meetings) != 2 || input.Meetings[0].Label == input.Meetings[1].Label {
		t.Fatalf("duplicate titles are told apart: %+v", input.Meetings)
	}
	for _, meeting := range input.Meetings {
		if len(meeting.Lines) != 0 {
			t.Fatal("the catalog has no transcript lines")
		}
	}
	if len(input.Passages) == 0 {
		t.Fatal("the question matches passages")
	}
	var screen bool
	for _, passage := range input.Passages {
		for _, line := range passage.Lines {
			screen = screen || line.Screen
		}
	}
	if !screen {
		t.Fatal("passages include what was shown on screen")
	}
}

func TestLibraryPassagesComeFromMeetingsOutsideTheCatalog(t *testing.T) {
	r := newRig(t)
	ctx := context.Background()
	base := r.env.Now
	r.env.Now = base.Add(-1000 * 3600e9)
	old := r.env.Transcribed(t, r.account.ID, "Muy antigua")
	if err := r.env.Meetings.Advance(ctx, old.Meeting.ID, domain.Progress{}); err != nil {
		t.Fatal(err)
	}
	r.env.Now = base
	for index := range domain.CatalogMeetings {
		extra := r.env.Uploaded(t, r.account.ID, "Reunión "+strconv.Itoa(index), false, true)
		if err := r.env.Meetings.Advance(ctx, extra.ID, domain.Progress{}); err != nil {
			t.Fatal(err)
		}
	}
	prepared, err := r.service.PrepareLibrary(ctx, r.account.ID, question("trimestre"))
	if err != nil {
		t.Fatal(err)
	}
	var out sink
	r.env.Answerer.Chunks = []string{"Ok [Muy antigua · 00:20]."}
	if err := prepared.Run(ctx, &out); err != nil {
		t.Fatal(err)
	}
	if len(out.cited) != 1 || out.cited[0].Citation.MeetingID != old.Meeting.ID {
		t.Fatalf("a passage meeting outside the catalog can be cited: %+v", out.cited)
	}
	if len(r.env.Answerer.Inputs[0].Meetings) != domain.CatalogMeetings {
		t.Fatalf("catalog = %d", len(r.env.Answerer.Inputs[0].Meetings))
	}
}

func TestLibraryWithoutMatchesStillAnswers(t *testing.T) {
	r := newRig(t)
	prepared, err := r.service.PrepareLibrary(context.Background(), r.account.ID, question("zzzz"))
	if err != nil {
		t.Fatal(err)
	}
	r.env.Answerer.Chunks = []string{"No lo encuentro."}
	var out sink
	if err := prepared.Run(context.Background(), &out); err != nil || len(r.env.Answerer.Inputs[0].Passages) != 0 {
		t.Fatalf("err = %v", err)
	}
	if _, err := r.service.PrepareLibrary(context.Background(), r.account.ID, nil); !errors.Is(err, domain.ErrConversationEmpty) {
		t.Fatalf("err = %v", err)
	}
}

func TestAnswererFailuresAreMapped(t *testing.T) {
	cases := []struct {
		err  error
		want error
	}{
		{ports.ErrAIRefused, domain.ErrAIRefused},
		{ports.ErrAIInvalid, domain.ErrAIInvalidResponse},
		{ports.ErrAIUnavailable, domain.ErrAIUnavailable},
		{testsupport.ErrInjected, testsupport.ErrInjected},
	}
	for _, tc := range cases {
		r := newRig(t)
		r.env.Answerer.Err = tc.err
		prepared, _ := r.service.PrepareMeeting(context.Background(), r.account.ID, r.ready.Meeting.ID, question("x"))
		if err := prepared.Run(context.Background(), &sink{}); !errors.Is(err, tc.want) {
			t.Fatalf("err = %v, want %v", err, tc.want)
		}
	}
}

func TestSinkFailureStopsTheStream(t *testing.T) {
	r := newRig(t)
	r.env.Answerer.Chunks = []string{"Hola ", "[Ventas Q3 · 00:05]", " fin"}
	prepared, _ := r.service.PrepareMeeting(context.Background(), r.account.ID, r.ready.Meeting.ID, question("x"))
	if err := prepared.Run(context.Background(), &sink{fail: testsupport.ErrInjected}); !errors.Is(err, testsupport.ErrInjected) {
		t.Fatalf("err = %v", err)
	}
	r2 := newRig(t)
	r2.env.Answerer.Chunks = []string{"[Ventas Q3 · 00:05]"}
	prepared, _ = r2.service.PrepareMeeting(context.Background(), r2.account.ID, r2.ready.Meeting.ID, question("x"))
	var out sink
	out.fail = testsupport.ErrInjected
	if err := prepared.Run(context.Background(), &out); !errors.Is(err, testsupport.ErrInjected) {
		t.Fatalf("a failing citation sink = %v", err)
	}
}

func TestPendingTextAfterTheStreamIsFlushed(t *testing.T) {
	r := newRig(t)
	r.env.Answerer.Chunks = []string{"Sin cerrar [Ventas"}
	prepared, _ := r.service.PrepareMeeting(context.Background(), r.account.ID, r.ready.Meeting.ID, question("x"))
	var out sink
	if err := prepared.Run(context.Background(), &out); err != nil || out.text.String() != "Sin cerrar [Ventas" {
		t.Fatalf("text = %q err=%v", out.text.String(), err)
	}
}

func TestSuggestionsComeFromTheLatestMeetingsWithNotes(t *testing.T) {
	r := newRig(t)
	suggestions, err := r.service.Suggestions(context.Background(), r.account.ID)
	if err != nil || len(suggestions) != 1 || suggestions[0] != "¿Cuántas unidades?" {
		t.Fatalf("suggestions = %v err=%v", suggestions, err)
	}
	other := r.env.Account(t, "other@example.com")
	none, err := r.service.Suggestions(context.Background(), other.ID)
	if err != nil || none == nil || len(none) != 0 {
		t.Fatalf("none = %v err=%v", none, err)
	}
}

func TestSuggestionsAreLimitedToThreeMeetings(t *testing.T) {
	r := newRig(t)
	for range 3 {
		extra := r.env.Transcribed(t, r.account.ID, "Otra")
		if err := r.env.Meetings.SaveNotesSummary(context.Background(), extra.Meeting.ID, "x", []string{"¿Pregunta?"}, r.env.Now); err != nil {
			t.Fatal(err)
		}
		r.env.Now = r.env.Now.Add(60e9)
	}
	suggestions, _ := r.service.Suggestions(context.Background(), r.account.ID)
	if len(suggestions) != domain.AskSuggestionMeetings {
		t.Fatalf("suggestions = %v", suggestions)
	}
}

func TestDatabaseFailuresAreReported(t *testing.T) {
	for _, table := range []string{"scene", "transcript_segment", "speaker", "decision", "task"} {
		r := newRig(t)
		r.env.Break(t, table)
		if _, err := r.service.PrepareMeeting(context.Background(), r.account.ID, r.ready.Meeting.ID, question("x")); err == nil {
			t.Fatalf("meeting context must fail without %s", table)
		}
		if _, err := r.service.PrepareLibrary(context.Background(), r.account.ID, question("ventas")); err == nil && table != "transcript_segment" {
			t.Fatalf("library context must fail without %s", table)
		}
	}
	r := newRig(t)
	r.env.Break(t, "meeting")
	if _, err := r.service.Suggestions(context.Background(), r.account.ID); err == nil {
		t.Fatal("suggestions must fail")
	}
	if _, err := r.service.PrepareLibrary(context.Background(), r.account.ID, question("x")); err == nil {
		t.Fatal("library must fail")
	}
}

func TestCitationSceneFailureIsReported(t *testing.T) {
	r := newRig(t)
	r.env.Answerer.Chunks = []string{"[Ventas Q3 · 00:05]"}
	prepared, _ := r.service.PrepareMeeting(context.Background(), r.account.ID, r.ready.Meeting.ID, question("x"))
	r.env.Break(t, "scene")
	if err := prepared.Run(context.Background(), &sink{}); err == nil {
		t.Fatal("expected an error")
	}
}
