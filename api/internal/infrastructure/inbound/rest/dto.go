package rest

import (
	"time"

	"framenotes/api/internal/application/meeting"
	"framenotes/api/internal/application/search"
	"framenotes/api/internal/application/transcript"
	"framenotes/api/internal/domain"
)

const (
	dateLayout        = "2006-01-02"
	audioClipWidth    = 1280
	audioClipHeight   = 720
	waveformPeakLimit = 1000
)

type accountBody struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

func accountOf(account domain.Account) accountBody {
	return accountBody{ID: account.ID, Name: account.Name, Email: account.Email}
}

type limitsBody struct {
	Recording recordingLimits `json:"recording"`
	Clip      clipLimits      `json:"clip"`
}

type recordingLimits struct {
	MaxBytes      int64    `json:"max_bytes"`
	MaxDurationMs int64    `json:"max_duration_ms"`
	Extensions    []string `json:"extensions"`
	MediaTypes    []string `json:"media_types"`
}

type clipLimits struct {
	MinDurationMs int64 `json:"min_duration_ms"`
	MaxDurationMs int64 `json:"max_duration_ms"`
}

func limitsOf(limits meeting.Limits) limitsBody {
	return limitsBody{
		Recording: recordingLimits{MaxBytes: limits.RecordingMaxBytes, MaxDurationMs: limits.RecordingMaxDurationMs, Extensions: limits.Extensions, MediaTypes: limits.MediaTypes},
		Clip:      clipLimits{MinDurationMs: limits.ClipMinDurationMs, MaxDurationMs: limits.ClipMaxDurationMs},
	}
}

type speakerChip struct {
	ID     int64  `json:"id"`
	Number int    `json:"number"`
	Label  string `json:"label"`
}

func chipsOf(speakers []domain.Speaker) []speakerChip {
	chips := make([]speakerChip, 0, len(speakers))
	for _, speaker := range speakers {
		chips = append(chips, speakerChip{ID: speaker.ID, Number: speaker.Number, Label: speaker.Label()})
	}
	return chips
}

type meetingRef struct {
	ID         int64     `json:"id"`
	Title      string    `json:"title"`
	RecordedAt time.Time `json:"recorded_at"`
}

func refOf(ref domain.MeetingRef) meetingRef {
	return meetingRef{ID: ref.ID, Title: ref.Title, RecordedAt: ref.RecordedAt.UTC()}
}

func stageOf(current domain.Meeting) *string {
	if current.Status == domain.MeetingStatusReady {
		return nil
	}
	stage := string(current.Step.Stage())
	return &stage
}

type summaryBody struct {
	ID         int64         `json:"id"`
	Title      string        `json:"title"`
	RecordedAt time.Time     `json:"recorded_at"`
	DurationMs int64         `json:"duration_ms"`
	HasVideo   bool          `json:"has_video"`
	Status     string        `json:"status"`
	Stage      *string       `json:"stage"`
	Speakers   []speakerChip `json:"speakers"`
}

func summaryOf(view meeting.View) summaryBody {
	current := view.Meeting
	return summaryBody{
		ID: current.ID, Title: current.Title, RecordedAt: current.RecordedAt.UTC(), DurationMs: current.DurationMs, HasVideo: current.HasVideo,
		Status: string(current.Status), Stage: stageOf(current), Speakers: chipsOf(view.Speakers),
	}
}

type stageBody struct {
	Name  string `json:"name"`
	State string `json:"state"`
}

type failureBody struct {
	Stage   string `json:"stage"`
	Message string `json:"message"`
}

type canBody struct {
	Retry           bool `json:"retry"`
	RegenerateNotes bool `json:"regenerate_notes"`
	EditTranscript  bool `json:"edit_transcript"`
	CreateClip      bool `json:"create_clip"`
}

