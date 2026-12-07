package rest_test

import (
	"context"
	"net/http"
	"os"
	"strings"
	"testing"
)

func (s scenario) clipInput(title string) map[string]any {
	return map[string]any{
		"title": title,
		"start": map[string]any{"segment_id": s.ready.Segments[0].ID, "word": 0},
		"end":   map[string]any{"segment_id": s.ready.Segments[2].ID, "word": 6},
	}
}

func (s scenario) readyClip(t *testing.T) (int64, string) {
	t.Helper()
	got := s.c.call(http.MethodPost, s.meeting()+"/clips", s.clipInput("Las ventas"))
	if got.status != http.StatusAccepted {
		t.Fatalf("got %d %s", got.status, got.body)
	}
	id := int64(got.json(t)["id"].(float64))
	if err := s.h.env.Clips.MarkReady(context.Background(), id, s.h.env.Now); err != nil {
		t.Fatal(err)
	}
	file := s.h.env.Store.ClipPath(s.ready.Meeting.ID, id)
	if err := os.MkdirAll(file[:strings.LastIndex(file, "/")], 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte(strings.Repeat("abcdefghij", 10)), 0o640); err != nil {
		t.Fatal(err)
	}
	return id, path("meetings", s.ready.Meeting.ID, "clips", id)
}

func TestClipLifecycle(t *testing.T) {
	s := newScenario(t)
	got := s.c.call(http.MethodPost, s.meeting()+"/clips", s.clipInput("  Las ventas "))
	body := got.json(t)
	if got.status != http.StatusAccepted || body["status"] != "processing" || body["title"] != "Las ventas" || body["failure"] != nil || body["share_token"] != nil {
		t.Fatalf("got %d %s", got.status, got.body)
	}
	id := int64(body["id"].(float64))
	url := path("meetings", s.ready.Meeting.ID, "clips", id)
	if got.header.Get("Location") != "/api/"+url[1:] {
		t.Fatalf("location = %q", got.header.Get("Location"))
	}
	s.c.expect(http.MethodGet, url+"/video", nil, http.StatusConflict, "clip_not_ready")
	s.c.expect(http.MethodPut, url+"/share", map[string]bool{"enabled": true}, http.StatusConflict, "clip_not_ready")
	list := s.c.ok(http.MethodGet, s.meeting()+"/clips", nil)["items"].([]any)
	if len(list) != 1 {
		t.Fatalf("list = %v", list)
	}
	if err := s.h.env.Clips.MarkFailed(context.Background(), id, "No se pudo generar el clip."); err != nil {
		t.Fatal(err)
	}
	failed := s.c.ok(http.MethodGet, url, nil)
	if failed["status"] != "failed" || failed["failure"] != "No se pudo generar el clip." {
		t.Fatalf("clip = %v", failed)
	}
	s.c.expect(http.MethodDelete, url, nil, http.StatusNoContent, "")
	s.c.expect(http.MethodGet, url, nil, http.StatusNotFound, "clip_not_found")
	s.c.expect(http.MethodDelete, url, nil, http.StatusNotFound, "clip_not_found")
}

func TestClipRejections(t *testing.T) {
	s := newScenario(t)
	bound := func(segment int64, word int) map[string]any {
		return map[string]any{"segment_id": segment, "word": word}
	}
	cases := []struct {
		name  string
		input any
		field string
	}{
		{"title", map[string]any{"title": " ", "start": bound(s.ready.Segments[0].ID, 0), "end": bound(s.ready.Segments[2].ID, 6)}, "title"},
		{"start", map[string]any{"title": "x", "start": bound(999999, 0), "end": bound(s.ready.Segments[2].ID, 6)}, "start"},
		{"end", map[string]any{"title": "x", "start": bound(s.ready.Segments[0].ID, 0), "end": bound(s.ready.Segments[2].ID, 99)}, "end"},
		{"order", map[string]any{"title": "x", "start": bound(s.ready.Segments[2].ID, 6), "end": bound(s.ready.Segments[0].ID, 0)}, "end"},
		{"too short", map[string]any{"title": "x", "start": bound(s.ready.Segments[0].ID, 0), "end": bound(s.ready.Segments[0].ID, 1)}, "end"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := s.c.expect(http.MethodPost, s.meeting()+"/clips", tc.input, http.StatusBadRequest, "invalid_data")
			if got.json(t)["field"] != tc.field {
				t.Fatalf("body = %s", got.body)
			}
		})
	}
	s.c.expect(http.MethodPost, s.meeting()+"/clips", `{"title":"x"}`, http.StatusBadRequest, "invalid_data")
	s.c.expect(http.MethodGet, path("meetings", s.ready.Meeting.ID, "clips", "abc"), nil, http.StatusNotFound, "clip_not_found")
	s.c.expect(http.MethodPut, path("meetings", s.ready.Meeting.ID, "clips", 1, "share"), `{}`, http.StatusBadRequest, "invalid_data")
}

