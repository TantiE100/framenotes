package ports

import (
	"context"

	"framenotes/api/internal/domain"
)

type RenderImage struct {
	MediaType string
	Data      []byte
}

type RenderDocument struct {
	Format domain.ExportFormat
	Title  string
	Author string
	Theme  domain.Theme
	Slides []domain.Slide
	Images map[int64]RenderImage
}

type Renderer interface {
	Render(ctx context.Context, document RenderDocument) ([]byte, error)
}