type meetingBody struct {
	ID                 int64         `json:"id"`
	Title              string        `json:"title"`
	RecordedAt         time.Time     `json:"recorded_at"`
	CreatedAt          time.Time     `json:"created_at"`
	Source             string        `json:"source"`
	DurationMs         int64         `json:"duration_ms"`
	HasVideo           bool          `json:"has_video"`
	Width              *int          `json:"width"`
	Height             *int          `json:"height"`
	HasSpeech          *bool         `json:"has_speech"`
	Status             string        `json:"status"`
	Stage              *string       `json:"stage"`
	Stages             []stageBody   `json:"stages"`
	Failure            *failureBody  `json:"failure"`
	Waveform           []float64     `json:"waveform"`
	Speakers           []speakerChip `json:"speakers"`
	NotesStale         bool          `json:"notes_stale"`
	SuggestedQuestions []string      `json:"suggested_questions"`
	ShareToken         *string       `json:"share_token"`
	Can                canBody       `json:"can"`
}

func dimension(current domain.Meeting, value int) *int {
	if !current.HasVideo || value <= 0 {
		return nil
	}
	return &value
}

func waveformOf(current domain.Meeting) []float64 {
	if current.Waveform == nil {
		return []float64{}
	}
	return current.Waveform[:min(len(current.Waveform), waveformPeakLimit)]
}

func tokenOf(token string) *string {
	if token == "" {
		return nil
	}
	return &token
}

func meetingOf(view meeting.View) meetingBody {
	current := view.Meeting
	body := meetingBody{
		ID: current.ID, Title: current.Title, RecordedAt: current.RecordedAt.UTC(), CreatedAt: current.CreatedAt.UTC(), Source: string(current.Source),
		DurationMs: current.DurationMs, HasVideo: current.HasVideo, Width: dimension(current, current.Width), Height: dimension(current, current.Height),
		HasSpeech: current.HasSpeech, Status: string(current.Status), Stage: stageOf(current), Waveform: waveformOf(current),
		Speakers: chipsOf(view.Speakers), NotesStale: current.NotesStale(), SuggestedQuestions: current.SuggestedQuestions, ShareToken: tokenOf(current.ShareToken),
	}
	if body.SuggestedQuestions == nil {
		body.SuggestedQuestions = []string{}
	}
	for _, progress := range current.Stages() {
		body.Stages = append(body.Stages, stageBody{Name: string(progress.Name), State: string(progress.State)})
	}
	if current.Status == domain.MeetingStatusFailed {
		body.Failure = &failureBody{Stage: string(current.FailedStage()), Message: current.Failure}
	}
	can := current.Can()
	body.Can = canBody{Retry: can.Retry, RegenerateNotes: can.RegenerateNotes, EditTranscript: can.EditTranscript, CreateClip: can.CreateClip}
	return body
}

type sharedMeetingBody struct {
	Title      string        `json:"title"`
	RecordedAt time.Time     `json:"recorded_at"`
	DurationMs int64         `json:"duration_ms"`
	HasVideo   bool          `json:"has_video"`
	Width      *int          `json:"width"`
	Height     *int          `json:"height"`
	HasSpeech  bool          `json:"has_speech"`
	Waveform   []float64     `json:"waveform"`
	Speakers   []speakerChip `json:"speakers"`
}

func sharedMeetingOf(current domain.Meeting, speakers []domain.Speaker) sharedMeetingBody {
	return sharedMeetingBody{
		Title: current.Title, RecordedAt: current.RecordedAt.UTC(), DurationMs: current.DurationMs, HasVideo: current.HasVideo,
		Width: dimension(current, current.Width), Height: dimension(current, current.Height), HasSpeech: current.SpeechDetected(),
		Waveform: waveformOf(current), Speakers: chipsOf(speakers),
	}
}

type wordBody struct {
	Text    string `json:"text"`
	StartMs int64  `json:"start_ms"`
	EndMs   int64  `json:"end_ms"`
}

type segmentBody struct {
	ID        int64      `json:"id"`
	SpeakerID int64      `json:"speaker_id"`
	StartMs   int64      `json:"start_ms"`
	EndMs     int64      `json:"end_ms"`
	Text      string     `json:"text"`
	Edited    bool       `json:"edited"`
	Words     []wordBody `json:"words"`
}