func TestClipsAreLimitedTo30PerHour(t *testing.T) {
	s := newScenario(t)
	for range 30 {
		if got := s.c.call(http.MethodPost, s.meeting()+"/clips", s.clipInput("Clip")); got.status != http.StatusAccepted {
			t.Fatalf("got %d %s", got.status, got.body)
		}
	}
	s.c.expect(http.MethodPost, s.meeting()+"/clips", s.clipInput("Clip"), http.StatusTooManyRequests, "rate_limited")
}

func TestClipVideoServesRangesAndDownloads(t *testing.T) {
	s := newScenario(t)
	_, url := s.readyClip(t)
	whole := s.c.get(url + "/video")
	if whole.status != http.StatusOK || len(whole.body) != 100 || whole.header.Get("Content-Disposition") != "" {
		t.Fatalf("got %d %v", whole.status, whole.header)
	}
	part := s.c.get(url+"/video", "Range", "bytes=0-9")
	if part.status != http.StatusPartialContent || string(part.body) != "abcdefghij" {
		t.Fatalf("got %d %q", part.status, part.body)
	}
	download := s.c.get(url + "/video?download=true")
	if disposition := download.header.Get("Content-Disposition"); !strings.HasPrefix(disposition, "attachment") || !strings.Contains(disposition, "Las ventas.mp4") {
		t.Fatalf("disposition = %q", disposition)
	}
}

func TestClipDownloadNameKeepsAccentsAndDropsUnsafeCharacters(t *testing.T) {
	s := newScenario(t)
	got := s.c.call(http.MethodPost, s.meeting()+"/clips", s.clipInput("Reunión/ventas: Q3 \"final\""))
	id := int64(got.json(t)["id"].(float64))
	if err := s.h.env.Clips.MarkReady(context.Background(), id, s.h.env.Now); err != nil {
		t.Fatal(err)
	}
	file := s.h.env.Store.ClipPath(s.ready.Meeting.ID, id)
	_ = os.MkdirAll(file[:strings.LastIndex(file, "/")], 0o750)
	_ = os.WriteFile(file, []byte("clip"), 0o640)
	disposition := s.c.get(path("meetings", s.ready.Meeting.ID, "clips", id, "video?download=true")).header.Get("Content-Disposition")
	if strings.ContainsAny(strings.TrimPrefix(disposition, "attachment"), "/\\") || !strings.Contains(disposition, "Reuni") {
		t.Fatalf("disposition = %q", disposition)
	}
}

func TestClipShareLifecycle(t *testing.T) {
	s := newScenario(t)
	_, url := s.readyClip(t)
	on := s.c.ok(http.MethodPut, url+"/share", map[string]bool{"enabled": true})
	token, _ := on["share_token"].(string)
	if token == "" {
		t.Fatalf("clip = %v", on)
	}
	guest := s.h.client("203.0.113.98")
	shared := guest.ok(http.MethodGet, path("shared", "clips", token), nil)
	if shared["title"] != "Las ventas" || shared["width"] != float64(1280) || shared["meeting"].(map[string]any)["title"] != "Revisión de ventas" {
		t.Fatalf("shared = %v", shared)
	}
	video := guest.get(path("shared", "clips", token, "video"))
	if video.status != http.StatusOK || len(video.body) != 100 {
		t.Fatalf("got %d", video.status)
	}
	if guest.get(path("shared", "clips", token, "video"), "Range", "bytes=0-3").status != http.StatusPartialContent {
		t.Fatal("the shared video serves ranges")
	}
	guest.expect(http.MethodGet, path("shared", "meetings", token), nil, http.StatusNotFound, "share_link_invalid")
	guest.expect(http.MethodGet, path("shared", "meetings", token, "transcript"), nil, http.StatusNotFound, "share_link_invalid")
	s.c.ok(http.MethodPut, url+"/share", map[string]bool{"enabled": false})
	guest.expect(http.MethodGet, path("shared", "clips", token), nil, http.StatusNotFound, "share_link_invalid")
	guest.expect(http.MethodGet, path("shared", "clips", token, "video"), nil, http.StatusNotFound, "share_link_invalid")
	renewed := s.c.ok(http.MethodPut, url+"/share", map[string]bool{"enabled": true})
	if renewed["share_token"] == token {
		t.Fatal("reactivating creates a new token")
	}
	guest.expect(http.MethodGet, path("shared", "clips", token), nil, http.StatusNotFound, "share_link_invalid")
}

