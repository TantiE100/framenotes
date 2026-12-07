package rest_test

import (
	"context"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"framenotes/api/internal/domain"
)

func (c *client) get(path string, headers ...string) result {
	c.h.t.Helper()
	return c.call(http.MethodGet, path, nil, headers...)
}

func TestMediaServesRanges(t *testing.T) {
	s := newScenario(t)
	url := s.meeting() + "/media"
	whole := s.c.get(url)
	if whole.status != http.StatusOK || whole.header.Get("Content-Type") != "video/mp4" || len(whole.body) != 200 || whole.header.Get("Accept-Ranges") != "bytes" {
		t.Fatalf("got %d %v", whole.status, whole.header)
	}
	part := s.c.get(url, "Range", "bytes=10-19")
	if part.status != http.StatusPartialContent || string(part.body) != "0123456789" || part.header.Get("Content-Range") != "bytes 10-19/200" {
		t.Fatalf("got %d %q %v", part.status, part.body, part.header)
	}
	if got := s.c.get(url, "Range", "bytes=500-600"); got.status != http.StatusRequestedRangeNotSatisfiable {
		t.Fatalf("got %d", got.status)
	}
}

func TestMediaIsMissingBeforePrepare(t *testing.T) {
	h := newHarness(t)
	c := h.client("203.0.113.30")
	c.signup("ana@example.com")
	pending := h.env.Uploaded(t, accountOfClient(c), "Pendiente", true, true)
	c.expect(http.MethodGet, path("meetings", pending.ID, "media"), nil, http.StatusNotFound, "media_missing")
	c.expect(http.MethodGet, path("meetings", pending.ID, "poster"), nil, http.StatusNotFound, "media_missing")
}

func TestPosterAndSceneImages(t *testing.T) {
	s := newScenario(t)
	poster := s.c.get(s.meeting() + "/poster")
	if poster.status != http.StatusOK || poster.header.Get("Content-Type") != "image/jpeg" || !strings.Contains(poster.header.Get("Cache-Control"), "max-age") {
		t.Fatalf("got %d %v", poster.status, poster.header)
	}
	scene := s.ready.Scenes[1].ID
	for _, kind := range []string{"image", "thumbnail"} {
		got := s.c.get(path("meetings", s.ready.Meeting.ID, "scenes", scene, kind))
		if got.status != http.StatusOK || got.header.Get("Content-Type") != "image/jpeg" {
			t.Fatalf("%s: got %d", kind, got.status)
		}
	}
	s.c.expect(http.MethodGet, path("meetings", s.ready.Meeting.ID, "scenes", 999999, "image"), nil, http.StatusNotFound, "scene_not_found")
	s.c.expect(http.MethodGet, path("meetings", s.ready.Meeting.ID, "scenes", "abc", "thumbnail"), nil, http.StatusNotFound, "scene_not_found")
	if err := os.Remove(s.h.env.Store.ScenePath(s.ready.Meeting.ID, scene)); err != nil {
		t.Fatal(err)
	}
	s.c.expect(http.MethodGet, path("meetings", s.ready.Meeting.ID, "scenes", scene, "image"), nil, http.StatusNotFound, "media_missing")
}

func TestAudioOnlyMeetingHasNoPoster(t *testing.T) {
	h := newHarness(t)
	c := h.client("203.0.113.31")
	c.signup("ana@example.com")
	audio := h.env.Uploaded(t, accountOfClient(c), "Audio", false, true)
	c.expect(http.MethodGet, path("meetings", audio.ID, "poster"), nil, http.StatusNotFound, "media_missing")
}

func TestScenesAreListedWithTheirDescriptions(t *testing.T) {
	s := newScenario(t)
	items := s.c.ok(http.MethodGet, s.meeting()+"/scenes", nil)["items"].([]any)
	if len(items) != 2 {
		t.Fatalf("items = %v", items)
	}
	second := items[1].(map[string]any)
	if second["description"] != "Diapositiva de ventas." || second["visible_text"] != "Ventas Q3: 1.240 unidades" {
		t.Fatalf("scene = %v", second)
	}
	if items[0].(map[string]any)["visible_text"] != nil {
		t.Fatalf("scene = %v", items[0])
	}
}

func TestTranscriptAndSubtitles(t *testing.T) {
	s := newScenario(t)
	items := s.c.ok(http.MethodGet, s.meeting()+"/transcript", nil)["items"].([]any)
	if len(items) != 3 {
		t.Fatalf("items = %v", items)
	}
	first := items[0].(map[string]any)
	if first["text"] != "Hola soy Lucía." || first["edited"] != false || len(first["words"].([]any)) != 3 {
		t.Fatalf("segment = %v", first)
	}
	vtt := s.c.get(s.meeting() + "/subtitles")
	text := string(vtt.body)
	if vtt.status != http.StatusOK || !strings.HasPrefix(vtt.header.Get("Content-Type"), "text/vtt") || !strings.HasPrefix(text, "WEBVTT\n\n") || !strings.Contains(text, "00:00:00.000 --> ") || !strings.Contains(text, "<v Hablante 1>Hola soy Lucía.") {
		t.Fatalf("vtt = %q", text)
	}
}