func segmentOf(segment domain.Segment) segmentBody {
	words := make([]wordBody, 0, len(segment.Words))
	for _, word := range segment.Words {
		words = append(words, wordBody{Text: word.Text, StartMs: word.StartMs, EndMs: word.EndMs})
	}
	return segmentBody{ID: segment.ID, SpeakerID: segment.SpeakerID, StartMs: segment.StartMs, EndMs: segment.EndMs, Text: segment.Text, Edited: segment.EditedAt != nil, Words: words}
}

type speakerBody struct {
	ID           int64   `json:"id"`
	Number       int     `json:"number"`
	Name         *string `json:"name"`
	Label        string  `json:"label"`
	SegmentCount int     `json:"segment_count"`
}

func nameOf(speaker domain.Speaker) *string {
	if speaker.Name == "" {
		return nil
	}
	return &speaker.Name
}

func speakerOf(speaker domain.Speaker) speakerBody {
	return speakerBody{ID: speaker.ID, Number: speaker.Number, Name: nameOf(speaker), Label: speaker.Label(), SegmentCount: speaker.SegmentCount}
}

type suggestionBody struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	AtMs      int64  `json:"at_ms"`
	SegmentID int64  `json:"segment_id"`
}

type speakerDetailBody struct {
	speakerBody
	Suggestions []suggestionBody `json:"suggestions"`
}

func speakerDetailOf(detail transcript.SpeakerDetail) speakerDetailBody {
	body := speakerDetailBody{speakerBody: speakerOf(detail.Speaker), Suggestions: make([]suggestionBody, 0, len(detail.Suggestions))}
	for _, suggestion := range detail.Suggestions {
		body.Suggestions = append(body.Suggestions, suggestionBody{ID: suggestion.ID, Name: suggestion.Name, AtMs: suggestion.AtMs, SegmentID: suggestion.SegmentID})
	}
	return body
}

type sceneBody struct {
	ID          int64   `json:"id"`
	StartMs     int64   `json:"start_ms"`
	Description *string `json:"description"`
	VisibleText *string `json:"visible_text"`
}

func textOrNil(text *string) *string {
	if text == nil || *text == "" {
		return nil
	}
	return text
}

func sceneOf(scene domain.Scene) sceneBody {
	return sceneBody{ID: scene.ID, StartMs: scene.StartMs, Description: textOrNil(scene.Description), VisibleText: textOrNil(scene.VisibleText)}
}

type chapterBody struct {
	ID      int64  `json:"id"`
	Title   string `json:"title"`
	Summary string `json:"summary"`
	StartMs int64  `json:"start_ms"`
	SceneID *int64 `json:"scene_id"`
}

type decisionBody struct {
	ID        int64  `json:"id"`
	Text      string `json:"text"`
	AtMs      int64  `json:"at_ms"`
	SegmentID *int64 `json:"segment_id"`
	SceneID   *int64 `json:"scene_id"`
}

type ownerBody struct {
	Key       string `json:"key"`
	Label     string `json:"label"`
	SpeakerID *int64 `json:"speaker_id"`
}

type followUpBody struct {
	ID        int64      `json:"id"`
	Status    string     `json:"status"`
	Quote     string     `json:"quote"`
	AtMs      int64      `json:"at_ms"`
	SegmentID int64      `json:"segment_id"`
	Meeting   meetingRef `json:"meeting"`
}

type taskCore struct {
	ID        int64      `json:"id"`
	Text      string     `json:"text"`
	Owner     *ownerBody `json:"owner"`
	DueOn     *string    `json:"due_on"`
	DueText   *string    `json:"due_text"`
	AtMs      int64      `json:"at_ms"`
	SegmentID *int64     `json:"segment_id"`
	SceneID   *int64     `json:"scene_id"`
	Done      bool       `json:"done"`
}

type taskBody struct {
	taskCore
	DoneAt    *time.Time     `json:"done_at"`
	Meeting   meetingRef     `json:"meeting"`
	FollowUps []followUpBody `json:"follow_ups"`
}

