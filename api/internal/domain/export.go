package domain

import (
	"strings"
	"time"
)

var (
	ErrExportNotFound = notFound("No encontramos esta exportación.").WithCode("export_not_found")
	ErrExportNotReady = conflict("La exportación todavía no está lista.").WithCode("export_not_ready")
	ErrExportExpired  = conflict("La exportación venció. Pide otra.").WithCode("export_expired")
	ErrExportFormat   = invalid("El formato es pdf o pptx.").WithField("format")
)

type ExportFormat string

const (
	ExportPDF  ExportFormat = "pdf"
	ExportPPTX ExportFormat = "pptx"
)

func (f ExportFormat) Valid() bool {
	return f == ExportPDF || f == ExportPPTX
}

func (f ExportFormat) MediaType() string {
	if f == ExportPDF {
		return "application/pdf"
	}
	return "application/vnd.openxmlformats-officedocument.presentationml.presentation"
}

type ExportStatus string

const (
	ExportQueued    ExportStatus = "queued"
	ExportRendering ExportStatus = "rendering"
	ExportReady     ExportStatus = "ready"
	ExportFailed    ExportStatus = "failed"
)

type Export struct {
	ID             int64
	PresentationID int64
	Revision       int64
	Format         ExportFormat
	Status         ExportStatus
	Failure        *string
	Path           string
	ByteSize       *int64
	FileName       string
	CreatedAt      time.Time
	FinishedAt     *time.Time
	ExpiresAt      *time.Time
}

func ExportFileName(title string, format ExportFormat) string {
	cleaned := strings.Map(func(r rune) rune {
		if strings.ContainsRune(`/\:*?"<>|`, r) || r < 32 {
			return -1
		}
		return r
	}, title)
	cleaned = truncateRunes(singleSpaced(cleaned), 80)
	if cleaned == "" {
		cleaned = "presentacion"
	}
	return cleaned + "." + string(format)
}