func TestTranscriptIsEmptyBeforeTranscribe(t *testing.T) {
	h := newHarness(t)
	c := h.client("203.0.113.32")
	c.signup("ana@example.com")
	pending := h.env.Uploaded(t, accountOfClient(c), "Pendiente", true, true)
	if items := c.ok(http.MethodGet, path("meetings", pending.ID, "transcript"), nil)["items"].([]any); len(items) != 0 {
		t.Fatalf("items = %v", items)
	}
	vtt := c.get(path("meetings", pending.ID, "subtitles"))
	if vtt.status != http.StatusOK || string(vtt.body) != "WEBVTT\n\n" {
		t.Fatalf("got %d %q", vtt.status, vtt.body)
	}
}

func TestCorrectingASegmentRenamesNothingButMarksNotesStale(t *testing.T) {
	s := newScenario(t)
	segment := s.ready.Segments[0].ID
	url := path("meetings", s.ready.Meeting.ID, "segments", segment)
	s.h.env.Now = s.h.env.Now.Add(time.Hour)
	got := s.c.ok(http.MethodPatch, url, map[string]string{"text": "Hola, soy Lucía Ríos."})
	if got["text"] != "Hola, soy Lucía Ríos." || got["edited"] != true || len(got["words"].([]any)) != 4 {
		t.Fatalf("segment = %v", got)
	}
	meeting := s.c.ok(http.MethodGet, s.meeting(), nil)
	if meeting["notes_stale"] != true {
		t.Fatalf("meeting = %v", meeting)
	}
	if notes := s.c.ok(http.MethodGet, s.meeting()+"/notes", nil); notes["stale"] != true {
		t.Fatalf("notes = %v", notes)
	}
	reassigned := s.c.ok(http.MethodPatch, url, map[string]int64{"speaker_id": s.ready.Speakers[1].ID})
	if reassigned["speaker_id"] != float64(s.ready.Speakers[1].ID) {
		t.Fatalf("segment = %v", reassigned)
	}
	s.c.expect(http.MethodPatch, url, `{}`, http.StatusBadRequest, "invalid_data")
	s.c.expect(http.MethodPatch, url, map[string]string{"text": strings.Repeat("a", 2001)}, http.StatusBadRequest, "invalid_data")
	s.c.expect(http.MethodPatch, path("meetings", s.ready.Meeting.ID, "segments", 999999), map[string]string{"text": "x"}, http.StatusNotFound, "segment_not_found")
	s.c.expect(http.MethodPatch, path("meetings", s.ready.Meeting.ID, "segments", "x"), map[string]string{"text": "x"}, http.StatusNotFound, "segment_not_found")
	s.c.expect(http.MethodPatch, url, map[string]int64{"speaker_id": 999999}, http.StatusNotFound, "speaker_not_found")
}

func TestEditingIsRefusedWhileProcessing(t *testing.T) {
	s := newScenario(t)
	if err := s.h.env.Meetings.Resume(context.Background(), s.ready.Meeting.ID, domain.StepWriteNotes); err != nil {
		t.Fatal(err)
	}
	s.c.expect(http.MethodPatch, path("meetings", s.ready.Meeting.ID, "segments", s.ready.Segments[0].ID), map[string]string{"text": "x"}, http.StatusConflict, "meeting_processing")
	s.c.expect(http.MethodPost, s.meeting()+"/speakers", nil, http.StatusConflict, "meeting_processing")
	s.c.expect(http.MethodPost, s.meeting()+"/notes/regenerate", nil, http.StatusConflict, "meeting_processing")
}

