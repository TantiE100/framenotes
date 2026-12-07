package processing_test

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"

	"framenotes/api/internal/application/processing"
	"framenotes/api/internal/domain"
	"framenotes/api/internal/domain/ports"
	"framenotes/api/internal/testsupport"
)

type rig struct {
	env     *testsupport.Env
	service *processing.Service
	account domain.Account
}

func newRig(t *testing.T) rig {
	t.Helper()
	env := testsupport.NewEnv(t)
	service := processing.NewService(processing.Dependencies{
		Meetings: env.Meetings, Speakers: env.Speakers, Segments: env.Segments, Scenes: env.Scenes, Notes: env.Notes, Tasks: env.Tasks,
		FollowUps: env.FollowUps, Clips: env.Clips, Store: env.Store, Processor: env.Processor, Diarizer: env.Diarizer,
		Transcriber: env.Transcriber, Describer: env.Describer, Writer: env.Writer, Finder: env.Finder, Queue: env.Queue, Tx: env.DB, Now: env.Clock,
	})
	return rig{env: env, service: service, account: env.Account(t, "ana@example.com")}
}

func (r rig) handler(kind domain.JobKind) func(context.Context, int64) error {
	switch kind {
	case domain.JobKindRenderClip:
		return func(ctx context.Context, id int64) error { return r.service.RenderClip(ctx, id) }
	}
	return r.service.Handler(domain.Step(kind))
}

func (r rig) drain(t *testing.T) []domain.JobKind {
	t.Helper()
	var ran []domain.JobKind
	for range 20 {
		jobs := r.env.Queue.Take()
		if len(jobs) == 0 {
			return ran
		}
		for _, job := range jobs {
			ran = append(ran, job.Kind)
			if err := r.handler(job.Kind)(context.Background(), job.ID); err != nil {
				t.Fatalf("%s: %v", job.Kind, err)
			}
		}
	}
	t.Fatal("the pipeline did not settle")
	return ran
}

func (r rig) twoVoices() {
	r.env.Diarizer.Turns = []domain.SpeechTurn{{StartMs: 0, EndMs: 5000, Group: 0}, {StartMs: 10000, EndMs: 15000, Group: 1}}
	r.env.Transcriber.Words = append(testsupport.Words("Hola", "soy", "Lucía."), testsupport.WordsFrom(10000, "Hola", "Lucía,", "yo", "soy", "Martín.")...)
	r.env.Processor.Scores = []domain.SceneScore{{AtMs: 20000, Score: 0.4}}
	r.env.Writer.Build = func(input domain.NotesInput) domain.NotesDraft {
		first, second := input.Digest.Segments[0], input.Digest.Segments[1]
		return domain.NotesDraft{
			Summary:     "Lucía y Martín se presentan.",
			Chapters:    []domain.ChapterDraft{{Title: "Presentaciones", Summary: "Se presentan.", SegmentID: first.ID}},
			Decisions:   []domain.DecisionDraft{{Text: "Seguir adelante.", SegmentID: &second.ID}},
			Tasks:       []domain.TaskDraft{{Text: "Enviar el informe.", OwnerSpeakerID: &first.SpeakerID, DueOn: "2026-12-15", DueText: "el lunes", SegmentID: &second.ID}},
			Suggestions: []domain.SuggestionDraft{{SpeakerID: first.SpeakerID, Name: "Lucía", SegmentID: first.ID}},
			Questions:   []string{"¿Quién se presentó?"},
		}
	}
}

