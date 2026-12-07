package testsupport

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"framenotes/api/internal/domain"
)

var ErrInjected = errors.New("injected failure")

type Queue struct {
	mu   sync.Mutex
	Jobs []domain.Job
}

func (q *Queue) Enqueue(_ context.Context, job domain.Job) {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.Jobs = append(q.Jobs, job)
}

func (q *Queue) Take() []domain.Job {
	q.mu.Lock()
	defer q.mu.Unlock()
	taken := q.Jobs
	q.Jobs = nil
	return taken
}

type Hasher struct{}

func (Hasher) Hash(_ context.Context, password string) (string, error) {
	return "hash:" + password, nil
}

func (Hasher) Matches(_ context.Context, hash, password string) bool {
	return hash == "hash:"+password
}

type Processor struct {
	mu         sync.Mutex
	Info       domain.MediaInfo
	Prepared   domain.MediaInfo
	Scores     []domain.SceneScore
	Peaks      []float64
	Failures   map[string]error
	Calls      []string
	LastRender domain.ClipRender
}

func NewProcessor() *Processor {
	return &Processor{
		Info:     domain.MediaInfo{Container: "mov", DurationMs: 60000, HasVideo: true, HasAudio: true, Width: 1280, Height: 720, FrameRate: domain.FrameRate{Num: 30, Den: 1}, VideoCodec: "h264", PixelFormat: "yuv420p"},
		Prepared: domain.MediaInfo{DurationMs: 60000, Width: 1280, Height: 720},
		Peaks:    make([]float64, domain.WaveformPeaks),
		Failures: map[string]error{},
	}
}

func (p *Processor) enter(method string) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.Calls = append(p.Calls, method)
	return p.Failures[method]
}

func write(path string, content string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(content), 0o640)
}

func (p *Processor) Probe(_ context.Context, path string) (domain.MediaInfo, error) {
	if err := p.enter("Probe"); err != nil {
		return domain.MediaInfo{}, err
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if strings.HasSuffix(path, "media.mp4") {
		return p.Prepared, nil
	}
	return p.Info, nil
}

func (p *Processor) Normalize(_ context.Context, _, target string, _ domain.MediaInfo) error {
	if err := p.enter("Normalize"); err != nil {
		return err
	}
	return write(target, "media")
}

func (p *Processor) Poster(_ context.Context, _, target string, _ int64) error {
	if err := p.enter("Poster"); err != nil {
		return err
	}
	return write(target, "poster")
}

func (p *Processor) Waveform(_ context.Context, _ string, _ int) ([]float64, error) {
	if err := p.enter("Waveform"); err != nil {
		return nil, err
	}
	return p.Peaks, nil
}

func (p *Processor) ExtractAudio(_ context.Context, _, target string) error {
	if err := p.enter("ExtractAudio"); err != nil {
		return err
	}
	return write(target, "audio")
}

func (p *Processor) SceneScores(_ context.Context, _ string) ([]domain.SceneScore, error) {
	if err := p.enter("SceneScores"); err != nil {
		return nil, err
	}
	return p.Scores, nil
}

func (p *Processor) Frame(_ context.Context, _ string, _ int64, _ int, target string) error {
	if err := p.enter("Frame"); err != nil {
		return err
	}
	return write(target, "frame")
}

func (p *Processor) RenderClip(_ context.Context, render domain.ClipRender) error {
	if err := p.enter("RenderClip"); err != nil {
		return err
	}
	p.mu.Lock()
	p.LastRender = render
	p.mu.Unlock()
	return write(render.Target, "clip")
}

type Diarizer struct {
	Turns []domain.SpeechTurn
	Err   error
}

func (d *Diarizer) Diarize(context.Context, string) ([]domain.SpeechTurn, error) {
	return d.Turns, d.Err
}

type Transcriber struct {
	Words []domain.Word
	Err   error
}

func (t *Transcriber) Transcribe(context.Context, string) ([]domain.Word, error) {
	return t.Words, t.Err
}

type Describer struct {
	Err     error
	Batches []domain.SceneBatch
	Visible string
}

func (d *Describer) Describe(_ context.Context, batch domain.SceneBatch) ([]domain.SceneDescription, error) {
	d.Batches = append(d.Batches, batch)
	if d.Err != nil {
		return nil, d.Err
	}
	descriptions := make([]domain.SceneDescription, 0, len(batch.Scenes))
	for _, scene := range batch.Scenes {
		descriptions = append(descriptions, domain.SceneDescription{SceneID: scene.ID, Description: "Una diapositiva.", VisibleText: d.Visible})
	}
	return descriptions, nil
}

type Writer struct {
	Build  func(domain.NotesInput) domain.NotesDraft
	Draft  domain.NotesDraft
	Err    error
	Inputs []domain.NotesInput
}

func (w *Writer) Write(_ context.Context, input domain.NotesInput) (domain.NotesDraft, error) {
	w.Inputs = append(w.Inputs, input)
	if w.Build != nil && w.Err == nil {
		return w.Build(input), nil
	}
	return w.Draft, w.Err
}

type Finder struct {
	Build  func(domain.FollowUpInput) []domain.FollowUpDraft
	Drafts []domain.FollowUpDraft
	Err    error
	Inputs []domain.FollowUpInput
}

func (f *Finder) Find(_ context.Context, input domain.FollowUpInput) ([]domain.FollowUpDraft, error) {
	f.Inputs = append(f.Inputs, input)
	if f.Build != nil && f.Err == nil {
		return f.Build(input), nil
	}
	return f.Drafts, f.Err
}

type Answerer struct {
	Chunks []string
	Err    error
	Inputs []domain.AskInput
}

func (a *Answerer) Answer(_ context.Context, input domain.AskInput, emit func(string) error) error {
	a.Inputs = append(a.Inputs, input)
	for _, chunk := range a.Chunks {
		if err := emit(chunk); err != nil {
			return err
		}
	}
	return a.Err
}
