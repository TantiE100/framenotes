package rest

import (
	"net/http"
	"time"

	"framenotes/api/internal/application/task"
	"framenotes/api/internal/application/verification"
	"framenotes/api/internal/domain"
	"framenotes/api/internal/platform/httpx"
)

type verificationResponse struct {
	ID           int64      `json:"id"`
	Status       string     `json:"status"`
	Verdict      *string    `json:"verdict"`
	Explanation  *string    `json:"explanation"`
	Confirmation *string    `json:"confirmation"`
	ConfirmedBy  *string    `json:"confirmed_by"`
	ConfirmedAt  *time.Time `json:"confirmed_at"`
}

type taskResponse struct {
	ID           int64                 `json:"id"`
	Title        string                `json:"title"`
	AtMs         int64                 `json:"at_ms"`
	OriginNumber int                   `json:"origin_number"`
	Status       string                `json:"status"`
	Carried      bool                  `json:"carried"`
	CommentIDs   []int64               `json:"comment_ids"`
	Verification *verificationResponse `json:"verification"`
}

type taskBoardResponse struct {
	TasksStatus      *string        `json:"tasks_status"`
	Tasks            []taskResponse `json:"tasks"`
	NoChangeComments []int64        `json:"no_change_comment_ids"`
}

func newTaskResponse(view domain.TaskView) taskResponse {
	response := taskResponse{
		ID: view.Task.ID, Title: view.Task.Title, AtMs: view.Task.AtMs, OriginNumber: view.OriginNumber,
		Status: string(view.Status), Carried: view.Carried, CommentIDs: view.Task.CommentIDs,
	}
	if response.CommentIDs == nil {
		response.CommentIDs = []int64{}
	}
	if verification := view.Verification; verification != nil {
		response.Verification = &verificationResponse{
			ID: verification.ID, Status: string(verification.Status), Verdict: nullable(string(verification.Verdict)),
			Explanation: nullable(verification.Explanation), Confirmation: nullable(string(verification.Confirmation)),
			ConfirmedBy: nullable(verification.ConfirmedBy), ConfirmedAt: verification.ConfirmedAt,
		}
	}
	return response
}

type TaskHandler struct {
	tasks         *task.UseCase
	verifications *verification.UseCase
}

func NewTaskHandler(tasks *task.UseCase, verifications *verification.UseCase) *TaskHandler {
	return &TaskHandler{tasks: tasks, verifications: verifications}
}

func (h *TaskHandler) Board(w http.ResponseWriter, r *http.Request) error {
	number, err := versionNumber(r)
	if err != nil {
		return err
	}
	board, err := h.tasks.Board(r.Context(), accessFrom(r.Context()), number)
	if err != nil {
		return err
	}
	noChange := board.NoChangeComments
	if noChange == nil {
		noChange = []int64{}
	}
	return httpx.JSON(w, http.StatusOK, taskBoardResponse{
		TasksStatus: nullable(string(board.TasksStatus)), Tasks: mapAll(board.Tasks, newTaskResponse), NoChangeComments: noChange,
	})
}

func (h *TaskHandler) Retry(w http.ResponseWriter, r *http.Request) error {
	number, err := versionNumber(r)
	if err != nil {
		return err
	}
	if err := h.tasks.Retry(r.Context(), accessFrom(r.Context()), number); err != nil {
		return err
	}
	return httpx.NoContent(w)
}

func (h *TaskHandler) Confirm(w http.ResponseWriter, r *http.Request) error {
	number, err := versionNumber(r)
	if err != nil {
		return err
	}
	id, err := httpx.PathInt(r, "taskId", domain.ErrTaskNotFound)
	if err != nil {
		return err
	}
	var input struct {
		Confirmation string `json:"confirmation"`
		Author       string `json:"author"`
	}
	if err := httpx.DecodeJSON(r, &input); err != nil {
		return err
	}
	view, err := h.tasks.Confirm(r.Context(), accessFrom(r.Context()), number, id, domain.Confirmation(input.Confirmation), input.Author)
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, newTaskResponse(view))
}

func (h *TaskHandler) RetryVerification(w http.ResponseWriter, r *http.Request) error {
	number, err := versionNumber(r)
	if err != nil {
		return err
	}
	id, err := httpx.PathInt(r, "taskId", domain.ErrTaskNotFound)
	if err != nil {
		return err
	}
	if err := h.verifications.Retry(r.Context(), accessFrom(r.Context()), number, id); err != nil {
		return err
	}
	return httpx.NoContent(w)
}

func (h *TaskHandler) Frame(w http.ResponseWriter, r *http.Request) error {
	number, err := versionNumber(r)
	if err != nil {
		return err
	}
	id, err := httpx.PathInt(r, "taskId", domain.ErrTaskNotFound)
	if err != nil {
		return err
	}
	path, err := h.verifications.Frame(r.Context(), accessFrom(r.Context()), number, id, domain.FrameSide(r.PathValue("side")))
	if err != nil {
		return err
	}
	return serveFile(w, r, path, "frame.jpg")
}
