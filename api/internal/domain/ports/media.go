package ports

import (
	"context"
	"io"

	"framenotes/api/internal/domain"
)

type MediaStore interface {
	SaveUpload(ctx context.Context, source io.Reader) (string, error)
	AdoptUpload(ctx context.Context, uploadPath string, meetingID int64, extension string) error
	DiscardUpload(ctx context.Context, uploadPath string) error
	CleanUploads(ctx context.Context) error
	SourcePath(ctx context.Context, meetingID int64) (string, error)
	MediaPath(meetingID int64) string
	PosterPath(meetingID int64) string
	AudioPath(meetingID int64) string
	ScenePath(meetingID, sceneID int64) string
	SceneThumbnailPath(meetingID, sceneID int64) string
	ClipPath(meetingID, clipID int64) string
	Read(ctx context.Context, path string) ([]byte, error)
	Exists(ctx context.Context, path string) (bool, error)
	Remove(ctx context.Context, path string) error
	RemoveScenes(ctx context.Context, meetingID int64) error
	DeleteMeeting(ctx context.Context, meetingID int64) error
	DeleteClip(ctx context.Context, meetingID, clipID int64) error
}

type MediaProcessor interface {
	Probe(ctx context.Context, path string) (domain.MediaInfo, error)
	Normalize(ctx context.Context, source, target string, info domain.MediaInfo) error
	Poster(ctx context.Context, media, target string, atMs int64) error
	Waveform(ctx context.Context, media string, peaks int) ([]float64, error)
	ExtractAudio(ctx context.Context, media, target string) error
	SceneScores(ctx context.Context, media string) ([]domain.SceneScore, error)
	Frame(ctx context.Context, media string, atMs int64, width int, target string) error
	RenderClip(ctx context.Context, render domain.ClipRender) error
}

type Diarizer interface {
	Diarize(ctx context.Context, audioPath string) ([]domain.SpeechTurn, error)
}

type Transcriber interface {
	Transcribe(ctx context.Context, audioPath string) ([]domain.Word, error)
}
