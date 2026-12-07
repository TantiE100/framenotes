package rest_test

import (
	"context"
	"net/http"
	"strconv"
	"strings"
	"testing"

	"framenotes/api/internal/domain"
	"framenotes/api/internal/testsupport"
)

func path(parts ...any) string {
	var builder strings.Builder
	for _, part := range parts {
		builder.WriteString("/")
		switch value := part.(type) {
		case int64:
			builder.WriteString(strconv.FormatInt(value, 10))
		case int:
			builder.WriteString(strconv.Itoa(value))
		default:
			builder.WriteString(value.(string))
		}
	}
	return builder.String()
}

func accountOfClient(c *client) int64 {
	me := c.ok(http.MethodGet, "/auth/me", nil)
	return int64(me["id"].(float64))
}

type scenario struct {
	h       *harness
	c       *client
	account int64
	ready   testsupport.Ready
}

func newScenario(t *testing.T) scenario {
	t.Helper()
	h := newHarness(t)
	c := h.client("203.0.113.20")
	c.signup("ana@example.com")
	account := accountOfClient(c)
	return scenario{h: h, c: c, account: account, ready: h.env.Finished(t, account, "Revisión de ventas")}
}

func (s scenario) meeting() string {
	return path("meetings", s.ready.Meeting.ID)
}

func TestUploadCreatesAMeetingAndAnswers201(t *testing.T) {
	h := newHarness(t)
	c := h.client("203.0.113.21")
	c.signup("ana@example.com")
	got := c.upload(map[string]string{"title": "  Planeación ", "source": "upload"}, "planeacion.mp4", "bytes")
	if got.status != http.StatusCreated {
		t.Fatalf("status = %d: %s", got.status, got.body)
	}
	body := got.json(t)
	id := int64(body["id"].(float64))
	if got.header.Get("Location") != "/api/meetings/"+strconv.FormatInt(id, 10) {
		t.Fatalf("location = %q", got.header.Get("Location"))
	}
	if body["title"] != "Planeación" || body["status"] != "processing" || body["stage"] != "prepare" || body["has_speech"] != nil || body["share_token"] != nil {
		t.Fatalf("meeting = %v", body)
	}
	stages := body["stages"].([]any)
	if len(stages) != 5 || stages[0].(map[string]any)["state"] != "running" {
		t.Fatalf("stages = %v", stages)
	}
	can := body["can"].(map[string]any)
	if can["retry"] != false || can["edit_transcript"] != false {
		t.Fatalf("can = %v", can)
	}
}

func TestUploadTakesTheFilenameAsTitle(t *testing.T) {
	h := newHarness(t)
	c := h.client("203.0.113.22")
	c.signup("ana@example.com")
	got := c.upload(map[string]string{"source": "screen"}, "Standup lunes.mp4", "bytes").json(t)
	if got["title"] != "Standup lunes" || got["source"] != "screen" {
		t.Fatalf("meeting = %v", got)
	}
}

func TestUploadRejections(t *testing.T) {
	h := newHarness(t)
	c := h.client("203.0.113.23")
	c.signup("ana@example.com")
	cases := []struct {
		name     string
		fields   map[string]string
		filename string
		field    string
	}{
		{"format", map[string]string{"source": "upload"}, "notas.txt", "file"},
		{"no file", map[string]string{"source": "upload"}, "", "file"},
		{"no source", map[string]string{}, "a.mp4", "source"},
		{"bad source", map[string]string{"source": "dream"}, "a.mp4", "source"},
		{"long title", map[string]string{"source": "upload", "title": strings.Repeat("a", 121)}, "a.mp4", "title"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := c.upload(tc.fields, tc.filename, "bytes")
			if got.status != http.StatusBadRequest || got.code(t) != "invalid_data" || got.json(t)["field"] != tc.field {
				t.Fatalf("got %d %s", got.status, got.body)
			}
		})
	}
	list := c.ok(http.MethodGet, "/meetings", nil)
	if len(list["items"].([]any)) != 0 {
		t.Fatal("a rejected upload leaves no meeting")
	}
}

