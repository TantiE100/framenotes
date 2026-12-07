package rest

import (
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"strings"
	"time"

	"framenotes/api/internal/application/version"
	"framenotes/api/internal/domain"
	"framenotes/api/internal/platform/httpx"
)

const (
	uploadField       = "file"
	uploadTimeout     = 30 * time.Minute
	multipartOverhead = 1 << 20
	mediaCacheControl = "private, max-age=3600"
)

type transcriptSegmentResponse struct {
	StartMs int64  `json:"start_ms"`
	EndMs   int64  `json:"end_ms"`
	Text    string `json:"text"`
}

type VersionHandler struct {
	useCase *version.UseCase
}

func NewVersionHandler(useCase *version.UseCase) *VersionHandler {
	return &VersionHandler{useCase: useCase}
}

func versionNumber(r *http.Request) (int, error) {
	number, err := httpx.PathInt(r, "number", domain.ErrVersionNotFound)
	return int(number), err
}

func (h *VersionHandler) Upload(w http.ResponseWriter, r *http.Request) error {
	access := accessFrom(r.Context())
	if err := http.NewResponseController(w).SetReadDeadline(time.Now().Add(uploadTimeout)); err != nil {
		return fmt.Errorf("extend the read deadline: %w", err)
	}
	r.Body = http.MaxBytesReader(w, r.Body, domain.UploadMaxBytes+multipartOverhead)
	reader, err := r.MultipartReader()
	if err != nil {
		return domain.ErrUploadMissing
	}
	part, err := nextFile(reader)
	if err != nil {
		return err
	}
	uploaded, err := h.useCase.Upload(r.Context(), access, part)
	if err != nil {
		return err
	}
	return writeAccepted(w, publicLocation(fmt.Sprintf("/projects/%d/versions/%d", access.ProjectID, uploaded.Number)), newVersionResponse(uploaded))
}

func nextFile(reader *multipart.Reader) (*multipart.Part, error) {
	for {
		part, err := reader.NextPart()
		if err != nil {
			return nil, domain.ErrUploadMissing
		}
		if part.FormName() == uploadField && part.FileName() != "" {
			return part, nil
		}
	}
}

func (h *VersionHandler) Detail(w http.ResponseWriter, r *http.Request) error {
	number, err := versionNumber(r)
	if err != nil {
		return err
	}
	view, err := h.useCase.Detail(r.Context(), accessFrom(r.Context()), number)
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, newVersionDetailResponse(view))
}

func (h *VersionHandler) Decide(w http.ResponseWriter, r *http.Request) error {
	number, err := versionNumber(r)
	if err != nil {
		return err
	}
	var input struct {
		Decision string `json:"decision"`
		Author   string `json:"author"`
	}
	if err := httpx.DecodeJSON(r, &input); err != nil {
		return err
	}
	access := accessFrom(r.Context())
	if err := h.useCase.Decide(r.Context(), access, number, input.Author, domain.Decision(input.Decision)); err != nil {
		return err
	}
	view, err := h.useCase.Detail(r.Context(), access, number)
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, newVersionDetailResponse(view))
}

func (h *VersionHandler) Video(w http.ResponseWriter, r *http.Request) error {
	number, err := versionNumber(r)
	if err != nil {
		return err
	}
	path, err := h.useCase.Video(r.Context(), accessFrom(r.Context()), number)
	if err != nil {
		return err
	}
	return serveFile(w, r, path, "video.mp4")
}

func (h *VersionHandler) Poster(w http.ResponseWriter, r *http.Request) error {
	number, err := versionNumber(r)
	if err != nil {
		return err
	}
	path, err := h.useCase.Poster(r.Context(), accessFrom(r.Context()), number)
	if err != nil {
		return err
	}
	return serveFile(w, r, path, "poster.jpg")
}

func serveFile(w http.ResponseWriter, r *http.Request, path, name string) error {
	file, err := os.Open(path)
	if err != nil {
		return domain.ErrMediaMissing
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return fmt.Errorf("stat %s: %w", path, err)
	}
	w.Header().Set("Cache-Control", mediaCacheControl)
	http.ServeContent(w, r, name, info.ModTime(), file)
	return nil
}

func (h *VersionHandler) Transcript(w http.ResponseWriter, r *http.Request) error {
	segments, err := h.transcript(r)
	if err != nil {
		return err
	}
	return httpx.Items(w, mapAll(segments, func(segment domain.TranscriptSegment) transcriptSegmentResponse {
		return transcriptSegmentResponse{StartMs: segment.StartMs, EndMs: segment.EndMs, Text: segment.Text}
	}))
}

func (h *VersionHandler) Subtitles(w http.ResponseWriter, r *http.Request) error {
	segments, err := h.transcript(r)
	if err != nil {
		return err
	}
	w.Header().Set("Content-Type", "text/vtt; charset=utf-8")
	_, err = io.WriteString(w, webVTT(segments))
	return err
}

func (h *VersionHandler) transcript(r *http.Request) ([]domain.TranscriptSegment, error) {
	number, err := versionNumber(r)
	if err != nil {
		return nil, err
	}
	return h.useCase.Transcript(r.Context(), accessFrom(r.Context()), number)
}

func webVTT(segments []domain.TranscriptSegment) string {
	var document strings.Builder
	document.WriteString("WEBVTT\n\n")
	for _, segment := range segments {
		fmt.Fprintf(&document, "%s --> %s\n%s\n\n", cueTime(segment.StartMs), cueTime(segment.EndMs), escapeCue(segment.Text))
	}
	return document.String()
}

func cueTime(ms int64) string {
	return fmt.Sprintf("%02d:%02d:%02d.%03d", ms/3600000, ms/60000%60, ms/1000%60, ms%1000)
}