type sharedTaskBody struct {
	taskCore
}

func coreOf(view domain.TaskView) taskCore {
	task := view.Task
	core := taskCore{ID: task.ID, Text: task.Text, AtMs: task.AtMs, SegmentID: task.SegmentID, SceneID: task.SceneID, Done: task.Done()}
	if view.Owner != nil {
		core.Owner = &ownerBody{Key: view.Owner.Key, Label: view.Owner.Label, SpeakerID: view.Owner.SpeakerID}
	}
	if task.DueOn != nil {
		due := task.DueOn.Format(dateLayout)
		core.DueOn = &due
	}
	if task.DueText != "" {
		core.DueText = &task.DueText
	}
	return core
}

func taskOf(view domain.TaskView) taskBody {
	body := taskBody{taskCore: coreOf(view), Meeting: refOf(view.Meeting), FollowUps: make([]followUpBody, 0, len(view.FollowUps))}
	if view.Task.DoneAt != nil {
		doneAt := view.Task.DoneAt.UTC()
		body.DoneAt = &doneAt
	}
	for _, followUp := range view.FollowUps {
		body.FollowUps = append(body.FollowUps, followUpBody{
			ID: followUp.FollowUp.ID, Status: string(followUp.FollowUp.Status), Quote: followUp.FollowUp.Quote, AtMs: followUp.FollowUp.AtMs,
			SegmentID: followUp.FollowUp.SegmentID, Meeting: refOf(followUp.Meeting),
		})
	}
	return body
}

func tasksOf(views []domain.TaskView) []taskBody {
	bodies := make([]taskBody, 0, len(views))
	for _, view := range views {
		bodies = append(bodies, taskOf(view))
	}
	return bodies
}

type taskFiltersBody struct {
	Owners   []ownerOption   `json:"owners"`
	Meetings []meetingOption `json:"meetings"`
}

type ownerOption struct {
	Key       string `json:"key"`
	Label     string `json:"label"`
	OpenCount int    `json:"open_count"`
}

type meetingOption struct {
	meetingRef
	OpenCount int `json:"open_count"`
}

func filtersOf(filters domain.TaskFilters) taskFiltersBody {
	body := taskFiltersBody{Owners: make([]ownerOption, 0, len(filters.Owners)), Meetings: make([]meetingOption, 0, len(filters.Meetings))}
	for _, owner := range filters.Owners {
		body.Owners = append(body.Owners, ownerOption{Key: owner.Key, Label: owner.Label, OpenCount: owner.OpenCount})
	}
	for _, option := range filters.Meetings {
		body.Meetings = append(body.Meetings, meetingOption{meetingRef: refOf(option.Meeting), OpenCount: option.OpenCount})
	}
	return body
}

type notesCore struct {
	Summary     *string        `json:"summary"`
	GeneratedAt *time.Time     `json:"generated_at"`
	Chapters    []chapterBody  `json:"chapters"`
	Decisions   []decisionBody `json:"decisions"`
}

type notesBody struct {
	notesCore
	Stale bool       `json:"stale"`
	Tasks []taskBody `json:"tasks"`
}

type sharedNotesBody struct {
	notesCore
	Tasks []sharedTaskBody `json:"tasks"`
}

func notesCoreOf(view domain.NotesView) notesCore {
	core := notesCore{Summary: view.Summary, Chapters: make([]chapterBody, 0, len(view.Chapters)), Decisions: make([]decisionBody, 0, len(view.Decisions))}
	if view.GeneratedAt != nil {
		generated := view.GeneratedAt.UTC()
		core.GeneratedAt = &generated
	}
	for _, chapter := range view.Chapters {
		core.Chapters = append(core.Chapters, chapterBody{ID: chapter.ID, Title: chapter.Title, Summary: chapter.Summary, StartMs: chapter.StartMs, SceneID: chapter.SceneID})
	}
	for _, decision := range view.Decisions {
		core.Decisions = append(core.Decisions, decisionBody{ID: decision.ID, Text: decision.Text, AtMs: decision.AtMs, SegmentID: decision.SegmentID, SceneID: decision.SceneID})
	}
	return core
}