func TestSharedAudioOnlyClipHasTheFixedFrame(t *testing.T) {
	s := newScenario(t)
	if _, err := s.h.env.DB.Conn(context.Background()).Exec(context.Background(), `UPDATE meeting SET has_video = false, width = NULL, height = NULL WHERE id = $1`, s.ready.Meeting.ID); err != nil {
		t.Fatal(err)
	}
	_, url := s.readyClip(t)
	token := s.c.ok(http.MethodPut, url+"/share", map[string]bool{"enabled": true})["share_token"].(string)
	shared := s.h.client("203.0.113.97").ok(http.MethodGet, path("shared", "clips", token), nil)
	if shared["width"] != float64(1280) || shared["height"] != float64(720) {
		t.Fatalf("shared = %v", shared)
	}
}

func TestGuestSeesTheMeetingButNotClipsNorFollowUps(t *testing.T) {
	s := newScenario(t)
	token := s.c.ok(http.MethodPut, s.meeting()+"/share", map[string]bool{"enabled": true})["share_token"].(string)
	guest := s.h.client("203.0.113.96")
	base := path("shared", "meetings", token)
	meeting := guest.ok(http.MethodGet, base, nil)
	if meeting["title"] != "Revisión de ventas" || meeting["has_speech"] != true || len(meeting["speakers"].([]any)) != 2 {
		t.Fatalf("meeting = %v", meeting)
	}
	if _, leaked := meeting["share_token"]; leaked {
		t.Fatal("the guest never sees the token or private fields")
	}
	if items := guest.ok(http.MethodGet, base+"/transcript", nil)["items"].([]any); len(items) != 3 {
		t.Fatalf("transcript = %v", items)
	}
	speakers := guest.ok(http.MethodGet, base+"/speakers", nil)["items"].([]any)
	if _, leaked := speakers[0].(map[string]any)["suggestions"]; leaked {
		t.Fatal("the guest sees no suggestions")
	}
	scenes := guest.ok(http.MethodGet, base+"/scenes", nil)["items"].([]any)
	sceneID := int64(scenes[1].(map[string]any)["id"].(float64))
	notes := guest.ok(http.MethodGet, base+"/notes", nil)
	if _, leaked := notes["stale"]; leaked || len(notes["tasks"].([]any)) != 1 {
		t.Fatalf("notes = %v", notes)
	}
	task := notes["tasks"].([]any)[0].(map[string]any)
	if _, leaked := task["follow_ups"]; leaked {
		t.Fatal("the guest sees no follow-ups")
	}
	for _, suffix := range []string{"/media", "/poster", "/subtitles", "/scenes/" + path(sceneID)[1:] + "/image", "/scenes/" + path(sceneID)[1:] + "/thumbnail"} {
		if got := guest.get(base + suffix); got.status != http.StatusOK {
			t.Fatalf("%s = %d", suffix, got.status)
		}
	}
	if got := guest.unlisted(http.MethodGet, path("shared", "meetings", token, "clips")); got.status != http.StatusNotFound {
		t.Fatalf("the guest has no clips route: %d", got.status)
	}
	guest.expect(http.MethodGet, path("shared", "meetings", "invented"), nil, http.StatusNotFound, "share_link_invalid")
	guest.expect(http.MethodGet, path("shared", "clips", "invented"), nil, http.StatusNotFound, "share_link_invalid")
}

func TestGuestRoutesAreReadOnly(t *testing.T) {
	s := newScenario(t)
	token := s.c.ok(http.MethodPut, s.meeting()+"/share", map[string]bool{"enabled": true})["share_token"].(string)
	guest := s.h.client("203.0.113.95")
	got := guest.unlisted(http.MethodDelete, path("shared", "meetings", token))
	if got.status != http.StatusBadRequest || got.code(t) != "method_not_allowed" {
		t.Fatalf("got %d %s", got.status, got.body)
	}
}

