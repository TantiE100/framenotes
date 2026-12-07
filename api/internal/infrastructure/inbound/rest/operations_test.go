package rest_test

import (
	"net/http"
	"slices"
	"testing"
)

type accessLevel int

const (
	accessPublic accessLevel = iota
	accessEditor
	accessReview
)

type operation struct {
	id     string
	method string
	path   string
	body   any
	access accessLevel
}

const (
	anyVersion = "/versions/1"
	anyTask    = "/versions/1/tasks/1"
)

var (
	chat        = map[string]any{"messages": []map[string]string{{"role": "user", "content": "¿Cómo va?"}}}
	commentBody = map[string]any{"frame": 3, "author": "Lucía Rojas", "body": "Más grande"}
	decision    = map[string]string{"decision": "approved", "author": "Lucía Rojas"}
	confirm     = map[string]string{"confirmation": "closed", "author": "Lucía Rojas"}
)

func projectOperations(base string) []operation {
	return []operation{
		{"getProjectEditor", http.MethodGet, base, nil, accessEditor},
		{"getVersionEditor", http.MethodGet, base + anyVersion, nil, accessEditor},
		{"getVideoEditor", http.MethodGet, base + anyVersion + "/video", nil, accessEditor},
		{"getPosterEditor", http.MethodGet, base + anyVersion + "/poster", nil, accessEditor},
		{"getSubtitlesEditor", http.MethodGet, base + anyVersion + "/subtitles", nil, accessEditor},
		{"getTranscriptEditor", http.MethodGet, base + anyVersion + "/transcript", nil, accessEditor},
		{"listCommentsEditor", http.MethodGet, base + anyVersion + "/comments", nil, accessEditor},
		{"listTasksEditor", http.MethodGet, base + anyVersion + "/tasks", nil, accessEditor},
		{"retryTasksEditor", http.MethodPost, base + anyVersion + "/tasks/retry", nil, accessEditor},
		{"retryVerificationEditor", http.MethodPost, base + anyTask + "/verification/retry", nil, accessEditor},
		{"getFrameEditor", http.MethodGet, base + anyTask + "/frames/after", nil, accessEditor},
		{"askAssistantEditor", http.MethodPost, base + "/assistant", chat, accessEditor},
	}
}

func reviewOperations(base string) []operation {
	return []operation{
		{"getProjectReview", http.MethodGet, base, nil, accessReview},
		{"getVersionReview", http.MethodGet, base + anyVersion, nil, accessReview},
		{"getVideoReview", http.MethodGet, base + anyVersion + "/video", nil, accessReview},
		{"getPosterReview", http.MethodGet, base + anyVersion + "/poster", nil, accessReview},
		{"getSubtitlesReview", http.MethodGet, base + anyVersion + "/subtitles", nil, accessReview},
		{"getTranscriptReview", http.MethodGet, base + anyVersion + "/transcript", nil, accessReview},
		{"listCommentsReview", http.MethodGet, base + anyVersion + "/comments", nil, accessReview},
		{"createCommentReview", http.MethodPost, base + anyVersion + "/comments", commentBody, accessReview},
		{"updateCommentReview", http.MethodPut, base + anyVersion + "/comments/1", map[string]string{"body": "Más"}, accessReview},
		{"deleteCommentReview", http.MethodDelete, base + anyVersion + "/comments/1", nil, accessReview},
		{"decideVersionReview", http.MethodPost, base + anyVersion + "/decision", decision, accessReview},
		{"listTasksReview", http.MethodGet, base + anyVersion + "/tasks", nil, accessReview},
		{"confirmTaskReview", http.MethodPut, base + anyTask + "/confirmation", confirm, accessReview},
		{"retryVerificationReview", http.MethodPost, base + anyTask + "/verification/retry", nil, accessReview},
		{"getFrameReview", http.MethodGet, base + anyTask + "/frames/after", nil, accessReview},
		{"askAssistantReview", http.MethodPost, base + "/assistant", chat, accessReview},
	}
}

func operations(editorBase, reviewBase string) []operation {
	table := []operation{
		{"getHealth", http.MethodGet, "/health", nil, accessPublic},
		{"getReady", http.MethodGet, "/ready", nil, accessPublic},
		{"login", http.MethodPost, "/auth/login", map[string]string{"email": "nobody@example.com", "password": "wrong-password"}, accessPublic},
		{"logout", http.MethodPost, "/auth/logout", nil, accessPublic},
		{"getMe", http.MethodGet, "/auth/me", nil, accessEditor},
		{"listProjects", http.MethodGet, "/projects", nil, accessEditor},
		{"createProject", http.MethodPost, "/projects", map[string]string{"name": "Spot", "client": "Café"}, accessEditor},
		{"uploadVersion", http.MethodPost, editorBase + "/versions", nil, accessEditor},
	}
	table = append(table, projectOperations(editorBase)...)
	return append(table, reviewOperations(reviewBase)...)
}

