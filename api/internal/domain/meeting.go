package domain

import (
	"path"
	"strings"
	"time"
)

const (
	MeetingTitleMaxLength = 120
	LibraryPageSize       = 30
	defaultTitleFallback  = "Grabación"
)

var (
	ErrMeetingNotFound      = notFound("No encontramos esta reunión.").WithCode("meeting_not_found")
	ErrMeetingProcessing    = conflict("Esta reunión todavía se está procesando.").WithCode("meeting_processing")
	ErrMeetingNotFailed     = conflict("Esta reunión no ha fallado, no hay nada que reintentar.").WithCode("meeting_not_failed")
	ErrTranscriptNotReady   = conflict("La transcripción de esta reunión todavía no está lista.").WithCode("transcript_not_ready")
	ErrNotesUnavailable     = conflict("No se pueden regenerar las notas de esta reunión porque no tiene voz o no está lista.").WithCode("notes_unavailable")
	ErrMeetingTitleRequired = invalid("Escribe un título.").WithField("title")
	ErrMeetingTitleTooLong  = invalid("El título puede tener hasta 120 caracteres.").WithField("title")
	ErrSourceInvalid        = invalid("El origen de la grabación no es válido.").WithField("source")
)

var (
	ErrProcessingUnreadable = unavailable("No se pudo leer la grabación.")
	ErrProcessingNormalize  = unavailable("No se pudo preparar la grabación para reproducirla.")
	ErrProcessingDiarize    = unavailable("No se pudieron separar los hablantes.")
	ErrProcessingTranscribe = unavailable("No se pudo transcribir el audio.")
	ErrProcessingScenes     = unavailable("No se pudieron detectar las escenas.")
	ErrAIUnavailable        = unavailable("La IA no está disponible en este momento. Intenta de nuevo en unos minutos.").WithCode("ai_unavailable")
	ErrAIRefused            = unavailable("La IA rechazó el pedido.").WithCode("ai_unavailable")
	ErrAIInvalidResponse    = unavailable("La respuesta de la IA no cumple lo esperado.").WithCode("ai_unavailable")
)

type Source string

const (
	SourceUpload Source = "upload"
	SourceScreen Source = "screen"
	SourceCamera Source = "camera"
)

func (s Source) Valid() bool {
	return s == SourceUpload || s == SourceScreen || s == SourceCamera
}

type MeetingStatus string

const (
	MeetingStatusProcessing MeetingStatus = "processing"
	MeetingStatusReady      MeetingStatus = "ready"
	MeetingStatusFailed     MeetingStatus = "failed"
)

type Step string

const (
	StepPrepare        Step = "prepare"
	StepDiarize        Step = "diarize"
	StepTranscribe     Step = "transcribe"
	StepDetectScenes   Step = "detect_scenes"
	StepDescribeScenes Step = "describe_scenes"
	StepWriteNotes     Step = "write_notes"
	StepFollowUp       Step = "follow_up"
)

var stepOrder = []Step{StepPrepare, StepDiarize, StepTranscribe, StepDetectScenes, StepDescribeScenes, StepWriteNotes, StepFollowUp}

func (s Step) Valid() bool {
	return s.index() >= 0
}

func (s Step) index() int {
	for index, candidate := range stepOrder {
		if candidate == s {
			return index
		}
	}
	return -1
}

type Stage string

const (
	StagePrepare    Stage = "prepare"
	StageDiarize    Stage = "diarize"
	StageTranscribe Stage = "transcribe"
	StageScenes     Stage = "scenes"
	StageNotes      Stage = "notes"
)

var stageOrder = []Stage{StagePrepare, StageDiarize, StageTranscribe, StageScenes, StageNotes}

var stageOfStep = map[Step]Stage{
	StepPrepare:        StagePrepare,
	StepDiarize:        StageDiarize,
	StepTranscribe:     StageTranscribe,
	StepDetectScenes:   StageScenes,
	StepDescribeScenes: StageScenes,
	StepWriteNotes:     StageNotes,
	StepFollowUp:       StageNotes,
}

func (s Step) Stage() Stage {
	return stageOfStep[s]
}

type StageState string

const (
	StageStatePending StageState = "pending"
	StageStateRunning StageState = "running"
	StageStateDone    StageState = "done"
	StageStateSkipped StageState = "skipped"
	StageStateFailed  StageState = "failed"
)

type StageProgress struct {
	Name  Stage
	State StageState
}

type Meeting struct {
	ID                 int64
	AccountID          int64
	Title              string
	Source             Source
	RecordedAt         time.Time
	Status             MeetingStatus
	Step               Step
	Failure            string
	DurationMs         int64
	HasVideo           bool
	HasAudio           bool
	HasSpeech          *bool
	Width              int
	Height             int
	Waveform           []float64
	SpeechTurns        []SpeechTurn
	Summary            *string
	SuggestedQuestions []string
	NotesGeneratedAt   *time.Time
	TranscriptEditedAt *time.Time
	ShareToken         string
	CreatedAt          time.Time
	UpdatedAt          time.Time
}

type MeetingDraft struct {
	AccountID  int64
	Title      string
	Source     Source
	RecordedAt time.Time
	DurationMs int64
	HasVideo   bool
	HasAudio   bool
}

