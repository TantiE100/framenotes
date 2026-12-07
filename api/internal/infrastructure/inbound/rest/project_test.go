package rest_test

import (
	"fmt"
	"net/http"
	"strings"
	"testing"

	"framenotes/api/internal/domain"
)

func TestCreateProjectReturnsTheDetailWithItsReviewLink(t *testing.T) {
	s := newServer(t)
	c := s.editor()
	created := c.mustDo(http.MethodPost, "/projects", map[string]string{"name": "  Spot de lanzamiento ", "client": "Café Andino"}, http.StatusCreated)
	id := int64(created.body["id"].(float64))
	if created.header.Get("Location") != fmt.Sprintf("/api/projects/%d", id) {
		t.Fatalf("Location carries the /api prefix: %q", created.header.Get("Location"))
	}
	token, _ := created.body["review_token"].(string)
	if !domain.ValidReviewToken(token) || created.body["name"] != "Spot de lanzamiento" || created.body["status"] != "no_versions" {
		t.Fatalf("created: %s", created.raw)
	}
	limits := created.body["upload_limits"].(map[string]any)
	if int64(limits["max_bytes"].(float64)) != domain.UploadMaxBytes || int64(limits["max_duration_ms"].(float64)) != domain.UploadMaxDurationMs || len(limits["formats"].([]any)) != 2 {
		t.Fatalf("the editor learns the upload limits: %s", created.raw)
	}
	if created.body["can"].(map[string]any)["upload"] != true || created.body["latest_number"] != nil {
		t.Fatalf("a project without versions accepts the first upload: %s", created.raw)
	}
}

func TestCreateProjectValidatesTheDraft(t *testing.T) {
	s := newServer(t)
	c := s.editor()
	cases := map[string]struct {
		body  map[string]string
		field string
	}{
		"blank name":   {map[string]string{"name": " ", "client": "Café"}, "name"},
		"blank client": {map[string]string{"name": "Spot", "client": ""}, "client"},
		"long name":    {map[string]string{"name": strings.Repeat("a", 121), "client": "Café"}, "name"},
		"long client":  {map[string]string{"name": "Spot", "client": strings.Repeat("a", 121)}, "client"},
	}
	for name, c2 := range cases {
		t.Run(name, func(t *testing.T) {
			got := c.sendExpecting(specAny, http.MethodPost, "/projects", c2.body, nil)
			expectError(t, got, http.StatusBadRequest, "invalid_data")
			if got.body["field"] != c2.field {
				t.Fatalf("the error is about %s: %s", c2.field, got.raw)
			}
		})
	}
	c.mustDo(http.MethodPost, "/projects", map[string]string{"name": strings.Repeat("a", 120), "client": strings.Repeat("é", 120)}, http.StatusCreated)
}

func TestListShowsEveryProjectWithItsStatus(t *testing.T) {
	s := newServer(t)
	c := s.editor()
	empty := c.mustDo(http.MethodGet, "/projects", nil, http.StatusOK)
	if empty.items == nil || len(empty.items) != 0 {
		t.Fatalf("an empty list is [] and not null: %s", empty.raw)
	}
	waiting, _, _ := s.project("waiting")
	s.readyVersion(waiting.ID, 1)
	s.project("fresh")
	listed := c.mustDo(http.MethodGet, "/projects", nil, http.StatusOK)
	if len(listed.items) != 2 {
		t.Fatalf("list: %s", listed.raw)
	}
	statuses := map[string]string{}
	for _, item := range listed.items {
		project := item.(map[string]any)
		statuses[project["name"].(string)] = project["status"].(string)
		if project["review_token"] != nil {
			t.Fatal("the list never leaks review tokens")
		}
	}
	if statuses["waiting"] != "in_review" || statuses["fresh"] != "no_versions" {
		t.Fatalf("statuses: %v", statuses)
	}
}

func TestTheProjectDetailDiffersByRoot(t *testing.T) {
	s := newServer(t)
	project, editorBase, reviewBase := s.project("spot")
	s.readyVersion(project.ID, 1)

	byEditor := s.editor().mustDo(http.MethodGet, editorBase, nil, http.StatusOK)
	if byEditor.body["review_token"] != project.ReviewToken || byEditor.body["upload_limits"] == nil {
		t.Fatalf("the editor sees the token and the limits: %s", byEditor.raw)
	}
	byToken := s.client().mustDo(http.MethodGet, reviewBase, nil, http.StatusOK)
	if byToken.body["review_token"] != nil || byToken.body["upload_limits"] != nil || byToken.body["can"].(map[string]any)["upload"] != false {
		t.Fatalf("the client sees neither the token nor the limits and cannot upload: %s", byToken.raw)
	}
	if byEditor.body["id"] != byToken.body["id"] || byToken.body["latest_number"].(float64) != 1 || len(byToken.body["versions"].([]any)) != 1 {
		t.Fatalf("both roots show the same project: %s %s", byEditor.raw, byToken.raw)
	}
	if byToken.body["status"] != "in_review" {
		t.Fatalf("status: %s", byToken.raw)
	}
}

func TestStoreFailuresAreInternalErrorsWithoutDetails(t *testing.T) {
	s := newServer(t)
	c := s.editor()
	s.world.Projects.Fail("List", errUnavailable)
	failed := c.mustDo(http.MethodGet, "/projects", nil, http.StatusInternalServerError)
	if failed.body["code"] != "internal_error" || strings.Contains(string(failed.raw), "unavailable") {
		t.Fatalf("the cause stays in the log: %s", failed.raw)
	}
	s.world.Projects.Heal("List")
	s.world.Projects.Fail("Create", errUnavailable)
	expectError(t, c.do(http.MethodPost, "/projects", map[string]string{"name": "Spot", "client": "Café"}), http.StatusInternalServerError, "internal_error")
	s.world.Projects.Heal("Create")
	s.world.Versions.Fail("ListByProject", errUnavailable)
	_, editorBase, _ := s.project("spot")
	expectError(t, c.do(http.MethodGet, editorBase, nil), http.StatusInternalServerError, "internal_error")
}