func TestOperationTableMatchesTheContract(t *testing.T) {
	s := newServer(t)
	_, editorBase, reviewBase := s.project("spot")
	var tabled []string
	c := s.client()
	for _, o := range operations(editorBase, reviewBase) {
		tabled = append(tabled, o.id)
		payload := encodeBody(o.body)
		header := map[string]string{}
		if o.id == "uploadVersion" {
			header["Content-Type"] = "multipart/form-data; boundary=x"
			payload = []byte("--x\r\nContent-Disposition: form-data; name=\"file\"; filename=\"a.mp4\"\r\n\r\nx\r\n--x--\r\n")
		}
		checked := spec.check(c.request(o.method, o.path, payload, header), payload)
		if !checked.listed || checked.requestErr != nil || checked.route.Operation.OperationID != o.id {
			t.Fatalf("%s is not %s %s of the contract: %+v", o.id, o.method, o.path, checked)
		}
	}
	slices.Sort(tabled)
	if contractIDs := spec.operationIDs(); !slices.Equal(tabled, contractIDs) {
		t.Fatalf("the operations table must list every operation of the contract\ntable    %v\ncontract %v", tabled, contractIDs)
	}
}

func TestRoutesOfTheOtherActorDoNotExist(t *testing.T) {
	s := newServer(t)
	_, editorBase, reviewBase := s.project("spot")
	editor := s.editor()
	reviewer := s.client()
	unlisted := []struct {
		method, path string
		status       int
		code         string
	}{
		{http.MethodPost, editorBase + anyVersion + "/comments", http.StatusMethodNotAllowed, "method_not_allowed"},
		{http.MethodPost, editorBase + anyVersion + "/decision", http.StatusNotFound, "not_found"},
		{http.MethodPut, editorBase + anyTask + "/confirmation", http.StatusNotFound, "not_found"},
	}
	for _, c := range unlisted {
		expectError(t, editor.doUnlisted(c.method, c.path), c.status, c.code)
	}
	expectError(t, editor.doUnlisted(http.MethodPut, editorBase+anyVersion+"/comments/1"), http.StatusNotFound, "not_found")
	expectError(t, editor.doUnlisted(http.MethodDelete, editorBase+anyVersion+"/comments/1"), http.StatusNotFound, "not_found")
	expectError(t, reviewer.doUnlisted(http.MethodPost, reviewBase+"/versions"), http.StatusNotFound, "not_found")
	expectError(t, reviewer.doUnlisted(http.MethodPost, reviewBase+anyVersion+"/tasks/retry"), http.StatusNotFound, "not_found")
}

func TestAccessMatrix(t *testing.T) {
	s := newServer(t)
	_, editorBase, reviewBase := s.project("spot")
	anonymous := s.client()
	editor := s.editor()
	for _, o := range operations(editorBase, reviewBase) {
		switch o.access {
		case accessEditor:
			if o.id == "uploadVersion" {
				continue
			}
			expectError(t, anonymous.do(o.method, o.path, o.body), http.StatusUnauthorized, "invalid_session")
		case accessReview:
			bad := "/reviews/not-a-token" + o.path[len(reviewBase):]
			expectError(t, anonymous.do(o.method, bad, o.body), http.StatusNotFound, "review_link_invalid")
		}
	}
	expectError(t, anonymous.upload(editorBase+"/versions", "a.mp4", "x"), http.StatusUnauthorized, "invalid_session")
	expectError(t, editor.do(http.MethodGet, "/projects/9999", nil), http.StatusNotFound, "project_not_found")
	expectError(t, editor.doInvalid(http.MethodGet, "/projects/abc", nil), http.StatusNotFound, "project_not_found")
	if got := anonymous.do(http.MethodGet, "/health", nil); got.status != http.StatusOK || got.body["status"] != "ok" {
		t.Fatalf("health is public: %d %s", got.status, got.raw)
	}
	if got := anonymous.do(http.MethodGet, "/projects", nil); got.status != http.StatusUnauthorized {
		t.Fatalf("an anonymous visitor does not list projects: %d", got.status)
	}
}

func TestTheReviewerOfAnotherProjectIsNotAllowedHere(t *testing.T) {
	s := newServer(t)
	_, _, reviewBase := s.project("spot")
	other, _, otherReview := s.project("other")
	s.readyVersion(other.ID, 1)
	got := s.client().do(http.MethodGet, reviewBase+"/versions/1", nil)
	expectError(t, got, http.StatusNotFound, "version_not_found")
	if s.client().do(http.MethodGet, otherReview+"/versions/1", nil).status != http.StatusOK {
		t.Fatal("each link opens its own project")
	}
}
