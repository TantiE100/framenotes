package rest_test

import (
	"net/http"
	"strings"
	"testing"

	"framenotes/api/internal/domain"
)

func TestUploadAcceptsAVideoAndQueuesItsProcessing(t *testing.T) {
	s := newServer(t)
	project, editorBase, _ := s.project("spot")
	c := s.editor()
	got := c.upload(editorBase+"/versions", "spot.mp4", videoContent)
	if got.status != http.StatusAccepted || got.body["status"] != "processing" || got.body["number"].(float64) != 1 {
		t.Fatalf("upload: %d %s", got.status, got.raw)
	}
	if got.header.Get("Location") != "/api"+editorBase+"/versions/1" {
		t.Fatalf("Location: %q", got.header.Get("Location"))
	}
	jobs := s.world.Queue.Jobs()
	if len(jobs) != 1 || jobs[0].Kind != domain.JobKindProcessVersion {
		t.Fatalf("jobs: %+v", jobs)
	}
	found, _ := s.world.Versions.FindByNumber(t.Context(), project.ID, 1)
	saved, err := s.store.Read(t.Context(), s.store.SourcePath(found.ID))
	if err != nil || string(saved) != videoContent {
		t.Fatalf("the stream reaches the store intact: %q %v", saved, err)
	}
	expectError(t, c.upload(editorBase+"/versions", "again.mp4", videoContent), http.StatusConflict, "version_processing")
}

func TestUploadRefusals(t *testing.T) {
	s := newServer(t)
	_, editorBase, _ := s.project("spot")
	c := s.editor()
	empty := c.upload(editorBase+"/versions", "empty.mp4", "")
	expectError(t, empty, http.StatusBadRequest, "invalid_data")
	if empty.body["field"] != "file" {
		t.Fatalf("the error is about the file: %s", empty.raw)
	}
	noFile := c.sendExpecting(specAny, http.MethodPost, editorBase+"/versions", `{"file":"x"}`, nil)
	if noFile.status != http.StatusBadRequest || noFile.body["field"] != "file" {
		t.Fatalf("a JSON body is not a file: %d %s", noFile.status, noFile.raw)
	}
	s.world.Versions.Fail("Create", errUnavailable)
	expectError(t, c.upload(editorBase+"/versions", "a.mp4", "x"), http.StatusInternalServerError, "internal_error")
}

func TestUploadIsRefusedOnceTheClientApproved(t *testing.T) {
	s := newServer(t)
	project, editorBase, _ := s.project("spot")
	s.world.Decided(s.readyVersion(project.ID, 1), domain.DecisionApproved, domain.TasksStatusNone)
	expectError(t, s.editor().upload(editorBase+"/versions", "a.mp4", "x"), http.StatusConflict, "project_approved")
}

func TestVersionDetailCarriesThePermissionsOfEachActor(t *testing.T) {
	s := newServer(t)
	project, editorBase, reviewBase := s.project("spot")
	s.readyVersion(project.ID, 1)
	byEditor := s.editor().mustDo(http.MethodGet, editorBase+"/versions/1", nil, http.StatusOK)
	byClient := s.client().mustDo(http.MethodGet, reviewBase+"/versions/1", nil, http.StatusOK)
	editorCan, clientCan := byEditor.body["can"].(map[string]any), byClient.body["can"].(map[string]any)
	if editorCan["comment"] != false || editorCan["approve"] != false {
		t.Fatalf("the editor never reviews: %s", byEditor.raw)
	}
	if clientCan["comment"] != true || clientCan["upload"] != false {
		t.Fatalf("the client reviews and does not upload: %s", byClient.raw)
	}
	if byClient.body["is_latest"] != true || len(byClient.body["waveform"].([]any)) == 0 || byClient.body["media"] == nil {
		t.Fatalf("detail: %s", byClient.raw)
	}
	expectError(t, s.client().do(http.MethodGet, reviewBase+"/versions/7", nil), http.StatusNotFound, "version_not_found")
	expectError(t, s.client().doInvalid(http.MethodGet, reviewBase+"/versions/0", nil), http.StatusNotFound, "version_not_found")
}

func TestFailedVersionsAreOnlyForTheEditor(t *testing.T) {
	s := newServer(t)
	project, editorBase, reviewBase := s.project("spot")
	s.world.Versions.Add(domain.Version{ProjectID: project.ID, Number: 1, Status: domain.VersionStatusFailed, Failure: "El archivo está dañado."})
	byEditor := s.editor().mustDo(http.MethodGet, editorBase+"/versions/1", nil, http.StatusOK)
	if byEditor.body["failure"] != "El archivo está dañado." || byEditor.body["media"] != nil {
		t.Fatalf("the editor sees why: %s", byEditor.raw)
	}
	expectError(t, s.client().do(http.MethodGet, reviewBase+"/versions/1", nil), http.StatusNotFound, "version_not_found")
}

