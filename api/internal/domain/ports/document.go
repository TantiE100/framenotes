package ports

import (
	"context"

	"framenotes/api/internal/domain"
)

type PDFReader interface {
	PDF(ctx context.Context, path string) (domain.RawDocument, error)
}

type DOCXReader interface {
	DOCX(ctx context.Context, path string) (domain.RawDocument, error)
}

type SpreadsheetReader interface {
	Sheets(ctx context.Context, path, extension string) ([]domain.RawSheet, error)
}

type PresentationReader interface {
	Facts(ctx context.Context, path string) (domain.PPTXFacts, error)
}