func TestFullPipelineLeavesTheMeetingReady(t *testing.T) {
	r := newRig(t)
	r.twoVoices()
	meeting := r.env.Uploaded(t, r.account.ID, "Reunión", true, true)
	r.env.Queue.Enqueue(context.Background(), domain.StepJob(domain.StepPrepare, meeting.ID))
	ran := r.drain(t)
	want := []domain.JobKind{domain.JobKindPrepare, domain.JobKindDiarize, domain.JobKindTranscribe, domain.JobKindDetectScenes, domain.JobKindDescribeScenes, domain.JobKindWriteNotes, domain.JobKindFollowUp}
	if len(ran) != len(want) {
		t.Fatalf("steps = %v, want %v", ran, want)
	}
	for index := range want {
		if ran[index] != want[index] {
			t.Fatalf("steps = %v, want %v", ran, want)
		}
	}
	got := r.env.Reload(t, meeting.ID)
	if got.Status != domain.MeetingStatusReady || got.Summary == nil || len(got.SuggestedQuestions) != 1 || got.NotesGeneratedAt == nil {
		t.Fatalf("meeting = %+v", got)
	}
	segments, _ := r.env.Segments.ListByMeeting(context.Background(), meeting.ID)
	scenes, _ := r.env.Scenes.ListByMeeting(context.Background(), meeting.ID)
	if len(segments) != 2 || len(scenes) != 2 || !scenes[0].Described() {
		t.Fatalf("segments = %d, scenes = %+v", len(segments), scenes)
	}
	if _, err := os.Stat(r.env.Store.AudioPath(meeting.ID)); !os.IsNotExist(err) {
		t.Fatalf("analysis audio must be deleted when the meeting is ready: %v", err)
	}
	if _, err := r.env.Store.SourcePath(context.Background(), meeting.ID); !errors.Is(err, domain.ErrMediaMissing) {
		t.Fatalf("the source must be deleted after prepare: %v", err)
	}
	if _, err := os.Stat(r.env.Store.ScenePath(meeting.ID, scenes[0].ID)); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(r.env.Store.PosterPath(meeting.ID)); err != nil {
		t.Fatal(err)
	}
}

func TestMeetingWithoutAudioSkipsSpeechSteps(t *testing.T) {
	r := newRig(t)
	r.env.Processor.Info = domain.MediaInfo{Container: "mov", DurationMs: 60000, HasVideo: true, Width: 1280, Height: 720}
	meeting := r.env.Uploaded(t, r.account.ID, "Mudo", true, false)
	r.env.Queue.Enqueue(context.Background(), domain.StepJob(domain.StepPrepare, meeting.ID))
	ran := r.drain(t)
	if len(ran) != 3 || ran[1] != domain.JobKindDetectScenes || ran[2] != domain.JobKindDescribeScenes {
		t.Fatalf("steps = %v", ran)
	}
	got := r.env.Reload(t, meeting.ID)
	if got.Status != domain.MeetingStatusReady || got.HasSpeech == nil || *got.HasSpeech {
		t.Fatalf("meeting = %+v", got)
	}
	for _, call := range r.env.Processor.Calls {
		if call == "ExtractAudio" || call == "Waveform" {
			t.Fatalf("a recording without audio must not call %s", call)
		}
	}
}

func TestAudioOnlyMeetingSkipsScenes(t *testing.T) {
	r := newRig(t)
	r.twoVoices()
	r.env.Processor.Info = domain.MediaInfo{Container: "mp3", DurationMs: 60000, HasAudio: true}
	meeting := r.env.Uploaded(t, r.account.ID, "Audio", false, true)
	r.env.Queue.Enqueue(context.Background(), domain.StepJob(domain.StepPrepare, meeting.ID))
	ran := r.drain(t)
	for _, kind := range ran {
		if kind == domain.JobKindDetectScenes || kind == domain.JobKindDescribeScenes {
			t.Fatalf("audio-only meeting ran %v", ran)
		}
	}
	for _, call := range r.env.Processor.Calls {
		if call == "Poster" {
			t.Fatal("audio-only meeting has no poster")
		}
	}
	if got := r.env.Reload(t, meeting.ID); got.Status != domain.MeetingStatusReady {
		t.Fatalf("meeting = %+v", got)
	}
}

func TestSilentMeetingSkipsTranscriptionAndNotes(t *testing.T) {
	r := newRig(t)
	r.env.Diarizer.Turns = nil
	meeting := r.env.Uploaded(t, r.account.ID, "Silencio", true, true)
	r.env.Queue.Enqueue(context.Background(), domain.StepJob(domain.StepPrepare, meeting.ID))
	ran := r.drain(t)
	for _, kind := range ran {
		if kind == domain.JobKindTranscribe || kind == domain.JobKindWriteNotes || kind == domain.JobKindFollowUp {
			t.Fatalf("silent meeting ran %v", ran)
		}
	}
	got := r.env.Reload(t, meeting.ID)
	if got.Status != domain.MeetingStatusReady || got.HasSpeech == nil || *got.HasSpeech {
		t.Fatalf("meeting = %+v", got)
	}
}

