package domain

import (
	"strconv"
	"time"
)

const (
	SummaryMaxLength           = 1500
	ChaptersMax                = 20
	ChapterTitleMaxLength      = 80
	ChapterSummaryMaxLength    = 300
	DecisionsMax               = 30
	DecisionTextMaxLength      = 300
	TasksMax                   = 30
	TaskTextMaxLength          = 200
	TaskOwnerMaxLength         = 60
	TaskDueTextMaxLength       = 60
	SuggestedQuestionsMax      = 3
	SuggestedQuestionMaxLength = 120
	dateLayout                 = "2006-01-02"
)

type Chapter struct {
	ID        int64
	MeetingID int64
	Position  int
	Title     string
	Summary   string
	SegmentID int64
	SceneID   *int64
	StartMs   int64
}

type Decision struct {
	ID        int64
	MeetingID int64
	Text      string
	SegmentID *int64
	SceneID   *int64
	AtMs      int64
	CreatedAt time.Time
}

type ChapterDraft struct {
	Title     string
	Summary   string
	SegmentID int64
	SceneID   *int64
}

type DecisionDraft struct {
	Text      string
	SegmentID *int64
	SceneID   *int64
}

type TaskDraft struct {
	Text           string
	OwnerSpeakerID *int64
	OwnerName      string
	DueOn          string
	DueText        string
	SegmentID      *int64
	SceneID        *int64
}

type SuggestionDraft struct {
	SpeakerID int64
	Name      string
	SegmentID int64
}

type NotesDraft struct {
	Summary     string
	Chapters    []ChapterDraft
	Decisions   []DecisionDraft
	Tasks       []TaskDraft
	Suggestions []SuggestionDraft
	Questions   []string
}

type NotesContext struct {
	SegmentStarts map[int64]int64
	SceneIDs      map[int64]bool
	SpeakerIDs    map[int64]bool
	Dismissed     map[int64][]string
}

type Notes struct {
	Summary     string
	Chapters    []Chapter
	Decisions   []Decision
	Tasks       []Task
	Suggestions []SpeakerSuggestion
	Questions   []string
}

type Discard struct {
	Kind   string
	Reason string
}

type NotesView struct {
	Summary     *string
	GeneratedAt *time.Time
	Stale       bool
	Chapters    []Chapter
	Decisions   []Decision
	Tasks       []TaskView
}

func sizeOK(text string, limit int) bool {
	length := textLength(text)
	return length >= 1 && length <= limit
}

func knownSegment(id *int64, context NotesContext) *int64 {
	if id == nil {
		return nil
	}
	if _, found := context.SegmentStarts[*id]; !found {
		return nil
	}
	return id
}

func knownScene(id *int64, context NotesContext) *int64 {
	if id == nil || !context.SceneIDs[*id] {
		return nil
	}
	return id
}

func ValidateNotes(draft NotesDraft, context NotesContext) (Notes, []Discard, error) {
	summary := cleanText(draft.Summary)
	if !sizeOK(summary, SummaryMaxLength) || !MarkersKnown(summary, context.SpeakerIDs) {
		return Notes{}, nil, ErrAIInvalidResponse
	}
	if len(draft.Chapters) > ChaptersMax || len(draft.Decisions) > DecisionsMax || len(draft.Tasks) > TasksMax || len(draft.Questions) > SuggestedQuestionsMax {
		return Notes{}, nil, ErrAIInvalidResponse
	}
	notes := Notes{Summary: summary}
	var discards []Discard
	chapters, dropped, err := validateChapters(draft.Chapters, context)
	if err != nil {
		return Notes{}, nil, err
	}
	notes.Chapters, discards = chapters, append(discards, dropped...)
	for _, item := range draft.Decisions {
		decision, ok, err := validateDecision(item, context)
		if err != nil {
			return Notes{}, nil, err
		}
		if !ok {
			discards = append(discards, Discard{Kind: "decision", Reason: "no backing or unknown speaker"})
			continue
		}
		notes.Decisions = append(notes.Decisions, decision)
	}
	for _, item := range draft.Tasks {
		task, ok, err := validateTask(item, context)
		if err != nil {
			return Notes{}, nil, err
		}
		if !ok {
			discards = append(discards, Discard{Kind: "task", Reason: "no backing or unknown speaker"})
			continue
		}
		notes.Tasks = append(notes.Tasks, task)
	}
	suggestions, dropped, err := validateSuggestions(draft.Suggestions, context)
	if err != nil {
		return Notes{}, nil, err
	}
	notes.Suggestions, discards = suggestions, append(discards, dropped...)
	for _, question := range draft.Questions {
		cleaned := singleSpaced(question)
		if !sizeOK(cleaned, SuggestedQuestionMaxLength) {
			return Notes{}, nil, ErrAIInvalidResponse
		}
		notes.Questions = append(notes.Questions, cleaned)
	}
	return notes, discards, nil
}