type Progress struct {
	Next      Step
	Media     *PreparedMedia
	Turns     *[]SpeechTurn
	HasSpeech *bool
}

type MeetingCursor struct {
	RecordedAt time.Time
	ID         int64
}

type Can struct {
	Retry           bool
	RegenerateNotes bool
	EditTranscript  bool
	CreateClip      bool
}

func NormalizeTitle(title string) (string, error) {
	cleaned := singleSpaced(title)
	switch {
	case cleaned == "" || hasControl(cleaned):
		return "", ErrMeetingTitleRequired
	case textLength(cleaned) > MeetingTitleMaxLength:
		return "", ErrMeetingTitleTooLong
	}
	return cleaned, nil
}

func TitleFromFilename(filename string) string {
	base := path.Base(strings.ReplaceAll(filename, "\\", "/"))
	name := strings.TrimSuffix(base, path.Ext(base))
	cleaned := truncateRunes(singleSpaced(name), MeetingTitleMaxLength)
	if cleaned == "" || cleaned == "." || hasControl(cleaned) {
		return defaultTitleFallback
	}
	return cleaned
}

func ResolveTitle(title, filename string) (string, error) {
	if cleanText(title) == "" {
		return TitleFromFilename(filename), nil
	}
	return NormalizeTitle(title)
}

func ResolveRecordedAt(tag string, uploadedAt time.Time) time.Time {
	for _, layout := range []string{time.RFC3339Nano, "2006-01-02T15:04:05.999999999", "2006-01-02 15:04:05"} {
		parsed, err := time.Parse(layout, strings.TrimSpace(tag))
		if err == nil && !parsed.After(uploadedAt) && parsed.Year() > 1970 {
			return parsed.UTC()
		}
	}
	return uploadedAt.UTC()
}

func (m Meeting) HasSpeechKnown() bool {
	return m.HasSpeech != nil
}

func (m Meeting) SpeechDetected() bool {
	return m.HasSpeech != nil && *m.HasSpeech
}

func (m Meeting) Applies(step Step) bool {
	switch step {
	case StepPrepare:
		return true
	case StepDiarize:
		return m.HasAudio
	case StepTranscribe, StepWriteNotes, StepFollowUp:
		return m.HasAudio && (m.HasSpeech == nil || *m.HasSpeech)
	case StepDetectScenes, StepDescribeScenes:
		return m.HasVideo
	}
	return false
}

func (m Meeting) FirstStep() Step {
	return StepPrepare
}

func (m Meeting) NextStep(after Step) Step {
	for _, candidate := range stepOrder[after.index()+1:] {
		if m.Applies(candidate) {
			return candidate
		}
	}
	return ""
}

func (m Meeting) stageApplies(stage Stage) bool {
	for _, step := range stepOrder {
		if step.Stage() == stage && m.Applies(step) {
			return true
		}
	}
	return false
}

func (m Meeting) Stages() []StageProgress {
	current := -1
	for index, stage := range stageOrder {
		if stage == m.Step.Stage() {
			current = index
		}
	}
	stages := make([]StageProgress, 0, len(stageOrder))
	for index, stage := range stageOrder {
		state := StageStateDone
		switch {
		case !m.stageApplies(stage):
			state = StageStateSkipped
		case m.Status == MeetingStatusReady:
		case index < current:
		case index > current:
			state = StageStatePending
		case m.Status == MeetingStatusFailed:
			state = StageStateFailed
		default:
			state = StageStateRunning
		}
		stages = append(stages, StageProgress{Name: stage, State: state})
	}
	return stages
}

func (m Meeting) TranscriptReady() bool {
	if !m.SpeechDetected() {
		return false
	}
	return m.Status == MeetingStatusReady || m.Step.index() > StepTranscribe.index()
}

func (m Meeting) NotesStale() bool {
	return m.TranscriptEditedAt != nil && m.NotesGeneratedAt != nil && m.TranscriptEditedAt.After(*m.NotesGeneratedAt)
}

func (m Meeting) Can() Can {
	editable := m.TranscriptReady() && m.Status != MeetingStatusProcessing
	return Can{
		Retry:           m.Status == MeetingStatusFailed,
		RegenerateNotes: m.Status == MeetingStatusReady && m.SpeechDetected(),
		EditTranscript:  editable,
		CreateClip:      editable,
	}
}

func (m Meeting) EnsureTranscriptEditable() error {
	if m.Status == MeetingStatusProcessing {
		return ErrMeetingProcessing
	}
	if !m.TranscriptReady() {
		return ErrTranscriptNotReady
	}
	return nil
}

func (m Meeting) EnsureCanRegenerate() error {
	switch {
	case m.Status == MeetingStatusProcessing:
		return ErrMeetingProcessing
	case !m.SpeechDetected() || m.Status != MeetingStatusReady:
		return ErrNotesUnavailable
	}
	return nil
}

func (m Meeting) EnsureCanRetry() error {
	if m.Status != MeetingStatusFailed {
		return ErrMeetingNotFailed
	}
	return nil
}

func (m Meeting) FailedStage() Stage {
	return m.Step.Stage()
}

func (m Meeting) Shared() bool {
	return m.ShareToken != ""
}
