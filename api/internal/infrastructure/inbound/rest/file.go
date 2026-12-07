package rest

import (
	"errors"
	"fmt"
	"mime"
	"net/http"
	"os"
	"strconv"
	"strings"

	"framenotes/api/internal/domain"
	"framenotes/api/internal/platform/httpx"
)

const (
	videoType    = "video/mp4"
	imageType    = "image/jpeg"
	subtitleType = "text/vtt; charset=utf-8"
	imageCache   = "private, max-age=86400"
)

func serveFile(w http.ResponseWriter, r *http.Request, path, contentType, cache string) error {
	file, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return domain.ErrMediaMissing
	}
	if err != nil {
		return fmt.Errorf("open %s: %w", path, err)
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return fmt.Errorf("stat %s: %w", path, err)
	}
	w.Header().Set("Content-Type", contentType)
	if cache != "" {
		w.Header().Set("Cache-Control", cache)
	}
	http.ServeContent(w, r, "", info.ModTime(), file)
	return nil
}

func attachment(w http.ResponseWriter, r *http.Request, title string) {
	if r.URL.Query().Get("download") != "true" {
		return
	}
	disposition := mime.FormatMediaType("attachment", map[string]string{"filename": sanitizeName(title) + ".mp4"})
	if disposition != "" {
		w.Header().Set("Content-Disposition", disposition)
	}
}

func sanitizeName(title string) string {
	cleaned := strings.Map(func(r rune) rune {
		if r < 32 || strings.ContainsRune(`/\:*?"<>|`, r) {
			return '-'
		}
		return r
	}, title)
	if cleaned = strings.TrimSpace(cleaned); cleaned == "" {
		return "clip"
	}
	return cleaned
}

func (a *API) media(resolve resolver) httpx.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) error {
		current, err := resolve(r)
		if err != nil {
			return err
		}
		path, err := a.Meetings.Media(r.Context(), current)
		if err != nil {
			return err
		}
		return serveFile(w, r, path, videoType, "")
	}
}

func (a *API) poster(resolve resolver) httpx.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) error {
		current, err := resolve(r)
		if err != nil {
			return err
		}
		path, err := a.Meetings.Poster(r.Context(), current)
		if err != nil {
			return err
		}
		return serveFile(w, r, path, imageType, imageCache)
	}
}

func (a *API) sceneImage(resolve resolver, thumbnail bool) httpx.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) error {
		current, err := resolve(r)
		if err != nil {
			return err
		}
		sceneID, err := pathID(r, "sceneId", domain.ErrSceneNotFound)
		if err != nil {
			return err
		}
		path, err := a.Meetings.SceneFrame(r.Context(), current, sceneID, thumbnail)
		if err != nil {
			return err
		}
		return serveFile(w, r, path, imageType, imageCache)
	}
}

func (a *API) clipFile(w http.ResponseWriter, r *http.Request, clip domain.Clip) error {
	path, err := a.Clips.Video(r.Context(), clip)
	if err != nil {
		return err
	}
	attachment(w, r, clip.Title)
	return serveFile(w, r, path, videoType, "")
}

func vttClock(ms int64) string {
	ms = max(ms, 0)
	return fmt.Sprintf("%02d:%02d:%02d.%03d", ms/3600000, ms/60000%60, ms/1000%60, ms%1000)
}

var vttEscaper = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;")

func subtitlesOf(segments []domain.Segment, labels map[int64]string) string {
	var builder strings.Builder
	builder.WriteString("WEBVTT\n\n")
	for _, segment := range segments {
		builder.WriteString(vttClock(segment.StartMs))
		builder.WriteString(" --> ")
		builder.WriteString(vttClock(max(segment.EndMs, segment.StartMs+1)))
		builder.WriteString("\n<v ")
		builder.WriteString(vttEscaper.Replace(labels[segment.SpeakerID]))
		builder.WriteString(">")
		builder.WriteString(vttEscaper.Replace(strings.ReplaceAll(segment.Text, "\n", " ")))
		builder.WriteString("\n\n")
	}
	return builder.String()
}

func (a *API) subtitles(resolve resolver) httpx.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) error {
		current, err := resolve(r)
		if err != nil {
			return err
		}
		segments, err := a.Transcript.ListSegments(r.Context(), current)
		if err != nil {
			return err
		}
		speakers, err := a.Meetings.ListSpeakers(r.Context(), current)
		if err != nil {
			return err
		}
		body := subtitlesOf(segments, domain.SpeakerLabels(speakers))
		w.Header().Set("Content-Type", subtitleType)
		w.Header().Set("Content-Length", strconv.Itoa(len(body)))
		_, err = w.Write([]byte(body))
		return err
	}
}
