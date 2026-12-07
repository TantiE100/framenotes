package ports

import (
	"context"
	"io"

	"framenotes/api/internal/domain"
)

type MediaStore interface {
	SaveSource(ctx context.Context, versionID int64, source io.Reader) error
	SourcePath(versionID int64) string
	VideoPath(versionID int64) string
	PosterPath(versionID int64) string
	AudioPath(versionID int64) string
	FramePath(versionID int64, atMs int64) string
	Read(ctx context.Context, path string) ([]byte, error)
	Exists(ctx context.Context, path string) (bool, error)
	Remove(ctx context.Context, path string) error
	DeleteVersion(ctx context.Context, versionID int64) error
}

type MediaProcessor interface {
	Probe(ctx context.Context, path string) (domain.MediaInfo, error)
	Normalize(ctx context.Context, source, target string, info domain.MediaInfo) error
	Poster(ctx context.Context, video, target string, atMs int64) error
	Waveform(ctx context.Context, video string, peaks int) ([]float64, error)
	ExtractAudio(ctx context.Context, video, target string) error
	Frame(ctx context.Context, video string, atMs int64, target string) error
}

type Transcriber interface {
	Transcribe(ctx context.Context, audioPath string) ([]domain.TranscriptSegment, error)
}