func TestTranscriptWithoutWordsEndsAsSilent(t *testing.T) {
	r := newRig(t)
	r.env.Diarizer.Turns = []domain.SpeechTurn{{StartMs: 0, EndMs: 5000}}
	r.env.Transcriber.Words = nil
	meeting := r.env.Uploaded(t, r.account.ID, "Sin palabras", false, true)
	r.env.Processor.Info = domain.MediaInfo{Container: "mp3", DurationMs: 60000, HasAudio: true}
	r.env.Queue.Enqueue(context.Background(), domain.StepJob(domain.StepPrepare, meeting.ID))
	r.drain(t)
	got := r.env.Reload(t, meeting.ID)
	if got.Status != domain.MeetingStatusReady || got.HasSpeech == nil || *got.HasSpeech {
		t.Fatalf("meeting = %+v", got)
	}
}

func TestFailuresMarkTheMeetingWithTheStageMessage(t *testing.T) {
	cases := []struct {
		name    string
		arrange func(r rig)
		stage   domain.Stage
		message string
	}{
		{"probe", func(r rig) { r.env.Processor.Failures["Probe"] = testsupport.ErrInjected }, domain.StagePrepare, domain.ErrProcessingUnreadable.Message},
		{"normalize", func(r rig) { r.env.Processor.Failures["Normalize"] = testsupport.ErrInjected }, domain.StagePrepare, domain.ErrProcessingNormalize.Message},
		{"poster", func(r rig) { r.env.Processor.Failures["Poster"] = testsupport.ErrInjected }, domain.StagePrepare, domain.ErrProcessingNormalize.Message},
		{"waveform", func(r rig) { r.env.Processor.Failures["Waveform"] = testsupport.ErrInjected }, domain.StagePrepare, domain.ErrProcessingNormalize.Message},
		{"audio", func(r rig) { r.env.Processor.Failures["ExtractAudio"] = testsupport.ErrInjected }, domain.StagePrepare, domain.ErrProcessingNormalize.Message},
		{"peaks", func(r rig) { r.env.Processor.Peaks = []float64{1} }, domain.StagePrepare, domain.ErrProcessingNormalize.Message},
		{"duration", func(r rig) { r.env.Processor.Prepared.DurationMs = 0 }, domain.StagePrepare, domain.ErrProcessingUnreadable.Message},
		{"diarize", func(r rig) { r.env.Diarizer.Err = testsupport.ErrInjected }, domain.StageDiarize, domain.ErrProcessingDiarize.Message},
		{"transcribe", func(r rig) { r.env.Transcriber.Err = testsupport.ErrInjected }, domain.StageTranscribe, domain.ErrProcessingTranscribe.Message},
		{"scores", func(r rig) { r.env.Processor.Failures["SceneScores"] = testsupport.ErrInjected }, domain.StageScenes, domain.ErrProcessingScenes.Message},
		{"frame", func(r rig) { r.env.Processor.Failures["Frame"] = testsupport.ErrInjected }, domain.StageScenes, domain.ErrProcessingScenes.Message},
		{"describe refused", func(r rig) { r.env.Describer.Err = ports.ErrAIRefused }, domain.StageScenes, domain.ErrAIRefused.Message},
		{"describe down", func(r rig) { r.env.Describer.Err = ports.ErrAIUnavailable }, domain.StageScenes, domain.ErrAIUnavailable.Message},
		{"describe invalid", func(r rig) { r.env.Describer.Err = ports.ErrAIInvalid }, domain.StageScenes, domain.ErrAIInvalidResponse.Message},
		{"describe other", func(r rig) { r.env.Describer.Err = testsupport.ErrInjected }, domain.StageScenes, domain.ErrAIUnavailable.Message},
		{"notes down", func(r rig) { r.env.Writer.Err = ports.ErrAIUnavailable }, domain.StageNotes, domain.ErrAIUnavailable.Message},
		{"notes invalid", func(r rig) {
			r.env.Writer.Build = func(domain.NotesInput) domain.NotesDraft { return domain.NotesDraft{} }
		}, domain.StageNotes, domain.ErrAIInvalidResponse.Message},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig(t)
			r.twoVoices()
			tc.arrange(r)
			meeting := r.env.Uploaded(t, r.account.ID, "Falla", true, true)
			r.env.Queue.Enqueue(context.Background(), domain.StepJob(domain.StepPrepare, meeting.ID))
			r.drain(t)
			got := r.env.Reload(t, meeting.ID)
			if got.Status != domain.MeetingStatusFailed || got.Failure != tc.message || got.FailedStage() != tc.stage {
				t.Fatalf("meeting = %+v, want failed in %s with %q", got, tc.stage, tc.message)
			}
		})
	}
}

