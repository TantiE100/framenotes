package testsupport

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"sync"

	"framenotes/api/internal/domain"
)

type Media struct {
	Failures
	mu      sync.Mutex
	files   map[string][]byte
	discard bool
}

func NewMedia() *Media {
	return &Media{files: map[string][]byte{}}
}

func versionPrefix(versionID int64) string {
	return fmt.Sprintf("/media/versions/%d/", versionID)
}

func (m *Media) SourcePath(versionID int64) string { return versionPrefix(versionID) + "source" }
func (m *Media) VideoPath(versionID int64) string  { return versionPrefix(versionID) + "video.mp4" }
func (m *Media) PosterPath(versionID int64) string { return versionPrefix(versionID) + "poster.jpg" }
func (m *Media) AudioPath(versionID int64) string  { return versionPrefix(versionID) + "audio.wav" }
func (m *Media) FramePath(versionID int64, atMs int64) string {
	return fmt.Sprintf("%sframes/%d.jpg", versionPrefix(versionID), atMs)
}

func (m *Media) Put(path string, content []byte) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.files[path] = slices.Clone(content)
}

func (m *Media) Has(path string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	_, found := m.files[path]
	return found
}

func (m *Media) Paths() []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	paths := make([]string, 0, len(m.files))
	for path := range m.files {
		paths = append(paths, path)
	}
	slices.Sort(paths)
	return paths
}

func (m *Media) SaveSource(_ context.Context, versionID int64, source io.Reader) error {
	if err := m.check("SaveSource"); err != nil {
		return err
	}
	m.mu.Lock()
	discard := m.discard
	m.mu.Unlock()
	if discard {
		if _, err := io.Copy(io.Discard, source); err != nil {
			return fmt.Errorf("read source: %w", err)
		}
		m.Put(m.SourcePath(versionID), nil)
		return nil
	}
	content, err := io.ReadAll(source)
	if err != nil {
		return fmt.Errorf("read source: %w", err)
	}
	m.Put(m.SourcePath(versionID), content)
	return nil
}

func (m *Media) Read(_ context.Context, path string) ([]byte, error) {
	if err := m.check("Read"); err != nil {
		return nil, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	content, found := m.files[path]
	if !found {
		return nil, fmt.Errorf("read %s: %w", path, os.ErrNotExist)
	}
	return slices.Clone(content), nil
}

func (m *Media) Exists(_ context.Context, path string) (bool, error) {
	if err := m.check("Exists"); err != nil {
		return false, err
	}
	return m.Has(path), nil
}

func (m *Media) Remove(_ context.Context, path string) error {
	if err := m.check("Remove"); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.files, path)
	return nil
}

func (m *Media) DeleteVersion(_ context.Context, versionID int64) error {
	if err := m.check("DeleteVersion"); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	for path := range m.files {
		if strings.HasPrefix(path, versionPrefix(versionID)) {
			delete(m.files, path)
		}
	}
	return nil
}

var ErrMissingFile = errors.New("file does not exist")

type Processor struct {
	Failures
	media      *Media
	Source     domain.MediaInfo
	Normalized *domain.MediaInfo
	Peaks      []float64
}

func ValidInfo() domain.MediaInfo {
	return domain.MediaInfo{
		Container: "mov,mp4,m4a,3gp,3g2,mj2", VideoCodec: "h264", PixelFormat: "yuv420p",
		DurationMs: 10000, FrameRate: domain.FrameRate{Num: 30, Den: 1}, Width: 1920, Height: 1080, HasVideo: true, HasAudio: true,
	}
}

func NewProcessor(media *Media) *Processor {
	return &Processor{media: media, Source: ValidInfo()}
}

func (p *Processor) requireFile(path string) error {
	if !p.media.Has(path) {
		return fmt.Errorf("%s: %w", path, ErrMissingFile)
	}
	return nil
}

func (p *Processor) Probe(_ context.Context, path string) (domain.MediaInfo, error) {
	if err := p.check("Probe"); err != nil {
		return domain.MediaInfo{}, err
	}
	if err := p.requireFile(path); err != nil {
		return domain.MediaInfo{}, err
	}
	if !strings.HasSuffix(path, "/source") && p.Normalized != nil {
		return *p.Normalized, nil
	}
	return p.Source, nil
}

func (p *Processor) Normalize(_ context.Context, source, target string, _ domain.MediaInfo) error {
	if err := p.check("Normalize"); err != nil {
		return err
	}
	if err := p.requireFile(source); err != nil {
		return err
	}
	p.media.Put(target, []byte("normalized"))
	return nil
}

func (p *Processor) Poster(_ context.Context, video, target string, atMs int64) error {
	if err := p.check("Poster"); err != nil {
		return err
	}
	if err := p.requireFile(video); err != nil {
		return err
	}
	p.media.Put(target, []byte(fmt.Sprintf("poster@%d", atMs)))
	return nil
}

func (p *Processor) Waveform(_ context.Context, video string, peaks int) ([]float64, error) {
	if err := p.check("Waveform"); err != nil {
		return nil, err
	}
	if err := p.requireFile(video); err != nil {
		return nil, err
	}
	if p.Peaks != nil {
		return slices.Clone(p.Peaks), nil
	}
	generated := make([]float64, peaks)
	for i := range generated {
		generated[i] = float64(i%10) / 10
	}
	return generated, nil
}

func (p *Processor) ExtractAudio(_ context.Context, video, target string) error {
	if err := p.check("ExtractAudio"); err != nil {
		return err
	}
	if err := p.requireFile(video); err != nil {
		return err
	}
	p.media.Put(target, []byte("audio"))
	return nil
}

func (p *Processor) Frame(_ context.Context, video string, atMs int64, target string) error {
	if err := p.check("Frame"); err != nil {
		return err
	}
	if err := p.requireFile(video); err != nil {
		return err
	}
	p.media.Put(target, []byte(fmt.Sprintf("frame@%d from %s", atMs, video)))
	return nil
}

type Transcriber struct {
	Failures
	media    *Media
	Segments []domain.TranscriptSegment
	calls    int
	mu       sync.Mutex
}

func NewTranscriber(media *Media) *Transcriber {
	return &Transcriber{media: media, Segments: []domain.TranscriptSegment{
		{StartMs: 0, EndMs: 2000, Text: "Bienvenidos a nuestro spot."},
		{StartMs: 2000, EndMs: 4500, Text: "La mejor música para tu verano."},
	}}
}

func (t *Transcriber) Transcribe(_ context.Context, audioPath string) ([]domain.TranscriptSegment, error) {
	t.mu.Lock()
	t.calls++
	t.mu.Unlock()
	if err := t.check("Transcribe"); err != nil {
		return nil, err
	}
	if !t.media.Has(audioPath) {
		return nil, fmt.Errorf("%s: %w", audioPath, ErrMissingFile)
	}
	return slices.Clone(t.Segments), nil
}

func (t *Transcriber) Calls() int {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.calls
}

func Bytes(text string) io.Reader {
	return bytes.NewReader([]byte(text))
}

func (m *Media) DiscardUploads() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.discard = true
}
