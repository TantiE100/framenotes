package rest_test

import (
	"net/http"
	"testing"

	"framenotes/api/internal/domain"
)

func TestTheClientCommentsEditsAndDeletes(t *testing.T) {
	s := newServer(t)
	project, editorBase, reviewBase := s.project("spot")
	s.readyVersion(project.ID, 1)
	c := s.client()
	drawing := []map[string]any{{"tool": "rect", "points": []map[string]float64{{"x": 0.1, "y": 0.1}, {"x": 0.5, "y": 0.4}}}}
	created := c.mustDo(http.MethodPost, reviewBase+"/versions/1/comments", map[string]any{"frame": 45, "author": " Lucía Rojas ", "body": " Más grande ", "drawing": drawing}, http.StatusCreated)
	id := int64(created.body["id"].(float64))
	if created.body["author"] != "Lucía Rojas" || created.body["body"] != "Más grande" || len(created.body["drawing"].([]any)) != 1 {
		t.Fatalf("created: %s", created.raw)
	}
	plain := c.mustDo(http.MethodPost, reviewBase+"/versions/1/comments", map[string]any{"frame": 3, "author": "Lucía Rojas", "body": "Sin dibujo"}, http.StatusCreated)
	if plain.body["drawing"] == nil {
		t.Fatalf("drawing is [] and not null: %s", plain.raw)
	}
	listed := s.editor().mustDo(http.MethodGet, editorBase+"/versions/1/comments", nil, http.StatusOK)
	if len(listed.items) != 2 || listed.items[0].(map[string]any)["frame"].(float64) != 3 {
		t.Fatalf("the editor reads the comments ordered by frame: %s", listed.raw)
	}
	path := reviewBase + "/versions/1/comments/" + itoa(id)
	updated := c.mustDo(http.MethodPut, path, map[string]any{"body": "Más grande y a la izquierda", "drawing": []any{}}, http.StatusOK)
	if updated.body["body"] != "Más grande y a la izquierda" || len(updated.body["drawing"].([]any)) != 0 {
		t.Fatalf("updated: %s", updated.raw)
	}
	c.mustDo(http.MethodDelete, path, nil, http.StatusNoContent)
	expectError(t, c.do(http.MethodDelete, path, nil), http.StatusNotFound, "comment_not_found")
	expectError(t, c.do(http.MethodPut, path, map[string]any{"body": "x"}), http.StatusNotFound, "comment_not_found")
}

func itoa(value int64) string {
	digits := []byte{}
	for value > 0 {
		digits = append([]byte{byte('0' + value%10)}, digits...)
		value /= 10
	}
	return string(digits)
}

func TestCommentRefusals(t *testing.T) {
	s := newServer(t)
	project, _, reviewBase := s.project("spot")
	s.readyVersion(project.ID, 1)
	c := s.client()
	base := reviewBase + "/versions/1/comments"
	cases := map[string]struct {
		body   map[string]any
		status int
		code   string
		field  string
	}{
		"blank body":        {map[string]any{"frame": 1, "author": "Lucía", "body": " "}, http.StatusBadRequest, "invalid_data", "body"},
		"blank author":      {map[string]any{"frame": 1, "author": " ", "body": "x"}, http.StatusBadRequest, "invalid_data", "author"},
		"frame past end":    {map[string]any{"frame": 300, "author": "Lucía", "body": "x"}, http.StatusBadRequest, "invalid_data", "frame"},
		"unknown tool":      {map[string]any{"frame": 1, "author": "Lucía", "body": "x", "drawing": []map[string]any{{"tool": "brush", "points": []any{}}}}, http.StatusBadRequest, "invalid_data", ""},
		"rect with 1 point": {map[string]any{"frame": 1, "author": "Lucía", "body": "x", "drawing": []map[string]any{{"tool": "rect", "points": []map[string]float64{{"x": 0.1, "y": 0.1}}}}}, http.StatusBadRequest, "invalid_data", ""},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			got := c.sendExpecting(specAny, http.MethodPost, base, tc.body, nil)
			expectError(t, got, tc.status, tc.code)
			if tc.field != "" && got.body["field"] != tc.field {
				t.Fatalf("the error is about %s: %s", tc.field, got.raw)
			}
		})
	}
	s.world.Comments.Fail("Create", errUnavailable)
	expectError(t, c.do(http.MethodPost, base, map[string]any{"frame": 1, "author": "Lucía", "body": "x"}), http.StatusInternalServerError, "internal_error")
}

func TestTheDecisionClosesTheRoundAndStartsTheTasks(t *testing.T) {
	s := newServer(t)
	project, editorBase, reviewBase := s.project("spot")
	version := s.readyVersion(project.ID, 1)
	c := s.client()
	expectError(t, c.do(http.MethodPost, reviewBase+"/versions/1/decision", map[string]string{"decision": "changes_requested", "author": "Lucía Rojas"}), http.StatusConflict, "no_changes_to_request")
	s.world.Comment(version.ID, 5, "Más grande")
	decided := c.mustDo(http.MethodPost, reviewBase+"/versions/1/decision", map[string]string{"decision": "changes_requested", "author": " Lucía Rojas "}, http.StatusOK)
	if decided.body["decision"] != "changes_requested" || decided.body["decided_by"] != "Lucía Rojas" || decided.body["tasks_status"] != "generating" {
		t.Fatalf("decided: %s", decided.raw)
	}
	if can := decided.body["can"].(map[string]any); can["comment"] != false || can["request_changes"] != false {
		t.Fatalf("the round is closed: %s", decided.raw)
	}
	jobs := s.world.Queue.Jobs()
	if len(jobs) != 1 || jobs[0].Kind != domain.JobKindGenerateTasks {
		t.Fatalf("jobs: %+v", jobs)
	}
	expectError(t, c.do(http.MethodPost, reviewBase+"/versions/1/comments", commentBody), http.StatusConflict, "round_closed")
	expectError(t, c.do(http.MethodPost, reviewBase+"/versions/1/decision", decision), http.StatusConflict, "round_closed")
	expectError(t, s.editor().upload(editorBase+"/versions", "a.mp4", "x"), http.StatusConflict, "tasks_not_ready")
}