func TestUploadOfAnUnreadableRecordingLeavesNothing(t *testing.T) {
	h := newHarness(t)
	c := h.client("203.0.113.24")
	c.signup("ana@example.com")
	h.env.Processor.Failures["Probe"] = testsupport.ErrInjected
	got := c.upload(map[string]string{"source": "upload"}, "a.mp4", "garbage")
	if got.status != http.StatusBadRequest || got.json(t)["field"] != "file" {
		t.Fatalf("got %d %s", got.status, got.body)
	}
}

func TestUploadIsLimitedTo20PerHour(t *testing.T) {
	h := newHarness(t)
	c := h.client("203.0.113.25")
	c.signup("ana@example.com")
	for range 20 {
		if got := c.upload(map[string]string{"source": "upload"}, "a.mp4", "x"); got.status != http.StatusCreated {
			t.Fatalf("got %d %s", got.status, got.body)
		}
	}
	got := c.upload(map[string]string{"source": "upload"}, "a.mp4", "x")
	if got.status != http.StatusTooManyRequests || got.header.Get("Retry-After") == "" {
		t.Fatalf("got %d %s", got.status, got.body)
	}
}

func TestLibraryIsPaginatedWithAnOpaqueCursor(t *testing.T) {
	h := newHarness(t)
	c := h.client("203.0.113.26")
	c.signup("ana@example.com")
	account := accountOfClient(c)
	for range domain.LibraryPageSize + 2 {
		h.env.Uploaded(t, account, "Reunión", true, true)
		h.env.Now = h.env.Now.Add(60e9)
	}
	first := c.ok(http.MethodGet, "/meetings", nil)
	items := first["items"].([]any)
	if len(items) != domain.LibraryPageSize || first["next_cursor"] == nil {
		t.Fatalf("items = %d cursor = %v", len(items), first["next_cursor"])
	}
	second := c.ok(http.MethodGet, "/meetings?before="+first["next_cursor"].(string), nil)
	if len(second["items"].([]any)) != 2 || second["next_cursor"] != nil {
		t.Fatalf("second = %v", second)
	}
	c.expect(http.MethodGet, "/meetings?before=%25%25", nil, http.StatusBadRequest, "invalid_data")
	c.expect(http.MethodGet, "/meetings?before=YWJj", nil, http.StatusBadRequest, "invalid_data")
	c.expect(http.MethodGet, "/meetings?before=MTpr", nil, http.StatusBadRequest, "invalid_data")
	c.expect(http.MethodGet, "/meetings?before=MTotMQ", nil, http.StatusBadRequest, "invalid_data")
}

func TestReadyMeetingHasEverythingTheWebNeeds(t *testing.T) {
	s := newScenario(t)
	got := s.c.ok(http.MethodGet, s.meeting(), nil)
	if got["status"] != "ready" || got["stage"] != nil || got["failure"] != nil || got["has_speech"] != true || got["notes_stale"] != false {
		t.Fatalf("meeting = %v", got)
	}
	for _, stage := range got["stages"].([]any) {
		if stage.(map[string]any)["state"] != "done" {
			t.Fatalf("stages = %v", got["stages"])
		}
	}
	can := got["can"].(map[string]any)
	if can["regenerate_notes"] != true || can["edit_transcript"] != true || can["create_clip"] != true || can["retry"] != false {
		t.Fatalf("can = %v", can)
	}
	if len(got["speakers"].([]any)) != 2 || got["suggested_questions"].([]any)[0] != "¿Cuántas unidades se vendieron?" {
		t.Fatalf("meeting = %v", got)
	}
	list := s.c.ok(http.MethodGet, "/meetings", nil)["items"].([]any)
	if len(list) != 1 || list[0].(map[string]any)["stage"] != nil {
		t.Fatalf("list = %v", list)
	}
}

