package rest

import (
	"net/http"
	"time"

	"framenotes/api/internal/application/comment"
	"framenotes/api/internal/domain"
	"framenotes/api/internal/platform/httpx"
)

type commentResponse struct {
	ID        int64            `json:"id"`
	Frame     int              `json:"frame"`
	Author    string           `json:"author"`
	Body      string           `json:"body"`
	Drawing   []strokeResponse `json:"drawing"`
	NoChange  bool             `json:"no_change"`
	CreatedAt time.Time        `json:"created_at"`
	UpdatedAt time.Time        `json:"updated_at"`
}

func newCommentResponse(found domain.Comment) commentResponse {
	return commentResponse{
		ID: found.ID, Frame: found.Frame, Author: found.Author, Body: found.Body, Drawing: newDrawingResponse(found.Drawing),
		NoChange: found.NoChange, CreatedAt: found.CreatedAt, UpdatedAt: found.UpdatedAt,
	}
}

type CommentHandler struct {
	useCase *comment.UseCase
}

func NewCommentHandler(useCase *comment.UseCase) *CommentHandler {
	return &CommentHandler{useCase: useCase}
}

func (h *CommentHandler) List(w http.ResponseWriter, r *http.Request) error {
	number, err := versionNumber(r)
	if err != nil {
		return err
	}
	comments, err := h.useCase.List(r.Context(), accessFrom(r.Context()), number)
	if err != nil {
		return err
	}
	return httpx.Items(w, mapAll(comments, newCommentResponse))
}

func (h *CommentHandler) Create(w http.ResponseWriter, r *http.Request) error {
	number, err := versionNumber(r)
	if err != nil {
		return err
	}
	var input struct {
		Frame   int              `json:"frame"`
		Author  string           `json:"author"`
		Body    string           `json:"body"`
		Drawing []strokeResponse `json:"drawing"`
	}
	if err := httpx.DecodeJSON(r, &input); err != nil {
		return err
	}
	access := accessFrom(r.Context())
	created, err := h.useCase.Create(r.Context(), access, number, domain.CommentDraft{
		Frame: input.Frame, Author: input.Author, Body: input.Body, Drawing: drawingFrom(input.Drawing),
	})
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusCreated, newCommentResponse(created))
}

func (h *CommentHandler) Update(w http.ResponseWriter, r *http.Request) error {
	number, err := versionNumber(r)
	if err != nil {
		return err
	}
	id, err := httpx.PathInt(r, "commentId", domain.ErrCommentNotFound)
	if err != nil {
		return err
	}
	var input struct {
		Body    string           `json:"body"`
		Drawing []strokeResponse `json:"drawing"`
	}
	if err := httpx.DecodeJSON(r, &input); err != nil {
		return err
	}
	updated, err := h.useCase.Update(r.Context(), accessFrom(r.Context()), number, id, domain.CommentEdit{Body: input.Body, Drawing: drawingFrom(input.Drawing)})
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, newCommentResponse(updated))
}

func (h *CommentHandler) Delete(w http.ResponseWriter, r *http.Request) error {
	number, err := versionNumber(r)
	if err != nil {
		return err
	}
	id, err := httpx.PathInt(r, "commentId", domain.ErrCommentNotFound)
	if err != nil {
		return err
	}
	if err := h.useCase.Delete(r.Context(), accessFrom(r.Context()), number, id); err != nil {
		return err
	}
	return httpx.NoContent(w)
}
