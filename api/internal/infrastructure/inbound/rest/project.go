package rest

import (
	"fmt"
	"net/http"
	"time"

	"framenotes/api/internal/application/project"
	"framenotes/api/internal/domain"
	"framenotes/api/internal/platform/httpx"
	"framenotes/api/internal/platform/session"
)

type projectSummaryResponse struct {
	ID        int64            `json:"id"`
	Name      string           `json:"name"`
	Client    string           `json:"client"`
	Status    string           `json:"status"`
	Latest    *versionResponse `json:"latest"`
	CreatedAt time.Time        `json:"created_at"`
	UpdatedAt time.Time        `json:"updated_at"`
}

func newProjectSummaryResponse(summary domain.ProjectSummary) projectSummaryResponse {
	response := projectSummaryResponse{
		ID: summary.Project.ID, Name: summary.Project.Name, Client: summary.Project.Client,
		Status: string(summary.Status), CreatedAt: summary.Project.CreatedAt, UpdatedAt: summary.Project.UpdatedAt,
	}
	if summary.Latest != nil {
		latest := newVersionResponse(*summary.Latest)
		response.Latest = &latest
	}
	return response
}

type uploadLimitsResponse struct {
	MaxBytes      int64    `json:"max_bytes"`
	MaxDurationMs int64    `json:"max_duration_ms"`
	Formats       []string `json:"formats"`
}

type projectDetailResponse struct {
	ID           int64                 `json:"id"`
	Name         string                `json:"name"`
	Client       string                `json:"client"`
	Status       string                `json:"status"`
	ReviewToken  *string               `json:"review_token"`
	Versions     []versionResponse     `json:"versions"`
	LatestNumber *int                  `json:"latest_number"`
	Can          projectCanResponse    `json:"can"`
	UploadLimits *uploadLimitsResponse `json:"upload_limits"`
	CreatedAt    time.Time             `json:"created_at"`
	UpdatedAt    time.Time             `json:"updated_at"`
}

type projectCanResponse struct {
	Upload bool `json:"upload"`
}

func newProjectDetailResponse(detail domain.ProjectDetail, actor domain.Actor) projectDetailResponse {
	response := projectDetailResponse{
		ID: detail.Project.ID, Name: detail.Project.Name, Client: detail.Project.Client, Status: string(detail.Status),
		Versions: mapAll(detail.Versions, newVersionResponse), Can: projectCanResponse{Upload: detail.Permissions.Upload},
		CreatedAt: detail.Project.CreatedAt, UpdatedAt: detail.Project.UpdatedAt,
	}
	if detail.Latest != nil {
		response.LatestNumber = &detail.Latest.Number
	}
	if actor.IsEditor() {
		response.ReviewToken = &detail.Project.ReviewToken
		response.UploadLimits = &uploadLimitsResponse{
			MaxBytes: domain.UploadMaxBytes, MaxDurationMs: domain.UploadMaxDurationMs, Formats: uploadFormats,
		}
	}
	return response
}

type ProjectHandler struct {
	useCase *project.UseCase
}

func NewProjectHandler(useCase *project.UseCase) *ProjectHandler {
	return &ProjectHandler{useCase: useCase}
}

func (h *ProjectHandler) List(w http.ResponseWriter, r *http.Request) error {
	summaries, err := h.useCase.List(r.Context())
	if err != nil {
		return err
	}
	return httpx.Items(w, mapAll(summaries, newProjectSummaryResponse))
}

func (h *ProjectHandler) Create(w http.ResponseWriter, r *http.Request) error {
	var input struct {
		Name   string `json:"name"`
		Client string `json:"client"`
	}
	if err := httpx.DecodeJSON(r, &input); err != nil {
		return err
	}
	created, err := h.useCase.Create(r.Context(), session.EditorID(r.Context()), domain.ProjectDraft{Name: input.Name, Client: input.Client})
	if err != nil {
		return err
	}
	detail, err := h.useCase.Detail(r.Context(), domain.ProjectAccess{ProjectID: created.ID, Actor: domain.Actor{Kind: domain.ActorKindEditor, EditorID: session.EditorID(r.Context())}})
	if err != nil {
		return err
	}
	return httpx.Created(w, publicLocation(fmt.Sprintf("/projects/%d", created.ID)), newProjectDetailResponse(detail, domain.Actor{Kind: domain.ActorKindEditor}))
}

func (h *ProjectHandler) Detail(w http.ResponseWriter, r *http.Request) error {
	access := accessFrom(r.Context())
	detail, err := h.useCase.Detail(r.Context(), access)
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, newProjectDetailResponse(detail, access.Actor))
}