func TestFailedNotesKeepTranscriptAndScenes(t *testing.T) {
	r := newRig(t)
	r.twoVoices()
	r.env.Writer.Err = ports.ErrAIUnavailable
	meeting := r.env.Uploaded(t, r.account.ID, "Falla", true, true)
	r.env.Queue.Enqueue(context.Background(), domain.StepJob(domain.StepPrepare, meeting.ID))
	r.drain(t)
	segments, _ := r.env.Segments.ListByMeeting(context.Background(), meeting.ID)
	scenes, _ := r.env.Scenes.ListByMeeting(context.Background(), meeting.ID)
	if len(segments) == 0 || len(scenes) == 0 || !scenes[0].Described() {
		t.Fatalf("segments = %d, scenes = %+v", len(segments), scenes)
	}
	r.env.Writer.Err = nil
	if err := r.env.Meetings.Resume(context.Background(), meeting.ID, domain.StepWriteNotes); err != nil {
		t.Fatal(err)
	}
	r.env.Queue.Enqueue(context.Background(), domain.StepJob(domain.StepWriteNotes, meeting.ID))
	r.drain(t)
	if got := r.env.Reload(t, meeting.ID); got.Status != domain.MeetingStatusReady {
		t.Fatalf("meeting = %+v", got)
	}
}