func TestFailedMeetingExplainsItselfAndCanRetry(t *testing.T) {
	s := newScenario(t)
	ctx := context.Background()
	if err := s.h.env.Meetings.Resume(ctx, s.ready.Meeting.ID, domain.StepWriteNotes); err != nil {
		t.Fatal(err)
	}
	if err := s.h.env.Meetings.MarkFailed(ctx, s.ready.Meeting.ID, "La IA no está disponible."); err != nil {
		t.Fatal(err)
	}
	got := s.c.ok(http.MethodGet, s.meeting(), nil)
	failure := got["failure"].(map[string]any)
	if got["status"] != "failed" || got["stage"] != "notes" || failure["stage"] != "notes" || failure["message"] != "La IA no está disponible." || got["can"].(map[string]any)["retry"] != true {
		t.Fatalf("meeting = %v", got)
	}
	states := got["stages"].([]any)
	if states[4].(map[string]any)["state"] != "failed" || states[3].(map[string]any)["state"] != "done" {
		t.Fatalf("stages = %v", states)
	}
	retried := s.c.call(http.MethodPost, s.meeting()+"/retry", nil)
	if retried.status != http.StatusAccepted || retried.json(t)["status"] != "processing" {
		t.Fatalf("got %d %s", retried.status, retried.body)
	}
	s.c.expect(http.MethodPost, s.meeting()+"/retry", nil, http.StatusConflict, "meeting_not_failed")
}

func TestRenameAndDelete(t *testing.T) {
	s := newScenario(t)
	got := s.c.ok(http.MethodPatch, s.meeting(), map[string]string{"title": "  Nuevo título "})
	if got["title"] != "Nuevo título" {
		t.Fatalf("meeting = %v", got)
	}
	s.c.expect(http.MethodPatch, s.meeting(), map[string]string{"title": " "}, http.StatusBadRequest, "invalid_data")
	s.c.expect(http.MethodPatch, s.meeting(), map[string]string{"title": strings.Repeat("a", 121)}, http.StatusBadRequest, "invalid_data")
	s.c.expect(http.MethodPatch, s.meeting(), `{"title":"x","extra":1}`, http.StatusBadRequest, "invalid_data")
	s.c.expect(http.MethodDelete, s.meeting(), nil, http.StatusNoContent, "")
	s.c.expect(http.MethodGet, s.meeting(), nil, http.StatusNotFound, "meeting_not_found")
	s.c.expect(http.MethodDelete, s.meeting(), nil, http.StatusNotFound, "meeting_not_found")
}

func TestMeetingIdsThatAreNotNumbersAreNotFound(t *testing.T) {
	s := newScenario(t)
	for _, id := range []string{"abc", "0", "-1", "99999999999999999999"} {
		s.c.expect(http.MethodGet, "/meetings/"+id, nil, http.StatusNotFound, "meeting_not_found")
	}
}

func TestShareLinkLifecycle(t *testing.T) {
	s := newScenario(t)
	on := s.c.ok(http.MethodPut, s.meeting()+"/share", map[string]bool{"enabled": true})
	token, _ := on["share_token"].(string)
	if len(token) < 40 {
		t.Fatalf("token = %q", token)
	}
	if again := s.c.ok(http.MethodPut, s.meeting()+"/share", map[string]bool{"enabled": true}); again["share_token"] != token {
		t.Fatal("enabling twice keeps the token")
	}
	guest := s.h.client("203.0.113.99")
	guest.ok(http.MethodGet, path("shared", "meetings", token), nil)
	off := s.c.ok(http.MethodPut, s.meeting()+"/share", map[string]bool{"enabled": false})
	if off["share_token"] != nil {
		t.Fatalf("meeting = %v", off)
	}
	guest.expect(http.MethodGet, path("shared", "meetings", token), nil, http.StatusNotFound, "share_link_invalid")
	renewed := s.c.ok(http.MethodPut, s.meeting()+"/share", map[string]bool{"enabled": true})
	if renewed["share_token"] == token || renewed["share_token"] == nil {
		t.Fatal("reactivating creates a new token")
	}
	guest.expect(http.MethodGet, path("shared", "meetings", token), nil, http.StatusNotFound, "share_link_invalid")
	s.c.expect(http.MethodPut, s.meeting()+"/share", `{}`, http.StatusBadRequest, "invalid_data")
}