func TestTheClientApproves(t *testing.T) {
	s := newServer(t)
	project, _, reviewBase := s.project("spot")
	s.readyVersion(project.ID, 1)
	c := s.client()
	expectError(t, c.sendExpecting(specAny, http.MethodPost, reviewBase+"/versions/1/decision", map[string]string{"decision": "maybe", "author": "Lucía"}, nil), http.StatusBadRequest, "invalid_data")
	approved := c.mustDo(http.MethodPost, reviewBase+"/versions/1/decision", decision, http.StatusOK)
	if approved.body["decision"] != "approved" {
		t.Fatalf("approved: %s", approved.raw)
	}
	detail := c.mustDo(http.MethodGet, reviewBase, nil, http.StatusOK)
	if detail.body["status"] != "approved" {
		t.Fatalf("the project is approved: %s", detail.raw)
	}
	expectError(t, c.do(http.MethodPost, reviewBase+"/versions/1/comments", commentBody), http.StatusConflict, "version_approved")
}

func TestTasksVerificationsAndFrames(t *testing.T) {
	s := newServer(t)
	project, editorBase, reviewBase := s.project("spot")
	first := s.readyVersion(project.ID, 1)
	comment := s.world.Comment(first.ID, 30, "El logo se ve chico")
	task := s.world.Task(project.ID, first.ID, "Agrandar el logo", 1000, comment)
	s.world.Decided(first, domain.DecisionChangesRequested, domain.TasksStatusReady)
	second := s.readyVersion(project.ID, 2)
	pending, _ := s.world.Verifications.Create(t.Context(), task.ID, second.ID)
	s.world.Verifications.Complete(t.Context(), pending.ID, domain.VerificationResult{Verdict: domain.VerdictUnresolved, Explanation: "Sigue igual."})
	c := s.client()
	taskPath := reviewBase + "/versions/2/tasks/" + itoa(task.ID)

	board := c.mustDo(http.MethodGet, reviewBase+"/versions/2/tasks", nil, http.StatusOK)
	tasks := board.body["tasks"].([]any)
	if len(tasks) != 1 || tasks[0].(map[string]any)["verification"].(map[string]any)["verdict"] != "unresolved" || tasks[0].(map[string]any)["status"] != "open" {
		t.Fatalf("board: %s", board.raw)
	}
	byEditor := s.editor().mustDo(http.MethodGet, editorBase+"/versions/1/tasks", nil, http.StatusOK)
	if byEditor.body["tasks_status"] != "ready" || len(byEditor.body["tasks"].([]any)) != 1 {
		t.Fatalf("round board: %s", byEditor.raw)
	}

	closed := c.mustDo(http.MethodPut, taskPath+"/confirmation", map[string]string{"confirmation": "closed", "author": "Lucía Rojas"}, http.StatusOK)
	if closed.body["status"] != "closed" || closed.body["verification"].(map[string]any)["confirmed_by"] != "Lucía Rojas" {
		t.Fatalf("closed: %s", closed.raw)
	}
	reopened := c.mustDo(http.MethodPut, taskPath+"/confirmation", map[string]string{"confirmation": "reopened", "author": "Lucía Rojas"}, http.StatusOK)
	if reopened.body["status"] != "open" {
		t.Fatalf("reopened: %s", reopened.raw)
	}
	expectError(t, c.sendExpecting(specAny, http.MethodPut, taskPath+"/confirmation", map[string]string{"confirmation": "x", "author": "Lucía"}, nil), http.StatusBadRequest, "invalid_data")
	expectError(t, c.do(http.MethodPut, reviewBase+"/versions/2/tasks/999/confirmation", confirm), http.StatusNotFound, "task_not_found")

	expectError(t, c.do(http.MethodPost, taskPath+"/verification/retry", nil), http.StatusConflict, "verification_not_retryable")
	s.world.Verifications.MarkFailed(t.Context(), pending.ID, "falló")
	c.mustDo(http.MethodPost, taskPath+"/verification/retry", nil, http.StatusNoContent)

	expectError(t, c.do(http.MethodGet, taskPath+"/frames/after", nil), http.StatusNotFound, "frame_missing")
	s.write(s.store.FramePath(second.ID, 1000), "frame-after")
	frame := c.mustDo(http.MethodGet, taskPath+"/frames/after", nil, http.StatusOK)
	if string(frame.raw) != "frame-after" || frame.header.Get("Content-Type") != "image/jpeg" {
		t.Fatalf("frame: %q %v", frame.raw, frame.header)
	}
	expectError(t, c.sendExpecting(specAny, http.MethodGet, taskPath+"/frames/middle", nil, nil), http.StatusBadRequest, "invalid_data")
}

func TestTheEditorRetriesTheTasksOfAFailedRound(t *testing.T) {
	s := newServer(t)
	project, editorBase, _ := s.project("spot")
	version := s.readyVersion(project.ID, 1)
	s.world.Decided(version, domain.DecisionChangesRequested, domain.TasksStatusFailed)
	c := s.editor()
	c.mustDo(http.MethodPost, editorBase+"/versions/1/tasks/retry", nil, http.StatusNoContent)
	expectError(t, c.do(http.MethodPost, editorBase+"/versions/1/tasks/retry", nil), http.StatusConflict, "tasks_not_retryable")
}
