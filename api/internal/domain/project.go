package domain

import (
	"encoding/base64"
	"fmt"
	"io"
	"time"
)

const (
	ProjectNameMaxLength   = 120
	ProjectClientMaxLength = 120
	ReviewTokenBytes       = 32
)

var (
	ErrProjectNotFound       = notFound("El proyecto no existe.").WithCode("project_not_found")
	ErrReviewLinkInvalid     = notFound("Este link de revisión no es válido.").WithCode("review_link_invalid")
	ErrProjectNameRequired   = invalid("Escribe el nombre del proyecto.").WithField("name")
	ErrProjectNameTooLong    = invalid("El nombre puede tener hasta 120 caracteres.").WithField("name")
	ErrProjectClientRequired = invalid("Escribe el nombre del cliente.").WithField("client")
	ErrProjectClientTooLong  = invalid("El nombre del cliente puede tener hasta 120 caracteres.").WithField("client")
	ErrProjectApproved       = conflict("El proyecto ya fue aprobado y no admite versiones nuevas.").WithCode("project_approved")
	ErrUploadProcessing      = conflict("La última versión todavía se está procesando.").WithCode("version_processing")
	ErrUploadInReview        = conflict("La última versión está en revisión: sube una nueva cuando el cliente pida cambios.").WithCode("upload_not_allowed")
	ErrUploadTasksNotReady   = conflict("Las tareas de la ronda anterior todavía no están listas.").WithCode("tasks_not_ready")
)

type ProjectStatus string

const (
	ProjectStatusNoVersions       ProjectStatus = "no_versions"
	ProjectStatusProcessing       ProjectStatus = "processing"
	ProjectStatusInReview         ProjectStatus = "in_review"
	ProjectStatusChangesRequested ProjectStatus = "changes_requested"
	ProjectStatusApproved         ProjectStatus = "approved"
)

type Project struct {
	ID          int64
	Name        string
	Client      string
	ReviewToken string
	CreatedBy   int64
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type ProjectDraft struct {
	Name   string
	Client string
}

type ProjectPermissions struct {
	Upload bool
}

type ProjectSummary struct {
	Project Project
	Latest  *Version
	Status  ProjectStatus
}

type ProjectDetail struct {
	Project     Project
	Versions    []Version
	Latest      *Version
	Status      ProjectStatus
	Permissions ProjectPermissions
}

func (d ProjectDraft) Normalize() (ProjectDraft, error) {
	name, client := cleanText(d.Name), cleanText(d.Client)
	switch {
	case name == "" || hasControl(name):
		return ProjectDraft{}, ErrProjectNameRequired
	case textLength(name) > ProjectNameMaxLength:
		return ProjectDraft{}, ErrProjectNameTooLong
	case client == "" || hasControl(client):
		return ProjectDraft{}, ErrProjectClientRequired
	case textLength(client) > ProjectClientMaxLength:
		return ProjectDraft{}, ErrProjectClientTooLong
	}
	return ProjectDraft{Name: name, Client: client}, nil
}

func NewReviewToken(random io.Reader) (string, error) {
	raw := make([]byte, ReviewTokenBytes)
	if _, err := io.ReadFull(random, raw); err != nil {
		return "", fmt.Errorf("read random bytes: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(raw), nil
}

func ValidReviewToken(token string) bool {
	decoded, err := base64.RawURLEncoding.Strict().DecodeString(token)
	return err == nil && len(decoded) == ReviewTokenBytes
}

func DeriveProjectStatus(latest *Version) ProjectStatus {
	switch {
	case latest == nil:
		return ProjectStatusNoVersions
	case latest.Status == VersionStatusProcessing:
		return ProjectStatusProcessing
	case latest.Decision == DecisionApproved:
		return ProjectStatusApproved
	case latest.Decision == DecisionChangesRequested:
		return ProjectStatusChangesRequested
	}
	return ProjectStatusInReview
}

func EnsureUpload(actor Actor, latest *Version) error {
	switch {
	case !actor.IsEditor():
		return ErrActionForbidden
	case latest == nil:
		return nil
	case latest.Status == VersionStatusProcessing:
		return ErrUploadProcessing
	case latest.Decision == DecisionApproved:
		return ErrProjectApproved
	case latest.Decision == DecisionNone:
		return ErrUploadInReview
	case latest.TasksStatus != TasksStatusReady:
		return ErrUploadTasksNotReady
	}
	return nil
}

func NewProjectPermissions(actor Actor, latest *Version) ProjectPermissions {
	return ProjectPermissions{Upload: EnsureUpload(actor, latest) == nil}
}
