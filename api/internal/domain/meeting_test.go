package domain

import (
	"strings"
	"testing"
	"time"
)

func flag(value bool) *bool { return &value }

func states(m Meeting) map[Stage]StageState {
	result := map[Stage]StageState{}
	for _, progress := range m.Stages() {
		result[progress.Name] = progress.State
	}
	return result
}

func TestStagesWhileProcessing(t *testing.T) {
	cases := []struct {
		name    string
		meeting Meeting
		want    map[Stage]StageState
	}{
		{
			"preparing a video with audio",
			Meeting{Status: MeetingStatusProcessing, Step: StepPrepare, HasVideo: true, HasAudio: true},
			map[Stage]StageState{StagePrepare: StageStateRunning, StageDiarize: StageStatePending, StageTranscribe: StageStatePending, StageScenes: StageStatePending, StageNotes: StageStatePending},
		},
		{
			"describing scenes",
			Meeting{Status: MeetingStatusProcessing, Step: StepDescribeScenes, HasVideo: true, HasAudio: true, HasSpeech: flag(true)},
			map[Stage]StageState{StagePrepare: StageStateDone, StageDiarize: StageStateDone, StageTranscribe: StageStateDone, StageScenes: StageStateRunning, StageNotes: StageStatePending},
		},
		{
			"audio only has no scenes",
			Meeting{Status: MeetingStatusProcessing, Step: StepTranscribe, HasAudio: true, HasSpeech: flag(true)},
			map[Stage]StageState{StagePrepare: StageStateDone, StageDiarize: StageStateDone, StageTranscribe: StageStateRunning, StageScenes: StageStateSkipped, StageNotes: StageStatePending},
		},
		{
			"a recording without audio",
			Meeting{Status: MeetingStatusProcessing, Step: StepDetectScenes, HasVideo: true, HasSpeech: flag(false)},
			map[Stage]StageState{StagePrepare: StageStateDone, StageDiarize: StageStateSkipped, StageTranscribe: StageStateSkipped, StageScenes: StageStateRunning, StageNotes: StageStateSkipped},
		},
		{
			"no voice found",
			Meeting{Status: MeetingStatusProcessing, Step: StepDetectScenes, HasVideo: true, HasAudio: true, HasSpeech: flag(false)},
			map[Stage]StageState{StagePrepare: StageStateDone, StageDiarize: StageStateDone, StageTranscribe: StageStateSkipped, StageScenes: StageStateRunning, StageNotes: StageStateSkipped},
		},
		{
			"failed writing notes",
			Meeting{Status: MeetingStatusFailed, Step: StepWriteNotes, HasVideo: true, HasAudio: true, HasSpeech: flag(true)},
			map[Stage]StageState{StagePrepare: StageStateDone, StageDiarize: StageStateDone, StageTranscribe: StageStateDone, StageScenes: StageStateDone, StageNotes: StageStateFailed},
		},
		{
			"ready",
			Meeting{Status: MeetingStatusReady, HasVideo: true, HasAudio: true, HasSpeech: flag(true)},
			map[Stage]StageState{StagePrepare: StageStateDone, StageDiarize: StageStateDone, StageTranscribe: StageStateDone, StageScenes: StageStateDone, StageNotes: StageStateDone},
		},
		{
			"ready without voice",
			Meeting{Status: MeetingStatusReady, HasVideo: true, HasAudio: true, HasSpeech: flag(false)},
			map[Stage]StageState{StagePrepare: StageStateDone, StageDiarize: StageStateDone, StageTranscribe: StageStateSkipped, StageScenes: StageStateDone, StageNotes: StageStateSkipped},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := states(c.meeting)
			for stage, want := range c.want {
				if got[stage] != want {
					t.Errorf("%s: expected %s, got %s", stage, want, got[stage])
				}
			}
			if len(c.meeting.Stages()) != 5 {
				t.Fatal("there are always five stages")
			}
		})
	}
}