func TestDescribeResumesOnlyUndescribedScenes(t *testing.T) {
	r := newRig(t)
	ready := r.env.Transcribed(t, r.account.ID, "Reanudar")
	if err := r.env.Meetings.Resume(context.Background(), ready.Meeting.ID, domain.StepDescribeScenes); err != nil {
		t.Fatal(err)
	}
	for _, scene := range ready.Scenes {
		_ = os.MkdirAll(r.env.Root, 0o750)
		if err := os.MkdirAll(dirOf(r.env.Store.ScenePath(ready.Meeting.ID, scene.ID)), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(r.env.Store.ScenePath(ready.Meeting.ID, scene.ID), []byte("frame"), 0o640); err != nil {
			t.Fatal(err)
		}
	}
	r.env.Queue.Enqueue(context.Background(), domain.StepJob(domain.StepDescribeScenes, ready.Meeting.ID))
	r.drain(t)
	if len(r.env.Describer.Batches) != 0 {
		t.Fatalf("already described scenes must not be sent again: %d batches", len(r.env.Describer.Batches))
	}
}

func dirOf(path string) string {
	for index := len(path) - 1; index >= 0; index-- {
		if path[index] == '/' {
			return path[:index]
		}
	}
	return "."
}

func TestDescribeMissingFrameFails(t *testing.T) {
	r := newRig(t)
	ready := r.env.Transcribed(t, r.account.ID, "Sin marcos")
	if _, err := r.env.DB.Conn(context.Background()).Exec(context.Background(), `UPDATE scene SET description = NULL, visible_text = NULL, described_at = NULL WHERE meeting_id = $1`, ready.Meeting.ID); err != nil {
		t.Fatal(err)
	}
	if err := r.env.Meetings.Resume(context.Background(), ready.Meeting.ID, domain.StepDescribeScenes); err != nil {
		t.Fatal(err)
	}
	r.env.Queue.Enqueue(context.Background(), domain.StepJob(domain.StepDescribeScenes, ready.Meeting.ID))
	r.drain(t)
	if got := r.env.Reload(t, ready.Meeting.ID); got.Status != domain.MeetingStatusFailed {
		t.Fatalf("meeting = %+v", got)
	}
}

func TestDeletedMeetingWritesNothing(t *testing.T) {
	r := newRig(t)
	r.twoVoices()
	meeting := r.env.Uploaded(t, r.account.ID, "Borrada", true, true)
	r.env.Queue.Enqueue(context.Background(), domain.StepJob(domain.StepPrepare, meeting.ID))
	if err := r.env.Meetings.Delete(context.Background(), meeting.ID); err != nil {
		t.Fatal(err)
	}
	r.drain(t)
	if _, err := os.Stat(r.env.Store.MediaPath(meeting.ID)); !os.IsNotExist(err) {
		t.Fatalf("a deleted meeting leaves no files: %v", err)
	}
}

func TestStaleJobIsIgnored(t *testing.T) {
	r := newRig(t)
	meeting := r.env.Uploaded(t, r.account.ID, "Vieja", true, true)
	if err := r.service.Handler(domain.StepTranscribe)(context.Background(), meeting.ID); err != nil {
		t.Fatal(err)
	}
	if calls := r.env.Processor.Calls; len(calls) != 0 {
		t.Fatalf("a job for another step must do nothing: %v", calls)
	}
}

func TestCancelledStepIsNotMarkedFailed(t *testing.T) {
	r := newRig(t)
	r.twoVoices()
	meeting := r.env.Uploaded(t, r.account.ID, "Cancelada", true, true)
	r.env.Diarizer.Err = context.Canceled
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := r.service.Handler(domain.StepPrepare)(ctx, meeting.ID); err == nil {
		t.Fatal("a cancelled step reports the cancellation")
	}
	if got := r.env.Reload(t, meeting.ID); got.Status != domain.MeetingStatusProcessing {
		t.Fatalf("meeting = %+v", got)
	}
}

func TestResumeRequeuesProcessingWork(t *testing.T) {
	r := newRig(t)
	meeting := r.env.Uploaded(t, r.account.ID, "Pendiente", true, true)
	ready := r.env.Transcribed(t, r.account.ID, "Con clip")
	clip, err := r.env.Clips.Create(context.Background(), domain.ClipDraft{MeetingID: ready.Meeting.ID, Title: "Clip", StartMs: 0, EndMs: 8000})
	if err != nil {
		t.Fatal(err)
	}
	stray, err := r.env.Store.SaveUpload(context.Background(), strings.NewReader("partial"))
	if err != nil {
		t.Fatal(err)
	}
	if err := r.service.Resume(context.Background()); err != nil {
		t.Fatal(err)
	}
	jobs := r.env.Queue.Take()
	found := map[domain.Job]bool{}
	for _, job := range jobs {
		found[job] = true
	}
	if !found[domain.StepJob(domain.StepPrepare, meeting.ID)] || !found[domain.StepJob(domain.StepWriteNotes, ready.Meeting.ID)] || !found[domain.ClipJob(clip.ID)] {
		t.Fatalf("jobs = %v", jobs)
	}
	if _, err := os.Stat(stray); !os.IsNotExist(err) {
		t.Fatalf("unfinished uploads must be cleaned: %v", err)
	}
}

func TestRenderClipProducesTheFileWithSubtitles(t *testing.T) {
	r := newRig(t)
	ready := r.env.Transcribed(t, r.account.ID, "Clips")
	clip, err := r.env.Clips.Create(context.Background(), domain.ClipDraft{MeetingID: ready.Meeting.ID, Title: "Presentación", StartMs: 0, EndMs: 8000})
	if err != nil {
		t.Fatal(err)
	}
	r.env.Queue.Enqueue(context.Background(), domain.ClipJob(clip.ID))
	r.drain(t)
	got, _ := r.env.Clips.Get(context.Background(), clip.ID)
	if got.Status != domain.ClipStatusReady {
		t.Fatalf("clip = %+v", got)
	}
	render := r.env.Processor.LastRender
	if len(render.Cues) == 0 || render.EndMs != 8000 || !render.HasVideo {
		t.Fatalf("render = %+v", render)
	}
	if _, err := os.Stat(r.env.Store.ClipPath(ready.Meeting.ID, clip.ID)); err != nil {
		t.Fatal(err)
	}
	if err := r.service.RenderClip(context.Background(), clip.ID); err != nil {
		t.Fatalf("a clip already rendered is ignored: %v", err)
	}
}

func TestRenderClipFailureAndDeletion(t *testing.T) {
	r := newRig(t)
	ready := r.env.Transcribed(t, r.account.ID, "Clips")
	clip, _ := r.env.Clips.Create(context.Background(), domain.ClipDraft{MeetingID: ready.Meeting.ID, Title: "Falla", StartMs: 0, EndMs: 8000})
	r.env.Processor.Failures["RenderClip"] = testsupport.ErrInjected
	if err := r.service.RenderClip(context.Background(), clip.ID); err != nil {
		t.Fatal(err)
	}
	got, _ := r.env.Clips.Get(context.Background(), clip.ID)
	if got.Status != domain.ClipStatusFailed || got.Failure != domain.ErrClipRenderFailed.Message {
		t.Fatalf("clip = %+v", got)
	}
	if err := r.service.RenderClip(context.Background(), 999999); err != nil {
		t.Fatalf("a deleted clip is ignored: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	another, _ := r.env.Clips.Create(context.Background(), domain.ClipDraft{MeetingID: ready.Meeting.ID, Title: "Otra", StartMs: 0, EndMs: 8000})
	if err := r.service.RenderClip(ctx, another.ID); err == nil {
		t.Fatal("a cancelled render reports the cancellation")
	}
}

func TestFollowUpLinksOpenTasksOfEarlierMeetings(t *testing.T) {
	r := newRig(t)
	r.twoVoices()
	first := r.env.Uploaded(t, r.account.ID, "Primera", true, true)
	r.env.Queue.Enqueue(context.Background(), domain.StepJob(domain.StepPrepare, first.ID))
	r.drain(t)
	r.env.Now = r.env.Now.Add(48 * 3600 * 1e9)
	second := r.env.Uploaded(t, r.account.ID, "Segunda", true, true)
	var linked int64
	r.env.Writer.Build = func(input domain.NotesInput) domain.NotesDraft {
		return domain.NotesDraft{Summary: "Resumen.", Chapters: []domain.ChapterDraft{{Title: "Todo", Summary: "Todo.", SegmentID: input.Digest.Segments[0].ID}}, Questions: []string{"¿Qué pasó?"}}
	}
	r.env.Finder.Build = func(input domain.FollowUpInput) []domain.FollowUpDraft {
		linked = input.Tasks[0].ID
		segment := input.Digest.Segments[0]
		return []domain.FollowUpDraft{{TaskID: linked, SegmentID: segment.ID, Status: domain.FollowUpStatusDone, Quote: segment.Text}}
	}
	r.env.Queue.Enqueue(context.Background(), domain.StepJob(domain.StepPrepare, second.ID))
	r.drain(t)
	followUps, err := r.env.FollowUps.ListByTasks(context.Background(), []int64{linked})
	if err != nil || len(followUps) != 1 || followUps[0].MeetingID != second.ID || followUps[0].Status != domain.FollowUpStatusDone {
		t.Fatalf("follow-ups = %+v, %v", followUps, err)
	}
	if got := r.env.Reload(t, second.ID); got.Status != domain.MeetingStatusReady {
		t.Fatalf("meeting = %+v", got)
	}
}

func TestFollowUpFailureLeavesNotesFailed(t *testing.T) {
	r := newRig(t)
	r.twoVoices()
	first := r.env.Uploaded(t, r.account.ID, "Primera", true, true)
	r.env.Queue.Enqueue(context.Background(), domain.StepJob(domain.StepPrepare, first.ID))
	r.drain(t)
	r.env.Now = r.env.Now.Add(48 * 3600 * 1e9)
	second := r.env.Uploaded(t, r.account.ID, "Segunda", true, true)
	r.env.Finder.Err = ports.ErrAIUnavailable
	r.env.Queue.Enqueue(context.Background(), domain.StepJob(domain.StepPrepare, second.ID))
	r.drain(t)
	got := r.env.Reload(t, second.ID)
	if got.Status != domain.MeetingStatusFailed || got.FailedStage() != domain.StageNotes || got.Summary == nil {
		t.Fatalf("meeting = %+v", got)
	}
}

func (r rig) positioned(t *testing.T, step domain.Step) testsupport.Ready {
	t.Helper()
	ready := r.env.Transcribed(t, r.account.ID, "Posicionada")
	if err := r.env.Meetings.Resume(context.Background(), ready.Meeting.ID, step); err != nil {
		t.Fatal(err)
	}
	for _, scene := range ready.Scenes {
		path := r.env.Store.ScenePath(ready.Meeting.ID, scene.ID)
		if err := os.MkdirAll(dirOf(path), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("frame"), 0o640); err != nil {
			t.Fatal(err)
		}
	}
	return ready
}

func TestStorageFailuresMarkTheStepFailed(t *testing.T) {
	cases := []struct {
		step  domain.Step
		table string
	}{
		{domain.StepTranscribe, "transcript_segment"},
		{domain.StepDetectScenes, "scene"},
		{domain.StepDescribeScenes, "scene"},
		{domain.StepDescribeScenes, "transcript_segment"},
		{domain.StepWriteNotes, "speaker"},
		{domain.StepWriteNotes, "transcript_segment"},
		{domain.StepWriteNotes, "scene"},
		{domain.StepWriteNotes, "task"},
		{domain.StepWriteNotes, "speaker_suggestion"},
		{domain.StepWriteNotes, "chapter"},
		{domain.StepFollowUp, "task"},
		{domain.StepFollowUp, "follow_up"},
	}
	for _, tc := range cases {
		t.Run(string(tc.step)+" without "+tc.table, func(t *testing.T) {
			r := newRig(t)
			r.env.Transcriber.Words = testsupport.Words("Hola", "mundo")
			r.env.Diarizer.Turns = []domain.SpeechTurn{{StartMs: 0, EndMs: 5000}}
			r.env.Describer.Visible = "Texto"
			r.env.Writer.Build = func(input domain.NotesInput) domain.NotesDraft {
				return domain.NotesDraft{Summary: "Resumen.", Chapters: []domain.ChapterDraft{{Title: "Todo", Summary: "Todo.", SegmentID: input.Digest.Segments[0].ID}}, Questions: []string{"¿Qué?"}}
			}
			ready := r.positioned(t, tc.step)
			if tc.step == domain.StepFollowUp {
				older := r.env.Transcribed(t, r.account.ID, "Anterior")
				owner := older.Speakers[0].ID
				segment := older.Segments[0].ID
				if err := r.env.Notes.ReplaceNotes(context.Background(), older.Meeting.ID, domain.Notes{Summary: "x", Tasks: []domain.Task{{Text: "Pendiente", OwnerSpeakerID: &owner, SegmentID: &segment}}}); err != nil {
					t.Fatal(err)
				}
				r.env.Finder.Build = func(input domain.FollowUpInput) []domain.FollowUpDraft {
					segment := input.Digest.Segments[0]
					return []domain.FollowUpDraft{{TaskID: input.Tasks[0].ID, SegmentID: segment.ID, Status: domain.FollowUpStatusProgressed, Quote: segment.Text}}
				}
				if _, err := r.env.DB.Conn(context.Background()).Exec(context.Background(), `UPDATE meeting SET recorded_at = recorded_at - interval '1 day' WHERE id = $1`, older.Meeting.ID); err != nil {
					t.Fatal(err)
				}
			}
			if tc.step == domain.StepDescribeScenes {
				if _, err := r.env.DB.Conn(context.Background()).Exec(context.Background(), `UPDATE scene SET description = NULL, described_at = NULL WHERE meeting_id = $1`, ready.Meeting.ID); err != nil {
					t.Fatal(err)
				}
			}
			r.env.Break(t, tc.table)
			if err := r.handler(domain.JobKind(tc.step))(context.Background(), ready.Meeting.ID); err != nil {
				t.Fatal(err)
			}
			if got := r.meeting(t, ready.Meeting.ID); got.Status != domain.MeetingStatusFailed {
				t.Fatalf("meeting = %+v", got)
			}
		})
	}
}

func (r rig) meeting(t *testing.T, id int64) domain.Meeting {
	t.Helper()
	got, err := r.env.Meetings.Get(context.Background(), id)
	if err != nil {
		t.Fatal(err)
	}
	return got
}

func TestUnrecordableFailureIsReturned(t *testing.T) {
	r := newRig(t)
	meeting := r.env.Uploaded(t, r.account.ID, "Rota", true, true)
	r.env.Break(t, "meeting")
	if err := r.handler(domain.JobKindPrepare)(context.Background(), meeting.ID); err == nil {
		t.Fatal("a failure that cannot be recorded is returned")
	}
	if err := r.service.Resume(context.Background()); err == nil {
		t.Fatal("resume must fail without meetings")
	}
}

func TestResumeFailures(t *testing.T) {
	r := newRig(t)
	r.env.Break(t, "clip")
	if err := r.service.Resume(context.Background()); err == nil {
		t.Fatal("resume must fail without clips")
	}
	other := newRig(t)
	if err := os.RemoveAll(other.env.Root); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(other.env.Root, []byte("x"), 0o640); err != nil {
		t.Fatal(err)
	}
	if err := other.service.Resume(context.Background()); err == nil {
		t.Fatal("resume must fail when uploads cannot be cleaned")
	}
}

func TestMissingSourceFailsPrepareWithTheUnreadableMessage(t *testing.T) {
	r := newRig(t)
	meeting := r.env.Uploaded(t, r.account.ID, "Sin fuente", true, true)
	if err := r.env.Store.DeleteMeeting(context.Background(), meeting.ID); err != nil {
		t.Fatal(err)
	}
	r.env.Queue.Enqueue(context.Background(), domain.StepJob(domain.StepPrepare, meeting.ID))
	r.drain(t)
	if got := r.env.Reload(t, meeting.ID); got.Status != domain.MeetingStatusFailed || got.Failure != domain.ErrProcessingUnreadable.Message {
		t.Fatalf("meeting = %+v", got)
	}
}

func TestRegeneratedNotesKeepDoneTasksAndReportDiscards(t *testing.T) {
	r := newRig(t)
	ready := r.env.Transcribed(t, r.account.ID, "Regenerada")
	ctx := context.Background()
	owner := ready.Speakers[0].ID
	segment := ready.Segments[0].ID
	if err := r.env.Notes.ReplaceNotes(ctx, ready.Meeting.ID, domain.Notes{Summary: "x", Tasks: []domain.Task{{Text: "Hecha", OwnerSpeakerID: &owner, SegmentID: &segment}, {Text: "Abierta", SegmentID: &segment}}}); err != nil {
		t.Fatal(err)
	}
	tasks, _ := r.env.Tasks.ListByMeeting(ctx, ready.Meeting.ID)
	for _, task := range tasks {
		if task.Text == "Hecha" {
			now := r.env.Now
			if err := r.env.Tasks.SetDone(ctx, task.ID, &now); err != nil {
				t.Fatal(err)
			}
		}
	}
	scene := ready.Scenes[0].ID
	unknown := int64(999999)
	r.env.Writer.Build = func(input domain.NotesInput) domain.NotesDraft {
		return domain.NotesDraft{
			Summary:   "Nuevo.",
			Chapters:  []domain.ChapterDraft{{Title: "Uno", Summary: "Uno.", SegmentID: input.Digest.Segments[0].ID, SceneID: &scene}, {Title: "Dos", Summary: "Dos.", SegmentID: input.Digest.Segments[2].ID}},
			Decisions: []domain.DecisionDraft{{Text: "Inventada.", SegmentID: &unknown}, {Text: "Real.", SegmentID: &segment}},
			Questions: []string{"¿Y?"},
		}
	}
	if err := r.env.Meetings.Resume(ctx, ready.Meeting.ID, domain.StepWriteNotes); err != nil {
		t.Fatal(err)
	}
	r.env.Queue.Enqueue(ctx, domain.StepJob(domain.StepWriteNotes, ready.Meeting.ID))
	r.drain(t)
	if len(r.env.Writer.Inputs) != 1 || len(r.env.Writer.Inputs[0].DoneTasks) != 1 || r.env.Writer.Inputs[0].DoneTasks[0] != "Hecha" {
		t.Fatalf("inputs = %+v", r.env.Writer.Inputs)
	}
	tasks, _ = r.env.Tasks.ListByMeeting(ctx, ready.Meeting.ID)
	if len(tasks) != 1 || tasks[0].Text != "Hecha" || !tasks[0].Done() {
		t.Fatalf("done tasks survive regeneration, open ones are replaced: %+v", tasks)
	}
	chapters, _ := r.env.Notes.ListChapters(ctx, ready.Meeting.ID)
	decisions, _ := r.env.Notes.ListDecisions(ctx, ready.Meeting.ID)
	if len(chapters) != 2 || chapters[0].SceneID == nil || chapters[1].SceneID == nil || len(decisions) != 1 {
		t.Fatalf("chapters = %+v decisions = %+v", chapters, decisions)
	}
}

func TestFollowUpDiscardsUnknownTasks(t *testing.T) {
	r := newRig(t)
	older := r.env.Transcribed(t, r.account.ID, "Anterior")
	owner := older.Speakers[0].ID
	segment := older.Segments[0].ID
	if err := r.env.Notes.ReplaceNotes(context.Background(), older.Meeting.ID, domain.Notes{Summary: "x", Tasks: []domain.Task{{Text: "Pendiente", OwnerSpeakerID: &owner, SegmentID: &segment}}}); err != nil {
		t.Fatal(err)
	}
	if _, err := r.env.DB.Conn(context.Background()).Exec(context.Background(), `UPDATE meeting SET recorded_at = recorded_at - interval '1 day' WHERE id = $1`, older.Meeting.ID); err != nil {
		t.Fatal(err)
	}
	current := r.positioned(t, domain.StepFollowUp)
	r.env.Finder.Build = func(input domain.FollowUpInput) []domain.FollowUpDraft {
		return []domain.FollowUpDraft{{TaskID: 999999, SegmentID: input.Digest.Segments[0].ID, Status: domain.FollowUpStatusDone, Quote: "x"}}
	}
	r.env.Queue.Enqueue(context.Background(), domain.StepJob(domain.StepFollowUp, current.Meeting.ID))
	r.drain(t)
	followUps, _ := r.env.FollowUps.ListByTasks(context.Background(), []int64{1, 2, 3})
	if len(followUps) != 0 {
		t.Fatalf("follow-ups = %+v", followUps)
	}
	if got := r.env.Reload(t, current.Meeting.ID); got.Status != domain.MeetingStatusReady {
		t.Fatalf("meeting = %+v", got)
	}
}