func TestOtherAccountsSeeNothing(t *testing.T) {
	s := newScenario(t)
	_, clipURL := s.readyClip(t)
	other := s.h.client("203.0.113.94")
	other.signup("other@example.com")
	meeting := s.meeting()
	checks := []struct {
		method, path string
		payload      any
		code         string
	}{
		{http.MethodGet, meeting, nil, "meeting_not_found"},
		{http.MethodPatch, meeting, map[string]string{"title": "x"}, "meeting_not_found"},
		{http.MethodDelete, meeting, nil, "meeting_not_found"},
		{http.MethodPost, meeting + "/retry", nil, "meeting_not_found"},
		{http.MethodGet, meeting + "/media", nil, "meeting_not_found"},
		{http.MethodGet, meeting + "/poster", nil, "meeting_not_found"},
		{http.MethodGet, meeting + "/subtitles", nil, "meeting_not_found"},
		{http.MethodGet, meeting + "/transcript", nil, "meeting_not_found"},
		{http.MethodPatch, path("meetings", s.ready.Meeting.ID, "segments", s.ready.Segments[0].ID), map[string]string{"text": "x"}, "meeting_not_found"},
		{http.MethodGet, meeting + "/speakers", nil, "meeting_not_found"},
		{http.MethodPost, meeting + "/speakers", nil, "meeting_not_found"},
		{http.MethodPatch, path("meetings", s.ready.Meeting.ID, "speakers", s.ready.Speakers[0].ID), map[string]any{"name": "x"}, "meeting_not_found"},
		{http.MethodGet, meeting + "/scenes", nil, "meeting_not_found"},
		{http.MethodGet, path("meetings", s.ready.Meeting.ID, "scenes", s.ready.Scenes[0].ID, "image"), nil, "meeting_not_found"},
		{http.MethodGet, meeting + "/notes", nil, "meeting_not_found"},
		{http.MethodPost, meeting + "/notes/regenerate", nil, "meeting_not_found"},
		{http.MethodPut, meeting + "/share", map[string]bool{"enabled": true}, "meeting_not_found"},
		{http.MethodPost, meeting + "/ask", question("x"), "meeting_not_found"},
		{http.MethodGet, meeting + "/clips", nil, "meeting_not_found"},
		{http.MethodPost, meeting + "/clips", s.clipInput("x"), "meeting_not_found"},
		{http.MethodGet, clipURL, nil, "clip_not_found"},
		{http.MethodGet, clipURL + "/video", nil, "clip_not_found"},
		{http.MethodPut, clipURL + "/share", map[string]bool{"enabled": true}, "clip_not_found"},
		{http.MethodDelete, clipURL, nil, "clip_not_found"},
	}
	for _, tc := range checks {
		got := other.call(tc.method, tc.path, tc.payload)
		if got.status != http.StatusNotFound || got.code(t) != tc.code {
			t.Fatalf("%s %s = %d %s", tc.method, tc.path, got.status, got.body)
		}
	}
	if items := other.ok(http.MethodGet, "/meetings", nil)["items"].([]any); len(items) != 0 {
		t.Fatalf("library = %v", items)
	}
	if items := other.ok(http.MethodGet, "/search?q=ventas", nil)["items"].([]any); len(items) != 0 {
		t.Fatalf("search = %v", items)
	}
	if items := other.ok(http.MethodGet, "/tasks?status=open", nil)["items"].([]any); len(items) != 0 {
		t.Fatalf("tasks = %v", items)
	}
	tasks := s.c.ok(http.MethodGet, "/tasks?status=open", nil)["items"].([]any)
	other.expect(http.MethodPatch, path("tasks", int64(tasks[0].(map[string]any)["id"].(float64))), map[string]bool{"done": true}, http.StatusNotFound, "task_not_found")
	if items := other.ok(http.MethodGet, "/ask/suggestions", nil)["items"].([]any); len(items) != 0 {
		t.Fatalf("suggestions = %v", items)
	}
}

func TestRevokedSessionsAreRefused(t *testing.T) {
	s := newScenario(t)
	s.c.ok(http.MethodGet, "/auth/me", nil)
	if _, err := s.h.env.DB.Conn(context.Background()).Exec(context.Background(), `DELETE FROM session`); err != nil {
		t.Fatal(err)
	}
	s.c.expect(http.MethodGet, "/meetings", nil, http.StatusUnauthorized, "invalid_session")
}