func TestNextStep(t *testing.T) {
	video := Meeting{HasVideo: true, HasAudio: true}
	audio := Meeting{HasAudio: true}
	silentVideo := Meeting{HasVideo: true, HasSpeech: flag(false)}
	noVoice := Meeting{HasVideo: true, HasAudio: true, HasSpeech: flag(false)}
	cases := []struct {
		meeting Meeting
		after   Step
		want    Step
	}{
		{video, "", StepPrepare},
		{video, StepPrepare, StepDiarize},
		{video, StepDiarize, StepTranscribe},
		{video, StepTranscribe, StepDetectScenes},
		{video, StepDetectScenes, StepDescribeScenes},
		{video, StepDescribeScenes, StepWriteNotes},
		{video, StepWriteNotes, StepFollowUp},
		{video, StepFollowUp, ""},
		{audio, StepTranscribe, StepWriteNotes},
		{audio, StepFollowUp, ""},
		{silentVideo, StepPrepare, StepDetectScenes},
		{silentVideo, StepDescribeScenes, ""},
		{noVoice, StepDiarize, StepDetectScenes},
		{Meeting{}, StepPrepare, ""},
	}
	for _, c := range cases {
		if got := c.meeting.NextStep(c.after); got != c.want {
			t.Errorf("after %q: expected %q, got %q", c.after, c.want, got)
		}
	}
	if (Meeting{}).Applies(Step("other")) || !(Meeting{}).Applies(StepPrepare) || (Meeting{}).FirstStep() != StepPrepare {
		t.Fatal("applies and first step")
	}
}

func TestStepAndStage(t *testing.T) {
	for _, step := range stepOrder {
		if !step.Valid() || step.Stage() == "" {
			t.Errorf("step %s", step)
		}
	}
	if Step("x").Valid() || StepDescribeScenes.Stage() != StageScenes || StepFollowUp.Stage() != StageNotes {
		t.Fatal("stage mapping")
	}
	for _, source := range []Source{SourceUpload, SourceScreen, SourceCamera} {
		if !source.Valid() {
			t.Errorf("source %s", source)
		}
	}
	if Source("tv").Valid() {
		t.Fatal("unknown source")
	}
}

func TestCan(t *testing.T) {
	cases := []struct {
		name    string
		meeting Meeting
		want    Can
	}{
		{"processing", Meeting{Status: MeetingStatusProcessing, Step: StepDiarize, HasSpeech: flag(true)}, Can{}},
		{"processing after the transcript", Meeting{Status: MeetingStatusProcessing, Step: StepWriteNotes, HasSpeech: flag(true)}, Can{}},
		{"ready with speech", Meeting{Status: MeetingStatusReady, HasSpeech: flag(true)}, Can{RegenerateNotes: true, EditTranscript: true, CreateClip: true}},
		{"ready without speech", Meeting{Status: MeetingStatusReady, HasSpeech: flag(false)}, Can{}},
		{"failed before the transcript", Meeting{Status: MeetingStatusFailed, Step: StepTranscribe, HasSpeech: flag(true)}, Can{Retry: true}},
		{"failed writing notes", Meeting{Status: MeetingStatusFailed, Step: StepWriteNotes, HasSpeech: flag(true)}, Can{Retry: true, EditTranscript: true, CreateClip: true}},
		{"failed without speech known", Meeting{Status: MeetingStatusFailed, Step: StepPrepare}, Can{Retry: true}},
	}
	for _, c := range cases {
		if got := c.meeting.Can(); got != c.want {
			t.Errorf("%s: expected %+v, got %+v", c.name, c.want, got)
		}
	}
}

func TestEnsureHelpers(t *testing.T) {
	processing := Meeting{Status: MeetingStatusProcessing, Step: StepWriteNotes, HasSpeech: flag(true)}
	ready := Meeting{Status: MeetingStatusReady, HasSpeech: flag(true)}
	silent := Meeting{Status: MeetingStatusReady, HasSpeech: flag(false)}
	failed := Meeting{Status: MeetingStatusFailed, Step: StepTranscribe, HasSpeech: flag(true)}
	if processing.EnsureTranscriptEditable() != ErrMeetingProcessing || silent.EnsureTranscriptEditable() != ErrTranscriptNotReady || failed.EnsureTranscriptEditable() != ErrTranscriptNotReady || ready.EnsureTranscriptEditable() != nil {
		t.Fatal("transcript editable")
	}
	if processing.EnsureCanRegenerate() != ErrMeetingProcessing || silent.EnsureCanRegenerate() != ErrNotesUnavailable || failed.EnsureCanRegenerate() != ErrNotesUnavailable || ready.EnsureCanRegenerate() != nil {
		t.Fatal("regenerate")
	}
	if ready.EnsureCanRetry() != ErrMeetingNotFailed || failed.EnsureCanRetry() != nil {
		t.Fatal("retry")
	}
	if failed.FailedStage() != StageTranscribe || ready.Shared() || !(Meeting{ShareToken: "t"}).Shared() {
		t.Fatal("failed stage and share")
	}
	if !ready.HasSpeechKnown() || (Meeting{}).HasSpeechKnown() {
		t.Fatal("speech known")
	}
}

