package postgres

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"framenotes/api/internal/domain"
)

func TestAccountsAndSessions(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	account := f.account(t, "Ana@Example.com")
	if _, err := f.accounts.Create(ctx, domain.AccountProfile{Name: "Otra", Email: "ana@example.COM"}, "hash"); !errors.Is(err, domain.ErrEmailTaken) {
		t.Fatalf("a repeated email in another case is taken: %v", err)
	}
	found, err := f.accounts.Find(ctx, account.ID)
	if err != nil || found.Email != "Ana@Example.com" {
		t.Fatalf("%+v %v", found, err)
	}
	credentials, err := f.accounts.FindCredentialsByEmail(ctx, "ANA@example.com")
	if err != nil || credentials.ID != account.ID || credentials.PasswordHash != "hash" {
		t.Fatalf("%+v %v", credentials, err)
	}
	if _, err := f.accounts.Find(ctx, 999); !errors.Is(err, domain.ErrAccountNotFound) {
		t.Fatal(err)
	}
	if _, err := f.accounts.FindCredentialsByEmail(ctx, "nadie@example.com"); !errors.Is(err, domain.ErrAccountNotFound) {
		t.Fatal(err)
	}

	token := []byte("token-hash")
	if err := f.sessions.Create(ctx, token, account.ID, time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if id, ok, err := f.sessions.Find(ctx, token); err != nil || !ok || id != account.ID {
		t.Fatalf("%d %v %v", id, ok, err)
	}
	if _, ok, _ := f.sessions.Find(ctx, []byte("other")); ok {
		t.Fatal("unknown session")
	}
	if err := f.sessions.Create(ctx, []byte("expired"), account.ID, time.Now().Add(-time.Minute)); err != nil {
		t.Fatal(err)
	}
	if _, ok, _ := f.sessions.Find(ctx, []byte("expired")); ok {
		t.Fatal("an expired session does not authenticate")
	}
	if err := f.sessions.Revoke(ctx, token); err != nil {
		t.Fatal(err)
	}
	if _, ok, _ := f.sessions.Find(ctx, token); ok {
		t.Fatal("a revoked session does not authenticate")
	}
}

func TestMeetingLifecycle(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	account, other := f.account(t, "a@example.com"), f.account(t, "b@example.com")
	meeting := f.meeting(t, account.ID, "Revisión", base)
	if meeting.Status != domain.MeetingStatusProcessing || meeting.Step != domain.StepPrepare || meeting.HasSpeech != nil || meeting.Waveform == nil && false {
		t.Fatalf("%+v", meeting)
	}
	if _, err := f.meetings.Find(ctx, other.ID, meeting.ID); !errors.Is(err, domain.ErrMeetingNotFound) {
		t.Fatal("another account does not see it")
	}
	if _, err := f.meetings.FindForUpdate(ctx, other.ID, meeting.ID); !errors.Is(err, domain.ErrMeetingNotFound) {
		t.Fatal("another account cannot lock it")
	}
	if _, err := f.meetings.Get(ctx, 999); !errors.Is(err, domain.ErrMeetingNotFound) {
		t.Fatal(err)
	}

	speech := true
	turns := []domain.SpeechTurn{{StartMs: 0, EndMs: 1000, Group: 1}}
	steps := []domain.Progress{
		{Next: domain.StepDiarize, Media: &domain.PreparedMedia{DurationMs: 61000, Width: 1280, Height: 720, Waveform: []float64{0.1, 0.9}}},
		{Next: domain.StepTranscribe, Turns: &turns, HasSpeech: &speech},
	}
	for _, progress := range steps {
		if err := f.meetings.Advance(ctx, meeting.ID, progress); err != nil {
			t.Fatal(err)
		}
	}
	got, err := f.meetings.Get(ctx, meeting.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Step != domain.StepTranscribe || got.DurationMs != 61000 || got.Width != 1280 || !reflect.DeepEqual(got.Waveform, []float64{0.1, 0.9}) ||
		!reflect.DeepEqual(got.SpeechTurns, turns) || got.HasSpeech == nil || !*got.HasSpeech {
		t.Fatalf("%+v", got)
	}

	if err := f.meetings.MarkFailed(ctx, meeting.ID, "No se pudo transcribir el audio."); err != nil {
		t.Fatal(err)
	}
	got, _ = f.meetings.Get(ctx, meeting.ID)
	if got.Status != domain.MeetingStatusFailed || got.Failure == "" || got.Step != domain.StepTranscribe {
		t.Fatalf("%+v", got)
	}
	if err := f.meetings.Resume(ctx, meeting.ID, domain.StepTranscribe); err != nil {
		t.Fatal(err)
	}
	got, _ = f.meetings.Get(ctx, meeting.ID)
	if got.Status != domain.MeetingStatusProcessing || got.Failure != "" {
		t.Fatalf("%+v", got)
	}
	processing, err := f.meetings.ListProcessing(ctx)
	if err != nil || len(processing) != 1 {
		t.Fatalf("%v %v", processing, err)
	}

	if err := f.meetings.Advance(ctx, meeting.ID, domain.Progress{}); err != nil {
		t.Fatal(err)
	}
	got, _ = f.meetings.Get(ctx, meeting.ID)
	if got.Status != domain.MeetingStatusReady || got.Step != "" {
		t.Fatalf("finishing leaves it ready without a stage: %+v", got)
	}

	if err := f.meetings.UpdateTitle(ctx, meeting.ID, "Nuevo título"); err != nil {
		t.Fatal(err)
	}
	generated := base.Add(time.Hour)
	if err := f.meetings.SaveNotesSummary(ctx, meeting.ID, "Resumen", []string{"¿Qué?"}, generated); err != nil {
		t.Fatal(err)
	}
	if err := f.meetings.MarkTranscriptEdited(ctx, meeting.ID, generated.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	if err := f.meetings.SetShareToken(ctx, meeting.ID, "tok"); err != nil {
		t.Fatal(err)
	}
	got, _ = f.meetings.Get(ctx, meeting.ID)
	if got.Title != "Nuevo título" || got.Summary == nil || *got.Summary != "Resumen" || !reflect.DeepEqual(got.SuggestedQuestions, []string{"¿Qué?"}) ||
		got.NotesGeneratedAt == nil || got.TranscriptEditedAt == nil || got.ShareToken != "tok" {
		t.Fatalf("%+v", got)
	}
	shared, err := f.meetings.FindByShareToken(ctx, "tok")
	if err != nil || shared.ID != meeting.ID {
		t.Fatalf("%v", err)
	}
	if err := f.meetings.SetShareToken(ctx, meeting.ID, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := f.meetings.FindByShareToken(ctx, "tok"); !errors.Is(err, domain.ErrShareInvalid) {
		t.Fatal("a deactivated token finds nothing")
	}

	for _, missing := range []error{
		f.meetings.UpdateTitle(ctx, 999, "x"), f.meetings.Advance(ctx, 999, domain.Progress{}), f.meetings.Resume(ctx, 999, domain.StepPrepare),
		f.meetings.MarkFailed(ctx, 999, "x"), f.meetings.SaveNotesSummary(ctx, 999, "x", nil, generated),
		f.meetings.MarkTranscriptEdited(ctx, 999, generated), f.meetings.SetShareToken(ctx, 999, "x"), f.meetings.Delete(ctx, 999),
	} {
		if !errors.Is(missing, domain.ErrMeetingNotFound) {
			t.Fatalf("expected not found, got %v", missing)
		}
	}
	if err := f.meetings.Delete(ctx, meeting.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := f.meetings.Get(ctx, meeting.ID); !errors.Is(err, domain.ErrMeetingNotFound) {
		t.Fatal("deleted")
	}
}

func TestMeetingListing(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	account, other := f.account(t, "a@example.com"), f.account(t, "b@example.com")
	var ids []int64
	for index := 0; index < 5; index++ {
		meeting := f.meeting(t, account.ID, "Reunión", base.Add(time.Duration(index)*time.Hour))
		ids = append(ids, meeting.ID)
	}
	f.meeting(t, other.ID, "Ajena", base)
	if err := f.meetings.Advance(ctx, ids[4], domain.Progress{}); err != nil {
		t.Fatal(err)
	}
	if err := f.meetings.SaveNotesSummary(ctx, ids[4], "r", nil, base); err != nil {
		t.Fatal(err)
	}

	page, err := f.meetings.List(ctx, account.ID, nil, 3)
	if err != nil || len(page) != 3 || page[0].ID != ids[4] || page[2].ID != ids[2] {
		t.Fatalf("%v %v", page, err)
	}
	next, err := f.meetings.List(ctx, account.ID, &domain.MeetingCursor{RecordedAt: page[2].RecordedAt, ID: page[2].ID}, 3)
	if err != nil || len(next) != 2 || next[0].ID != ids[1] || next[1].ID != ids[0] {
		t.Fatalf("%v %v", next, err)
	}
	byID, err := f.meetings.ListByIDs(ctx, account.ID, []int64{ids[0], ids[1]})
	if err != nil || len(byID) != 2 || byID[0].ID != ids[1] {
		t.Fatalf("%v %v", byID, err)
	}
	if foreign, _ := f.meetings.ListByIDs(ctx, other.ID, ids); len(foreign) != 0 {
		t.Fatal("only the owner's meetings")
	}
	ready, err := f.meetings.ListReady(ctx, account.ID, 10)
	if err != nil || len(ready) != 1 || ready[0].ID != ids[4] {
		t.Fatalf("%v %v", ready, err)
	}
	withNotes, err := f.meetings.ListWithNotes(ctx, account.ID, 10)
	if err != nil || len(withNotes) != 1 {
		t.Fatalf("%v %v", withNotes, err)
	}
}

func TestTranscriptSpeakersAndSegments(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	account, other := f.account(t, "a@example.com"), f.account(t, "b@example.com")
	meeting := f.meeting(t, account.ID, "Revisión", base)
	speakers, segments := f.transcript(t, meeting.ID)
	if len(speakers) != 2 || speakers[0].Number != 1 || speakers[0].SegmentCount != 2 || speakers[1].SegmentCount != 1 {
		t.Fatalf("%+v", speakers)
	}
	if len(segments) != 3 || segments[0].Text != "Hola soy Lucía." || segments[0].StartMs != 0 || segments[0].EndMs != 1500 || segments[0].Words[2].Text != "Lucía." || segments[2].SpeakerID != speakers[0].ID {
		t.Fatalf("%+v", segments)
	}

	if _, err := f.speakers.Find(ctx, other.ID, meeting.ID, speakers[0].ID); !errors.Is(err, domain.ErrSpeakerNotFound) {
		t.Fatal("another account does not see the speaker")
	}
	if _, err := f.segments.Find(ctx, other.ID, meeting.ID, segments[0].ID); !errors.Is(err, domain.ErrSegmentNotFound) {
		t.Fatal("another account does not see the segment")
	}
	if _, err := f.segments.Find(ctx, account.ID, meeting.ID+1, segments[0].ID); !errors.Is(err, domain.ErrSegmentNotFound) {
		t.Fatal("the segment must belong to the meeting in the path")
	}
	found, err := f.speakers.Find(ctx, account.ID, meeting.ID, speakers[1].ID)
	if err != nil || found.Number != 2 {
		t.Fatalf("%+v %v", found, err)
	}
	created, err := f.speakers.Create(ctx, meeting.ID, 3)
	if err != nil || created.Number != 3 || created.SegmentCount != 0 {
		t.Fatalf("%+v %v", created, err)
	}
	if err := f.speakers.Rename(ctx, created.ID, "Pedro"); err != nil {
		t.Fatal(err)
	}
	if err := f.speakers.Rename(ctx, 999, "x"); !errors.Is(err, domain.ErrSpeakerNotFound) {
		t.Fatal(err)
	}
	all, err := f.speakers.ListByMeetings(ctx, []int64{meeting.ID})
	if err != nil || len(all) != 3 || all[2].Name != "Pedro" {
		t.Fatalf("%+v %v", all, err)
	}

	edited := segments[1]
	edited.Text, edited.Words = "Yo soy Martín Ríos.", []domain.Word{word("Yo", 2000, 2300), word("soy", 2300, 2600), word("Martín", 2600, 2900), word("Ríos.", 2900, 3200)}
	editedAt := base.Add(time.Hour)
	if err := f.segments.Update(ctx, edited, editedAt); err != nil {
		t.Fatal(err)
	}
	if err := f.segments.Update(ctx, domain.Segment{ID: 999}, editedAt); !errors.Is(err, domain.ErrSegmentNotFound) {
		t.Fatal(err)
	}
	if err := f.segments.Reassign(ctx, segments[1].ID, speakers[0].ID); err != nil {
		t.Fatal(err)
	}
	if err := f.segments.Reassign(ctx, 999, speakers[0].ID); !errors.Is(err, domain.ErrSegmentNotFound) {
		t.Fatal(err)
	}
	segments, _ = f.segments.ListByMeeting(ctx, meeting.ID)
	if segments[1].Text != "Yo soy Martín Ríos." || segments[1].EditedAt == nil || segments[1].SpeakerID != speakers[0].ID || len(segments[1].Words) != 4 {
		t.Fatalf("%+v", segments[1])
	}

	around, err := f.segments.ListWithNeighbors(ctx, []int64{segments[0].ID})
	if err != nil || len(around) != 2 || around[1].ID != segments[1].ID {
		t.Fatalf("a first segment brings itself and the next: %+v %v", around, err)
	}
	around, _ = f.segments.ListWithNeighbors(ctx, []int64{segments[1].ID})
	if len(around) != 3 {
		t.Fatalf("a middle segment brings three: %d", len(around))
	}

	if err := f.segments.ReplaceTranscript(ctx, meeting.ID, nil); err != nil {
		t.Fatal(err)
	}
	if left, _ := f.segments.ListByMeeting(ctx, meeting.ID); len(left) != 0 {
		t.Fatal("replacing with nothing clears the transcript")
	}
}

func TestScenes(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	account, other := f.account(t, "a@example.com"), f.account(t, "b@example.com")
	meeting := f.meeting(t, account.ID, "Revisión", base)
	scenes, err := f.scenes.ReplaceScenes(ctx, meeting.ID, []domain.SceneDraft{{StartMs: 0, FrameMs: 500}, {StartMs: 15000, FrameMs: 15500, Score: 0.2}})
	if err != nil || len(scenes) != 2 || scenes[1].ChangeScore != 0.2 || scenes[0].Description != nil {
		t.Fatalf("%+v %v", scenes, err)
	}
	if err := f.scenes.SaveDescriptions(ctx, []domain.SceneDescription{{SceneID: scenes[1].ID, Description: "Diapositiva", VisibleText: "Ventas Q3: 1.240 unidades"}}, base); err != nil {
		t.Fatal(err)
	}
	if err := f.scenes.SaveDescriptions(ctx, []domain.SceneDescription{{SceneID: 999}}, base); !errors.Is(err, domain.ErrSceneNotFound) {
		t.Fatal(err)
	}
	listed, _ := f.scenes.ListByMeeting(ctx, meeting.ID)
	if listed[1].Description == nil || *listed[1].VisibleText != "Ventas Q3: 1.240 unidades" || listed[1].DescribedAt == nil || listed[0].DescribedAt != nil {
		t.Fatalf("%+v", listed)
	}
	byID, err := f.scenes.ListByIDs(ctx, []int64{scenes[1].ID})
	if err != nil || len(byID) != 1 {
		t.Fatal(err)
	}
	if _, err := f.scenes.Find(ctx, other.ID, meeting.ID, scenes[0].ID); !errors.Is(err, domain.ErrSceneNotFound) {
		t.Fatal("another account does not see the scene")
	}
	if found, err := f.scenes.Find(ctx, account.ID, meeting.ID, scenes[0].ID); err != nil || found.FrameMs != 500 {
		t.Fatalf("%+v %v", found, err)
	}
	again, err := f.scenes.ReplaceScenes(ctx, meeting.ID, nil)
	if err != nil || len(again) != 0 {
		t.Fatal("replacing clears")
	}
}

func TestNotesTasksAndFollowUps(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	account, other := f.account(t, "a@example.com"), f.account(t, "b@example.com")
	first := f.meeting(t, account.ID, "Primera", base)
	second := f.meeting(t, account.ID, "Segunda", base.Add(24*time.Hour))
	speakers, segments := f.transcript(t, first.ID)
	_, secondSegments := f.transcript(t, second.ID)
	scenes, _ := f.scenes.ReplaceScenes(ctx, first.ID, []domain.SceneDraft{{StartMs: 0, FrameMs: 500}})

	due := time.Date(2026, 12, 11, 0, 0, 0, 0, time.UTC)
	notes := domain.Notes{
		Chapters:  []domain.Chapter{{Position: 1, Title: "Inicio", Summary: "Se presentan.", SegmentID: segments[0].ID}, {Position: 2, Title: "Ventas", Summary: "Cifras.", SegmentID: segments[2].ID, SceneID: &scenes[0].ID}},
		Decisions: []domain.Decision{{Text: "Mover a enero.", SegmentID: &segments[1].ID}, {Text: "Solo pantalla.", SceneID: &scenes[0].ID}},
		Tasks: []domain.Task{
			{Text: "Preparar el calendario.", OwnerSpeakerID: &speakers[1].ID, DueOn: &due, DueText: "el viernes", SegmentID: &segments[1].ID},
			{Text: "Enviar el informe.", OwnerName: "Pedro"},
		},
		Suggestions: []domain.SpeakerSuggestion{{SpeakerID: speakers[0].ID, SegmentID: segments[0].ID, Name: "Lucía", Status: domain.SuggestionStatusPending}},
	}
	if err := f.notes.ReplaceNotes(ctx, first.ID, notes); err != nil {
		t.Fatal(err)
	}
	chapters, err := f.notes.ListChapters(ctx, first.ID)
	if err != nil || len(chapters) != 2 || chapters[1].StartMs != 4000 || chapters[1].SceneID == nil {
		t.Fatalf("%+v %v", chapters, err)
	}
	decisions, err := f.notes.ListDecisions(ctx, first.ID)
	if err != nil || len(decisions) != 2 || decisions[0].Text != "Solo pantalla." || decisions[1].AtMs != 2000 {
		t.Fatalf("%+v %v", decisions, err)
	}
	if byMeetings, _ := f.notes.ListDecisionsByMeetings(ctx, []int64{first.ID, second.ID}); len(byMeetings) != 2 {
		t.Fatal("decisions by meetings")
	}
	tasks, err := f.tasks.ListByMeeting(ctx, first.ID)
	if err != nil || len(tasks) != 2 {
		t.Fatalf("%+v %v", tasks, err)
	}
	if tasks[0].OwnerName != "Pedro" || tasks[0].AtMs != 0 || tasks[1].AtMs != 2000 || tasks[1].DueOn == nil || tasks[1].DueText != "el viernes" || *tasks[1].OwnerSpeakerID != speakers[1].ID {
		t.Fatalf("%+v", tasks)
	}
	suggestions, err := f.speakers.ListSuggestions(ctx, first.ID)
	if err != nil || len(suggestions) != 1 || suggestions[0].Name != "Lucía" || suggestions[0].AtMs != 0 {
		t.Fatalf("%+v %v", suggestions, err)
	}
	if _, err := f.speakers.FindSuggestion(ctx, other.ID, first.ID, speakers[0].ID, suggestions[0].ID); !errors.Is(err, domain.ErrSuggestionNotFound) {
		t.Fatal("another account does not see the suggestion")
	}
	if _, err := f.speakers.FindSuggestion(ctx, account.ID, first.ID, speakers[1].ID, suggestions[0].ID); !errors.Is(err, domain.ErrSuggestionNotFound) {
		t.Fatal("the suggestion must belong to the speaker in the path")
	}
	if found, err := f.speakers.FindSuggestion(ctx, account.ID, first.ID, speakers[0].ID, suggestions[0].ID); err != nil || found.ID != suggestions[0].ID {
		t.Fatal(err)
	}
	if err := f.speakers.DismissPending(ctx, speakers[0].ID); err != nil {
		t.Fatal(err)
	}
	dismissed, err := f.speakers.DismissedNames(ctx, first.ID)
	if err != nil || !reflect.DeepEqual(dismissed, map[int64][]string{speakers[0].ID: {"lucia"}}) {
		t.Fatalf("%v %v", dismissed, err)
	}
	if err := f.speakers.SetSuggestionStatus(ctx, suggestions[0].ID, domain.SuggestionStatusDismissed); err != nil {
		t.Fatal(err)
	}

	task, err := f.tasks.Find(ctx, account.ID, tasks[1].ID)
	if err != nil || task.Text != "Preparar el calendario." {
		t.Fatalf("%+v %v", task, err)
	}
	if _, err := f.tasks.Find(ctx, other.ID, tasks[1].ID); !errors.Is(err, domain.ErrTaskNotFound) {
		t.Fatal("another account does not see the task")
	}
	doneAt := base.Add(48 * time.Hour)
	if err := f.tasks.SetDone(ctx, tasks[0].ID, &doneAt); err != nil {
		t.Fatal(err)
	}
	if err := f.tasks.SetDone(ctx, 999, nil); !errors.Is(err, domain.ErrTaskNotFound) {
		t.Fatal(err)
	}
	open, err := f.tasks.ListOpenBefore(ctx, account.ID, second.RecordedAt, second.ID, 10)
	if err != nil || len(open) != 1 || open[0].ID != tasks[1].ID {
		t.Fatalf("%+v %v", open, err)
	}
	if none, _ := f.tasks.ListOpenBefore(ctx, account.ID, base, first.ID, 10); len(none) != 0 {
		t.Fatal("nothing before the first meeting")
	}
	if all, _ := f.tasks.ListByAccount(ctx, account.ID); len(all) != 2 {
		t.Fatal("tasks by account")
	}
	if foreign, _ := f.tasks.ListByAccount(ctx, other.ID); len(foreign) != 0 {
		t.Fatal("tasks by account are private")
	}
	if byMeetings, _ := f.tasks.ListByMeetings(ctx, []int64{first.ID}); len(byMeetings) != 2 {
		t.Fatal("tasks by meetings")
	}

	followUps := []domain.FollowUp{{TaskID: tasks[1].ID, SegmentID: secondSegments[0].ID, Status: domain.FollowUpStatusProgressed, Quote: "ya casi"}}
	if err := f.followUp.ReplaceForMeeting(ctx, second.ID, followUps); err != nil {
		t.Fatal(err)
	}
	if err := f.followUp.ReplaceForMeeting(ctx, second.ID, followUps); err != nil {
		t.Fatalf("replacing is idempotent: %v", err)
	}
	listed, err := f.followUp.ListByTasks(ctx, []int64{tasks[1].ID})
	if err != nil || len(listed) != 1 || listed[0].Quote != "ya casi" || listed[0].AtMs != 0 || listed[0].MeetingID != second.ID {
		t.Fatalf("%+v %v", listed, err)
	}

	if err := f.notes.ReplaceNotes(ctx, first.ID, domain.Notes{}); err != nil {
		t.Fatal(err)
	}
	if left, _ := f.tasks.ListByMeeting(ctx, first.ID); len(left) != 1 || left[0].ID != tasks[0].ID {
		t.Fatal("regenerating replaces the open tasks and keeps the done ones")
	}
	if left, _ := f.followUp.ListByTasks(ctx, []int64{tasks[1].ID}); len(left) != 0 {
		t.Fatal("follow-ups of a replaced task go with it")
	}
	if kept, _ := f.speakers.DismissedNames(ctx, first.ID); len(kept) != 1 {
		t.Fatal("dismissed suggestions survive a regeneration")
	}
}

func TestClips(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	account, other := f.account(t, "a@example.com"), f.account(t, "b@example.com")
	meeting := f.meeting(t, account.ID, "Revisión", base)
	clip, err := f.clips.Create(ctx, domain.ClipDraft{MeetingID: meeting.ID, Title: "Calendario", StartMs: 1000, EndMs: 9000})
	if err != nil || clip.Status != domain.ClipStatusProcessing || clip.ShareToken != "" {
		t.Fatalf("%+v %v", clip, err)
	}
	if _, err := f.clips.Find(ctx, other.ID, meeting.ID, clip.ID); !errors.Is(err, domain.ErrClipNotFound) {
		t.Fatal("another account does not see the clip")
	}
	if _, err := f.clips.Find(ctx, account.ID, meeting.ID+1, clip.ID); !errors.Is(err, domain.ErrClipNotFound) {
		t.Fatal("the clip must belong to the meeting in the path")
	}
	if found, err := f.clips.Find(ctx, account.ID, meeting.ID, clip.ID); err != nil || found.Title != "Calendario" {
		t.Fatal(err)
	}
	if _, err := f.clips.Get(ctx, 999); !errors.Is(err, domain.ErrClipNotFound) {
		t.Fatal(err)
	}
	processing, _ := f.clips.ListProcessing(ctx)
	if len(processing) != 1 {
		t.Fatal("processing clips")
	}
	if err := f.clips.MarkFailed(ctx, clip.ID, "falló"); err != nil {
		t.Fatal(err)
	}
	if err := f.clips.MarkReady(ctx, clip.ID, base); err != nil {
		t.Fatal(err)
	}
	got, _ := f.clips.Get(ctx, clip.ID)
	if got.Status != domain.ClipStatusReady || got.Failure != "" || got.ReadyAt == nil {
		t.Fatalf("%+v", got)
	}
	if err := f.clips.SetShareToken(ctx, clip.ID, "clip-token"); err != nil {
		t.Fatal(err)
	}
	if shared, err := f.clips.FindByShareToken(ctx, "clip-token"); err != nil || shared.ID != clip.ID {
		t.Fatal(err)
	}
	if err := f.clips.SetShareToken(ctx, clip.ID, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := f.clips.FindByShareToken(ctx, "clip-token"); !errors.Is(err, domain.ErrShareInvalid) {
		t.Fatal("a deactivated token finds nothing")
	}
	if list, _ := f.clips.ListByMeeting(ctx, meeting.ID); len(list) != 1 {
		t.Fatal("list clips")
	}
	for _, missing := range []error{f.clips.MarkReady(ctx, 999, base), f.clips.MarkFailed(ctx, 999, "x"), f.clips.SetShareToken(ctx, 999, "x"), f.clips.Delete(ctx, 999)} {
		if !errors.Is(missing, domain.ErrClipNotFound) {
			t.Fatalf("expected not found, got %v", missing)
		}
	}
	if err := f.clips.Delete(ctx, clip.ID); err != nil {
		t.Fatal(err)
	}
}

func TestSearch(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	account, other := f.account(t, "a@example.com"), f.account(t, "b@example.com")
	first := f.meeting(t, account.ID, "Primera", base)
	second := f.meeting(t, account.ID, "Segunda", base.Add(time.Hour))
	foreign := f.meeting(t, other.ID, "Ajena", base)
	f.transcript(t, first.ID)
	f.transcript(t, second.ID)
	f.transcript(t, foreign.ID)
	scenes, _ := f.scenes.ReplaceScenes(ctx, first.ID, []domain.SceneDraft{{StartMs: 0, FrameMs: 500}, {StartMs: 15000, FrameMs: 15500}})
	f.scenes.SaveDescriptions(ctx, []domain.SceneDescription{
		{SceneID: scenes[0].ID, Description: "Portada", VisibleText: "Resumen"},
		{SceneID: scenes[1].ID, Description: "Diapositiva de ventas", VisibleText: "Ventas Q3: 1.240 unidades 100% real_"},
	}, base)

	rows, err := f.search.Search(ctx, account.ID, "CAMPANA", 0, 10)
	if err != nil || len(rows) != 2 || rows[0].Meeting.ID != second.ID || rows[0].Kind != domain.SearchKindSpeech || rows[0].AtMs != 4000 || rows[0].Text != "Las ventas de campaña" {
		t.Fatalf("a search without accents finds the accent, newest meeting first: %+v %v", rows, err)
	}
	rows, _ = f.search.Search(ctx, account.ID, "1.240 unidades", 0, 10)
	if len(rows) != 1 || rows[0].Kind != domain.SearchKindScreen || rows[0].SceneID != scenes[1].ID || rows[0].AtMs != 15000 {
		t.Fatalf("a search finds on-screen text: %+v", rows)
	}
	for _, query := range []string{"100%", "real_", `\`} {
		wanted := 0
		if query != `\` {
			wanted = 1
		}
		if rows, _ := f.search.Search(ctx, account.ID, query, 0, 10); len(rows) != wanted {
			t.Errorf("%q: LIKE wildcards are literal, expected %d got %d", query, wanted, len(rows))
		}
	}
	if rows, _ := f.search.Search(ctx, account.ID, "ventas", 0, 10); len(rows) != 3 {
		t.Fatalf("ventas appears once per meeting in speech and once in a scene: %d", len(rows))
	}
	if page, _ := f.search.Search(ctx, account.ID, "ventas", 2, 10); len(page) != 1 {
		t.Fatal("offset skips")
	}
	if page, _ := f.search.Search(ctx, account.ID, "ventas", 0, 2); len(page) != 2 {
		t.Fatal("limit caps")
	}
	if none, _ := f.search.Search(ctx, other.ID, "Q3", 0, 10); len(none) != 0 {
		t.Fatal("another account finds nothing of the first")
	}

	f.meetings.Advance(ctx, first.ID, domain.Progress{})
	f.meetings.Advance(ctx, second.ID, domain.Progress{})
	hits, err := f.search.Passages(ctx, account.ID, "¿Cuándo hablamos de la campaña o de Martín?", 30)
	if err != nil || len(hits) < 4 {
		t.Fatalf("passages join the words of the question with OR: %+v %v", hits, err)
	}
	screen, _ := f.search.Passages(ctx, account.ID, "diapositiva", 30)
	if len(screen) != 1 || screen[0].SceneID != scenes[1].ID || screen[0].SegmentID != 0 {
		t.Fatalf("%+v", screen)
	}
	if capped, _ := f.search.Passages(ctx, account.ID, "campaña martín", 2); len(capped) != 2 {
		t.Fatal("limit caps passages")
	}
	if none, _ := f.search.Passages(ctx, account.ID, "de la", 30); len(none) != 0 {
		t.Fatal("a question made only of stop words finds nothing")
	}
	if foreignHits, _ := f.search.Passages(ctx, other.ID, "campaña", 30); len(foreignHits) != 0 {
		t.Fatal("meetings that are not ready are not searched")
	}
}

func TestCascadeDeleteRemovesEverything(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	account := f.account(t, "a@example.com")
	meeting := f.meeting(t, account.ID, "Revisión", base)
	speakers, segments := f.transcript(t, meeting.ID)
	f.notes.ReplaceNotes(ctx, meeting.ID, domain.Notes{
		Chapters:    []domain.Chapter{{Position: 1, Title: "t", Summary: "s", SegmentID: segments[0].ID}},
		Suggestions: []domain.SpeakerSuggestion{{SpeakerID: speakers[0].ID, SegmentID: segments[0].ID, Name: "Lucía", Status: domain.SuggestionStatusPending}},
	})
	f.clips.Create(ctx, domain.ClipDraft{MeetingID: meeting.ID, Title: "c", StartMs: 0, EndMs: 5000})
	if err := f.meetings.Delete(ctx, meeting.ID); err != nil {
		t.Fatal(err)
	}
	for _, table := range []string{"speaker", "transcript_segment", "chapter", "speaker_suggestion", "clip"} {
		var count int
		if err := f.db.Conn(ctx).QueryRow(ctx, "SELECT count(*) FROM "+table).Scan(&count); err != nil || count != 0 {
			t.Errorf("%s keeps %d rows", table, count)
		}
	}
}

func TestTransactionsRollBackTogether(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	account := f.account(t, "a@example.com")
	meeting := f.meeting(t, account.ID, "Revisión", base)
	failure := errors.New("boom")
	err := f.db.InTx(ctx, func(ctx context.Context) error {
		if err := f.meetings.UpdateTitle(ctx, meeting.ID, "Cambiado"); err != nil {
			return err
		}
		return failure
	})
	if !errors.Is(err, failure) {
		t.Fatal(err)
	}
	if got, _ := f.meetings.Get(ctx, meeting.ID); got.Title != "Revisión" {
		t.Fatal("rolled back")
	}
}