func notesOf(view domain.NotesView) notesBody {
	return notesBody{notesCore: notesCoreOf(view), Stale: view.Stale, Tasks: tasksOf(view.Tasks)}
}

func sharedNotesOf(view domain.NotesView) sharedNotesBody {
	body := sharedNotesBody{notesCore: notesCoreOf(view), Tasks: make([]sharedTaskBody, 0, len(view.Tasks))}
	for _, task := range view.Tasks {
		body.Tasks = append(body.Tasks, sharedTaskBody{taskCore: coreOf(task)})
	}
	return body
}

type highlightBody struct {
	Start int `json:"start"`
	End   int `json:"end"`
}

type hitBody struct {
	Kind       string          `json:"kind"`
	Meeting    meetingRef      `json:"meeting"`
	AtMs       int64           `json:"at_ms"`
	SegmentID  *int64          `json:"segment_id"`
	SceneID    *int64          `json:"scene_id"`
	Speaker    *speakerChip    `json:"speaker"`
	Text       string          `json:"text"`
	Highlights []highlightBody `json:"highlights"`
}

func idOrNil(id int64) *int64 {
	if id == 0 {
		return nil
	}
	return &id
}

func hitOf(hit search.Hit) hitBody {
	body := hitBody{
		Kind: string(hit.Hit.Kind), Meeting: refOf(hit.Meeting), AtMs: hit.Hit.AtMs, SegmentID: idOrNil(hit.Hit.SegmentID), SceneID: idOrNil(hit.Hit.SceneID),
		Text: hit.Hit.Text, Highlights: make([]highlightBody, 0, len(hit.Hit.Highlights)),
	}
	if hit.Speaker != nil {
		body.Speaker = &speakerChip{ID: hit.Speaker.ID, Number: hit.Speaker.Number, Label: hit.Speaker.Label()}
	}
	for _, highlight := range hit.Hit.Highlights {
		body.Highlights = append(body.Highlights, highlightBody{Start: highlight.Start, End: highlight.End})
	}
	return body
}

type clipBody struct {
	ID         int64     `json:"id"`
	Title      string    `json:"title"`
	StartMs    int64     `json:"start_ms"`
	EndMs      int64     `json:"end_ms"`
	Status     string    `json:"status"`
	Failure    *string   `json:"failure"`
	ShareToken *string   `json:"share_token"`
	CreatedAt  time.Time `json:"created_at"`
}

func clipOf(clip domain.Clip) clipBody {
	body := clipBody{ID: clip.ID, Title: clip.Title, StartMs: clip.StartMs, EndMs: clip.EndMs, Status: string(clip.Status), ShareToken: tokenOf(clip.ShareToken), CreatedAt: clip.CreatedAt.UTC()}
	if clip.Failure != "" {
		body.Failure = &clip.Failure
	}
	return body
}

type sharedClipBody struct {
	Title   string            `json:"title"`
	StartMs int64             `json:"start_ms"`
	EndMs   int64             `json:"end_ms"`
	Width   int               `json:"width"`
	Height  int               `json:"height"`
	Meeting sharedClipMeeting `json:"meeting"`
}

type sharedClipMeeting struct {
	Title      string    `json:"title"`
	RecordedAt time.Time `json:"recorded_at"`
}

func sharedClipOf(clip domain.Clip, origin domain.Meeting) sharedClipBody {
	width, height := origin.Width, origin.Height
	if !origin.HasVideo || width <= 0 || height <= 0 {
		width, height = audioClipWidth, audioClipHeight
	}
	return sharedClipBody{
		Title: clip.Title, StartMs: clip.StartMs, EndMs: clip.EndMs, Width: width, Height: height,
		Meeting: sharedClipMeeting{Title: origin.Title, RecordedAt: origin.RecordedAt.UTC()},
	}
}