func TestVideoSupportsRanges(t *testing.T) {
	s := newServer(t)
	project, _, reviewBase := s.project("spot")
	s.readyVersion(project.ID, 1)
	c := s.client()
	whole := c.mustDo(http.MethodGet, reviewBase+"/versions/1/video", nil, http.StatusOK)
	if string(whole.raw) != videoContent || whole.header.Get("Accept-Ranges") != "bytes" || whole.header.Get("Cache-Control") == "no-store" {
		t.Fatalf("whole video: %q %v", whole.raw, whole.header)
	}
	part := c.doWith(http.MethodGet, reviewBase+"/versions/1/video", nil, map[string]string{"Range": "bytes=10-15"})
	if part.status != http.StatusPartialContent || string(part.raw) != "abcdef" || part.header.Get("Content-Range") != "bytes 10-15/36" {
		t.Fatalf("range: %d %q %v", part.status, part.raw, part.header)
	}
	outside := c.doWith(http.MethodGet, reviewBase+"/versions/1/video", nil, map[string]string{"Range": "bytes=500-600"})
	if outside.status != http.StatusRequestedRangeNotSatisfiable {
		t.Fatalf("a range past the end: %d", outside.status)
	}
	poster := c.mustDo(http.MethodGet, reviewBase+"/versions/1/poster", nil, http.StatusOK)
	if string(poster.raw) != "poster-bytes" {
		t.Fatalf("poster: %q", poster.raw)
	}
}

func TestMediaThatIsNotThereIsNotFound(t *testing.T) {
	s := newServer(t)
	project, _, reviewBase := s.project("spot")
	version := s.world.ReadyVersion(project.ID, 1)
	c := s.client()
	expectError(t, c.do(http.MethodGet, reviewBase+"/versions/1/video", nil), http.StatusNotFound, "media_missing")
	s.write(s.store.VideoPath(version.ID), videoContent)
	c.mustDo(http.MethodGet, reviewBase+"/versions/1/video", nil, http.StatusOK)
	s.world.Versions.Add(domain.Version{ProjectID: project.ID, Number: 2, Status: domain.VersionStatusProcessing})
	expectError(t, c.do(http.MethodGet, reviewBase+"/versions/2/video", nil), http.StatusNotFound, "media_missing")
}

func TestTranscriptAndSubtitles(t *testing.T) {
	s := newServer(t)
	project, editorBase, reviewBase := s.project("spot")
	version := s.readyVersion(project.ID, 1)
	s.world.Transcripts.Replace(t.Context(), version.ID, []domain.TranscriptSegment{
		{StartMs: 1000, EndMs: 3500, Text: "Bienvenidos a Café Andino"},
		{StartMs: 3661001, EndMs: 3665000, Text: "a < b & c > d"},
	})
	c := s.client()
	transcript := c.mustDo(http.MethodGet, reviewBase+"/versions/1/transcript", nil, http.StatusOK)
	if len(transcript.items) != 2 || transcript.items[0].(map[string]any)["text"] != "Bienvenidos a Café Andino" {
		t.Fatalf("transcript: %s", transcript.raw)
	}
	subtitles := s.editor().mustDo(http.MethodGet, editorBase+"/versions/1/subtitles", nil, http.StatusOK)
	want := "WEBVTT\n\n00:00:01.000 --> 00:00:03.500\nBienvenidos a Café Andino\n\n01:01:01.001 --> 01:01:05.000\na &lt; b &amp; c &gt; d\n\n"
	if string(subtitles.raw) != want || !strings.HasPrefix(subtitles.header.Get("Content-Type"), "text/vtt") {
		t.Fatalf("subtitles: %q %v", subtitles.raw, subtitles.header.Get("Content-Type"))
	}
	empty := newServer(t)
	emptyProject, _, emptyReview := empty.project("quiet")
	empty.readyVersion(emptyProject.ID, 1)
	if got := empty.client().mustDo(http.MethodGet, emptyReview+"/versions/1/subtitles", nil, http.StatusOK); string(got.raw) != "WEBVTT\n\n" {
		t.Fatalf("a silent video still has a valid file: %q", got.raw)
	}
	if got := empty.client().mustDo(http.MethodGet, emptyReview+"/versions/1/transcript", nil, http.StatusOK); got.items == nil {
		t.Fatal("an empty transcript is []")
	}
}