func validateChapters(drafts []ChapterDraft, context NotesContext) ([]Chapter, []Discard, error) {
	var chapters []Chapter
	var discards []Discard
	starts := map[int64]bool{}
	for _, draft := range drafts {
		title, summary := singleSpaced(draft.Title), singleSpaced(draft.Summary)
		if !sizeOK(title, ChapterTitleMaxLength) || !sizeOK(summary, ChapterSummaryMaxLength) {
			return nil, nil, ErrAIInvalidResponse
		}
		start, found := context.SegmentStarts[draft.SegmentID]
		switch {
		case !found:
			discards = append(discards, Discard{Kind: "chapter", Reason: "unknown segment"})
			continue
		case !MarkersKnown(title+summary, context.SpeakerIDs):
			discards = append(discards, Discard{Kind: "chapter", Reason: "unknown speaker"})
			continue
		case starts[start]:
			discards = append(discards, Discard{Kind: "chapter", Reason: "same start as another chapter"})
			continue
		}
		starts[start] = true
		chapters = append(chapters, Chapter{Title: title, Summary: summary, SegmentID: draft.SegmentID, SceneID: knownScene(draft.SceneID, context), StartMs: start})
	}
	sortChapters(chapters)
	for index := range chapters {
		chapters[index].Position = index + 1
	}
	return chapters, discards, nil
}

func sortChapters(chapters []Chapter) {
	for index := 1; index < len(chapters); index++ {
		for cursor := index; cursor > 0 && chapters[cursor].StartMs < chapters[cursor-1].StartMs; cursor-- {
			chapters[cursor], chapters[cursor-1] = chapters[cursor-1], chapters[cursor]
		}
	}
}

func validateDecision(draft DecisionDraft, context NotesContext) (Decision, bool, error) {
	text := singleSpaced(draft.Text)
	if !sizeOK(text, DecisionTextMaxLength) {
		return Decision{}, false, ErrAIInvalidResponse
	}
	segment, scene := knownSegment(draft.SegmentID, context), knownScene(draft.SceneID, context)
	if (segment == nil && scene == nil) || !MarkersKnown(text, context.SpeakerIDs) {
		return Decision{}, false, nil
	}
	return Decision{Text: text, SegmentID: segment, SceneID: scene}, true, nil
}

func validateTask(draft TaskDraft, context NotesContext) (Task, bool, error) {
	text, owner, dueText := singleSpaced(draft.Text), singleSpaced(draft.OwnerName), singleSpaced(draft.DueText)
	if !sizeOK(text, TaskTextMaxLength) || textLength(owner) > TaskOwnerMaxLength || textLength(dueText) > TaskDueTextMaxLength {
		return Task{}, false, ErrAIInvalidResponse
	}
	segment, scene := knownSegment(draft.SegmentID, context), knownScene(draft.SceneID, context)
	if (segment == nil && scene == nil) || !MarkersKnown(text, context.SpeakerIDs) {
		return Task{}, false, nil
	}
	task := Task{Text: text, OwnerName: owner, DueText: dueText, SegmentID: segment, SceneID: scene}
	if draft.OwnerSpeakerID != nil && context.SpeakerIDs[*draft.OwnerSpeakerID] {
		task.OwnerSpeakerID = draft.OwnerSpeakerID
		task.OwnerName = ""
	}
	if parsed, err := time.Parse(dateLayout, draft.DueOn); err == nil {
		task.DueOn = &parsed
	}
	return task, true, nil
}

func validateSuggestions(drafts []SuggestionDraft, context NotesContext) ([]SpeakerSuggestion, []Discard, error) {
	var suggestions []SpeakerSuggestion
	var discards []Discard
	seen := map[string]bool{}
	for _, draft := range drafts {
		name := singleSpaced(draft.Name)
		if textLength(name) > SpeakerNameMaxLength {
			return nil, nil, ErrAIInvalidResponse
		}
		folded := Fold(name)
		key := folded + "|" + strconv.FormatInt(draft.SpeakerID, 10)
		start, segmentKnown := context.SegmentStarts[draft.SegmentID]
		switch {
		case name == "" || hasControl(name):
			discards = append(discards, Discard{Kind: "suggestion", Reason: "empty name"})
		case !context.SpeakerIDs[draft.SpeakerID] || !segmentKnown:
			discards = append(discards, Discard{Kind: "suggestion", Reason: "unknown speaker or segment"})
		case containsFolded(context.Dismissed[draft.SpeakerID], folded):
			discards = append(discards, Discard{Kind: "suggestion", Reason: "dismissed before"})
		case seen[key]:
			discards = append(discards, Discard{Kind: "suggestion", Reason: "repeated"})
		default:
			seen[key] = true
			suggestions = append(suggestions, SpeakerSuggestion{SpeakerID: draft.SpeakerID, SegmentID: draft.SegmentID, Name: name, Status: SuggestionStatusPending, AtMs: start})
		}
	}
	return suggestions, discards, nil
}

func containsFolded(names []string, folded string) bool {
	for _, name := range names {
		if name == folded {
			return true
		}
	}
	return false
}