func TestNotesStale(t *testing.T) {
	generated := time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)
	after, before := generated.Add(time.Minute), generated.Add(-time.Minute)
	cases := []struct {
		edited, notes *time.Time
		want          bool
	}{
		{nil, &generated, false},
		{&after, nil, false},
		{&after, &generated, true},
		{&before, &generated, false},
		{&generated, &generated, false},
	}
	for index, c := range cases {
		if got := (Meeting{TranscriptEditedAt: c.edited, NotesGeneratedAt: c.notes}).NotesStale(); got != c.want {
			t.Errorf("case %d: expected %v", index, c.want)
		}
	}
}

func TestTitles(t *testing.T) {
	if got, err := NormalizeTitle("  Revisión   trimestral "); err != nil || got != "Revisión trimestral" {
		t.Fatalf("%q %v", got, err)
	}
	if _, err := NormalizeTitle("  "); err != ErrMeetingTitleRequired {
		t.Fatal("empty title")
	}
	if _, err := NormalizeTitle("a\x00b"); err != ErrMeetingTitleRequired {
		t.Fatal("control characters")
	}
	if _, err := NormalizeTitle(strings.Repeat("a", 120)); err != nil {
		t.Fatal("120 characters fit")
	}
	if _, err := NormalizeTitle(strings.Repeat("a", 121)); err != ErrMeetingTitleTooLong {
		t.Fatal("121 characters do not fit")
	}
	names := map[string]string{
		"Reunión de ventas.mp4":  "Reunión de ventas",
		"C:\\videos\\clase.webm": "clase",
		".mp4":                   "Grabación",
		"":                       "Grabación",
		"a.b.c.wav":              "a.b.c",
	}
	for filename, want := range names {
		if got := TitleFromFilename(filename); got != want {
			t.Errorf("%q: expected %q, got %q", filename, want, got)
		}
	}
	if got := TitleFromFilename(strings.Repeat("x", 200) + ".mp4"); len([]rune(got)) != 120 {
		t.Fatal("a long file name is cut to the title limit")
	}
	if got, err := ResolveTitle("", "clase.mp4"); err != nil || got != "clase" {
		t.Fatal("an empty title takes the file name")
	}
	if got, err := ResolveTitle("Mi título", "clase.mp4"); err != nil || got != "Mi título" {
		t.Fatal("a given title wins")
	}
	if _, err := ResolveTitle(strings.Repeat("a", 121), "clase.mp4"); err == nil {
		t.Fatal("a long given title fails")
	}
}

func TestResolveRecordedAt(t *testing.T) {
	uploaded := time.Date(2026, 12, 7, 15, 0, 0, 0, time.UTC)
	cases := map[string]time.Time{
		"2026-12-07T14:00:00.000000Z": time.Date(2026, 12, 7, 14, 0, 0, 0, time.UTC),
		"2026-12-07T10:00:00-04:00":   time.Date(2026, 12, 7, 14, 0, 0, 0, time.UTC),
		"2026-12-07 13:00:00":         time.Date(2026, 12, 7, 13, 0, 0, 0, time.UTC),
		"2026-12-07T13:00:00":         time.Date(2026, 12, 7, 13, 0, 0, 0, time.UTC),
		"2026-12-07T15:00:00Z":        uploaded,
		"2026-12-07T15:00:01Z":        uploaded,
		"2030-01-01T00:00:00Z":        uploaded,
		"1970-01-01T00:00:00Z":        uploaded,
		"":                            uploaded,
		"not a date":                  uploaded,
	}
	for tag, want := range cases {
		if got := ResolveRecordedAt(tag, uploaded); !got.Equal(want) {
			t.Errorf("%q: expected %v, got %v", tag, want, got)
		}
	}
}
