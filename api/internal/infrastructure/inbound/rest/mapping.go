package rest

import (
	"net/http"
	"strings"
	"time"

	"framenotes/api/internal/domain"
	"framenotes/api/internal/platform/httpx"
)

const publicPathPrefix = "/api"

var uploadFormats = []string{"mp4", "mov"}

func publicLocation(path string) string {
	return publicPathPrefix + path
}

func mapAll[T, R any](items []T, mapper func(T) R) []R {
	mapped := make([]R, 0, len(items))
	for _, item := range items {
		mapped = append(mapped, mapper(item))
	}
	return mapped
}

func nullable[T comparable](value T) *T {
	var zero T
	if value == zero {
		return nil
	}
	return &value
}

type frameRateResponse struct {
	Num int `json:"num"`
	Den int `json:"den"`
}

type mediaResponse struct {
	DurationMs int64             `json:"duration_ms"`
	FrameRate  frameRateResponse `json:"frame_rate"`
	Width      int               `json:"width"`
	Height     int               `json:"height"`
	HasAudio   bool              `json:"has_audio"`
}

type versionResponse struct {
	Number      int            `json:"number"`
	Status      string         `json:"status"`
	Failure     *string        `json:"failure"`
	Media       *mediaResponse `json:"media"`
	Decision    *string        `json:"decision"`
	DecidedBy   *string        `json:"decided_by"`
	DecidedAt   *time.Time     `json:"decided_at"`
	TasksStatus *string        `json:"tasks_status"`
	CreatedAt   time.Time      `json:"created_at"`
	ReadyAt     *time.Time     `json:"ready_at"`
}

func newVersionResponse(version domain.Version) versionResponse {
	response := versionResponse{
		Number:      version.Number,
		Status:      string(version.Status),
		Failure:     nullable(version.Failure),
		Decision:    nullable(string(version.Decision)),
		DecidedBy:   nullable(version.DecidedBy),
		DecidedAt:   version.DecidedAt,
		TasksStatus: nullable(string(version.TasksStatus)),
		CreatedAt:   version.CreatedAt,
		ReadyAt:     version.ReadyAt,
	}
	if version.Status == domain.VersionStatusReady {
		response.Media = &mediaResponse{
			DurationMs: version.Media.DurationMs,
			FrameRate:  frameRateResponse{Num: version.Media.FrameRate.Num, Den: version.Media.FrameRate.Den},
			Width:      version.Media.Width,
			Height:     version.Media.Height,
			HasAudio:   version.Media.HasAudio,
		}
	}
	return response
}

type permissionsResponse struct {
	Upload         bool `json:"upload"`
	Comment        bool `json:"comment"`
	RequestChanges bool `json:"request_changes"`
	Approve        bool `json:"approve"`
	Confirm        bool `json:"confirm"`
	RetryTasks     bool `json:"retry_tasks"`
}

type versionDetailResponse struct {
	versionResponse
	Waveform    []float64           `json:"waveform"`
	IsLatest    bool                `json:"is_latest"`
	NewComments int                 `json:"new_comments"`
	OpenTasks   int                 `json:"open_tasks"`
	Can         permissionsResponse `json:"can"`
}

func newVersionDetailResponse(view domain.VersionView) versionDetailResponse {
	detail := view.Detail
	waveform := detail.Version.Waveform
	if waveform == nil {
		waveform = []float64{}
	}
	return versionDetailResponse{
		versionResponse: newVersionResponse(detail.Version),
		Waveform:        waveform,
		IsLatest:        detail.IsLatest,
		NewComments:     detail.NewComments,
		OpenTasks:       detail.OpenTasks,
		Can: permissionsResponse{
			Upload:         view.Upload,
			Comment:        detail.Permissions.Comment,
			RequestChanges: detail.Permissions.RequestChanges,
			Approve:        detail.Permissions.Approve,
			Confirm:        detail.Permissions.Confirm,
			RetryTasks:     detail.Permissions.RetryTasks,
		},
	}
}

type pointResponse struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

type strokeResponse struct {
	Tool   string          `json:"tool"`
	Points []pointResponse `json:"points"`
}

func newDrawingResponse(drawing []domain.Stroke) []strokeResponse {
	return mapAll(drawing, func(stroke domain.Stroke) strokeResponse {
		return strokeResponse{Tool: string(stroke.Tool), Points: mapAll(stroke.Points, func(point domain.Point) pointResponse {
			return pointResponse{X: point.X, Y: point.Y}
		})}
	})
}

func (s strokeResponse) stroke() domain.Stroke {
	return domain.Stroke{Tool: domain.DrawingTool(s.Tool), Points: mapAll(s.Points, func(point pointResponse) domain.Point {
		return domain.Point{X: point.X, Y: point.Y}
	})}
}

func drawingFrom(strokes []strokeResponse) []domain.Stroke {
	return mapAll(strokes, strokeResponse.stroke)
}

func writeAccepted(w http.ResponseWriter, location string, value any) error {
	w.Header().Set("Location", location)
	return httpx.JSON(w, http.StatusAccepted, value)
}

func escapeCue(text string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;").Replace(text)
}