func TestSpeakersSuggestionsAndNames(t *testing.T) {
	s := newScenario(t)
	list := s.c.ok(http.MethodGet, s.meeting()+"/speakers", nil)["items"].([]any)
	first := list[0].(map[string]any)
	suggestions := first["suggestions"].([]any)
	if len(list) != 2 || first["label"] != "Hablante 1" || first["name"] != nil || len(suggestions) != 1 {
		t.Fatalf("speakers = %v", list)
	}
	speakerURL := path("meetings", s.ready.Meeting.ID, "speakers", int64(first["id"].(float64)))
	suggestion := suggestions[0].(map[string]any)
	accepted := s.c.ok(http.MethodPost, speakerURL+"/suggestions/"+path(int64(suggestion["id"].(float64)))[1:]+"/accept", nil)
	if accepted["name"] != "Lucía" || accepted["label"] != "Lucía" || len(accepted["suggestions"].([]any)) != 0 {
		t.Fatalf("speaker = %v", accepted)
	}
	notes := s.c.ok(http.MethodGet, s.meeting()+"/notes", nil)
	if !strings.Contains(notes["summary"].(string), "Lucía") || strings.Contains(notes["summary"].(string), "{{") {
		t.Fatalf("names are resolved on read: %v", notes["summary"])
	}
	renamed := s.c.ok(http.MethodPatch, speakerURL, map[string]any{"name": "Lucía Ríos"})
	if renamed["label"] != "Lucía Ríos" {
		t.Fatalf("speaker = %v", renamed)
	}
	cleared := s.c.ok(http.MethodPatch, speakerURL, map[string]any{"name": nil})
	if cleared["name"] != nil || cleared["label"] != "Hablante 1" {
		t.Fatalf("speaker = %v", cleared)
	}
	s.c.expect(http.MethodPatch, speakerURL, `{}`, http.StatusBadRequest, "invalid_data")
	s.c.expect(http.MethodPatch, speakerURL, map[string]any{"name": strings.Repeat("a", 61)}, http.StatusBadRequest, "invalid_data")
	s.c.expect(http.MethodPatch, path("meetings", s.ready.Meeting.ID, "speakers", 999999), map[string]any{"name": "x"}, http.StatusNotFound, "speaker_not_found")
	s.c.expect(http.MethodPatch, path("meetings", s.ready.Meeting.ID, "speakers", "x"), map[string]any{"name": "x"}, http.StatusNotFound, "speaker_not_found")
}

func TestDismissingASuggestion(t *testing.T) {
	s := newScenario(t)
	list := s.c.ok(http.MethodGet, s.meeting()+"/speakers", nil)["items"].([]any)
	second := list[1].(map[string]any)
	suggestion := second["suggestions"].([]any)[0].(map[string]any)
	url := path("meetings", s.ready.Meeting.ID, "speakers", int64(second["id"].(float64)), "suggestions", int64(suggestion["id"].(float64)))
	s.c.expect(http.MethodDelete, url, nil, http.StatusNoContent, "")
	s.c.expect(http.MethodDelete, url, nil, http.StatusNotFound, "suggestion_not_found")
	s.c.expect(http.MethodPost, url+"/accept", nil, http.StatusNotFound, "suggestion_not_found")
	s.c.expect(http.MethodDelete, path("meetings", s.ready.Meeting.ID, "speakers", int64(second["id"].(float64)), "suggestions", "x"), nil, http.StatusNotFound, "suggestion_not_found")
}

func TestCreateSpeaker(t *testing.T) {
	s := newScenario(t)
	got := s.c.call(http.MethodPost, s.meeting()+"/speakers", nil)
	body := got.json(t)
	if got.status != http.StatusCreated || body["number"] != float64(3) || body["label"] != "Hablante 3" || body["segment_count"] != float64(0) {
		t.Fatalf("got %d %s", got.status, got.body)
	}
	if !strings.HasPrefix(got.header.Get("Location"), "/api/meetings/") {
		t.Fatalf("location = %q", got.header.Get("Location"))
	}
}

func TestNotesCarryResolvedNamesTasksAndStructure(t *testing.T) {
	s := newScenario(t)
	notes := s.c.ok(http.MethodGet, s.meeting()+"/notes", nil)
	if notes["summary"] != "Hablaron Hablante 1 y Hablante 2 de las ventas." || notes["stale"] != false || notes["generated_at"] == nil {
		t.Fatalf("notes = %v", notes)
	}
	chapters := notes["chapters"].([]any)
	decisions := notes["decisions"].([]any)
	tasks := notes["tasks"].([]any)
	if len(chapters) != 2 || len(decisions) != 1 || len(tasks) != 1 {
		t.Fatalf("notes = %v", notes)
	}
	if decisions[0].(map[string]any)["text"] != "Hablante 1 seguirá con el plan." || chapters[1].(map[string]any)["scene_id"] == nil {
		t.Fatalf("notes = %v", notes)
	}
	task := tasks[0].(map[string]any)
	if task["due_on"] != "2026-12-15" || task["due_text"] != "el lunes" || task["owner"].(map[string]any)["label"] != "Hablante 1" || task["done"] != false || task["follow_ups"] == nil {
		t.Fatalf("task = %v", task)
	}
}

func TestRegenerateNotes(t *testing.T) {
	s := newScenario(t)
	got := s.c.call(http.MethodPost, s.meeting()+"/notes/regenerate", nil)
	if got.status != http.StatusAccepted || got.json(t)["status"] != "processing" || got.json(t)["stage"] != "notes" {
		t.Fatalf("got %d %s", got.status, got.body)
	}
	s.c.expect(http.MethodPost, s.meeting()+"/notes/regenerate", nil, http.StatusConflict, "meeting_processing")
}
