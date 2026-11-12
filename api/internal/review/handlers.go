package review

import (
	"errors"
	"net/http"

	"framenotes/internal/httpx"
	"framenotes/internal/messages"
)

type Handler struct {
	repo *Repository
}

func NewHandler(repo *Repository) *Handler {
	return &Handler{repo: repo}
}

func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/projects", httpx.Handle(h.listProjects))
	mux.HandleFunc("GET /api/projects/{id}", httpx.Handle(h.getProject))
	mux.HandleFunc("GET /api/versions", httpx.Handle(h.listVersions))
	mux.HandleFunc("GET /api/versions/{id}", httpx.Handle(h.getVersion))
	mux.HandleFunc("GET /api/versions/{id}/comments", httpx.Handle(h.listVersionComments))
	mux.HandleFunc("POST /api/versions/{id}/comments", httpx.Handle(h.createComment))
	mux.HandleFunc("POST /api/versions/{id}/approve", httpx.Handle(h.decide(StatusApproved)))
	mux.HandleFunc("POST /api/versions/{id}/request-changes", httpx.Handle(h.decide(StatusChangesRequested)))
	mux.HandleFunc("GET /api/comments", httpx.Handle(h.listComments))
	mux.HandleFunc("PATCH /api/comments/{id}", httpx.Handle(h.updateComment))
	mux.HandleFunc("DELETE /api/comments/{id}", httpx.Handle(h.deleteComment))
	mux.HandleFunc("POST /api/reset", httpx.Handle(h.reset))
}

func orNotFound(err error, message string) error {
	if errors.Is(err, ErrNotFound) {
		return httpx.NewError(http.StatusNotFound, message)
	}
	return err
}

func (h *Handler) listProjects(w http.ResponseWriter, r *http.Request) error {
	projects, err := h.repo.ListProjects(r.Context())
	if err != nil {
		return err
	}
	httpx.JSON(w, http.StatusOK, projects)
	return nil
}

func (h *Handler) getProject(w http.ResponseWriter, r *http.Request) error {
	project, err := h.repo.GetProject(r.Context(), r.PathValue("id"))
	if err != nil {
		return orNotFound(err, messages.ProjectNotFound)
	}
	versions, err := h.repo.ListVersions(r.Context(), project.ID)
	if err != nil {
		return err
	}
	httpx.JSON(w, http.StatusOK, ProjectDetail{Project: project, Versions: versions})
	return nil
}

func (h *Handler) listVersions(w http.ResponseWriter, r *http.Request) error {
	versions, err := h.repo.ListVersions(r.Context(), r.URL.Query().Get("projectId"))
	if err != nil {
		return err
	}
	httpx.JSON(w, http.StatusOK, versions)
	return nil
}

func (h *Handler) getVersion(w http.ResponseWriter, r *http.Request) error {
	version, err := h.repo.GetVersion(r.Context(), r.PathValue("id"))
	if err != nil {
		return orNotFound(err, messages.VersionNotFound)
	}
	httpx.JSON(w, http.StatusOK, version)
	return nil
}

func (h *Handler) listVersionComments(w http.ResponseWriter, r *http.Request) error {
	version, err := h.repo.GetVersion(r.Context(), r.PathValue("id"))
	if err != nil {
		return orNotFound(err, messages.VersionNotFound)
	}
	comments, err := h.repo.ListComments(r.Context(), version.ID)
	if err != nil {
		return err
	}
	httpx.JSON(w, http.StatusOK, comments)
	return nil
}

func (h *Handler) createComment(w http.ResponseWriter, r *http.Request) error {
	version, err := h.repo.GetVersion(r.Context(), r.PathValue("id"))
	if err != nil {
		return orNotFound(err, messages.VersionNotFound)
	}
	var body newCommentBody
	if err := httpx.Decode(w, r, &body); err != nil {
		return err
	}
	input, err := body.validate(version.ID)
	if err != nil {
		return err
	}
	comment, err := h.repo.AddComment(r.Context(), input)
	if err != nil {
		return err
	}
	httpx.JSON(w, http.StatusCreated, comment)
	return nil
}

func (h *Handler) decide(status string) httpx.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) error {
		version, err := h.repo.GetVersion(r.Context(), r.PathValue("id"))
		if err != nil {
			return orNotFound(err, messages.VersionNotFound)
		}
		var body decisionBody
		if err := httpx.Decode(w, r, &body); err != nil {
			return err
		}
		by, err := body.validate()
		if err != nil {
			return err
		}
		updated, err := h.repo.Decide(r.Context(), version.ID, status, by)
		if err != nil {
			return err
		}
		httpx.JSON(w, http.StatusOK, updated)
		return nil
	}
}

func (h *Handler) listComments(w http.ResponseWriter, r *http.Request) error {
	comments, err := h.repo.ListComments(r.Context(), r.URL.Query().Get("versionId"))
	if err != nil {
		return err
	}
	httpx.JSON(w, http.StatusOK, comments)
	return nil
}

func (h *Handler) updateComment(w http.ResponseWriter, r *http.Request) error {
	comment, err := h.repo.GetComment(r.Context(), r.PathValue("id"))
	if err != nil {
		return orNotFound(err, messages.CommentNotFound)
	}
	var body resolvedBody
	if err := httpx.Decode(w, r, &body); err != nil {
		return err
	}
	if body.Resolved == nil {
		return badRequest(messages.MissingResolved)
	}
	updated, err := h.repo.SetResolved(r.Context(), comment.ID, *body.Resolved)
	if err != nil {
		return orNotFound(err, messages.CommentNotFound)
	}
	httpx.JSON(w, http.StatusOK, updated)
	return nil
}

func (h *Handler) deleteComment(w http.ResponseWriter, r *http.Request) error {
	if err := h.repo.DeleteComment(r.Context(), r.PathValue("id")); err != nil {
		return orNotFound(err, messages.CommentNotFound)
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (h *Handler) reset(w http.ResponseWriter, r *http.Request) error {
	if err := h.repo.Reset(r.Context()); err != nil {
		return err
	}
	httpx.JSON(w, http.StatusOK, map[string]bool{"ok": true})
	return nil
}
