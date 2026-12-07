package shared

import (
	"context"

	"framenotes/api/internal/application/asset"
	"framenotes/api/internal/domain"
	"framenotes/api/internal/domain/ports"
)

type Service struct {
	Presentations ports.PresentationRepository
	Slides        ports.SlideRepository
	Assets        *asset.Service
}

type View struct {
	Presentation domain.Presentation
	Slides       []domain.Slide
}

func (s *Service) Get(ctx context.Context, token string) (View, error) {
	presentation, err := s.Presentations.FindByShareToken(ctx, token)
	if err != nil {
		return View{}, domain.ErrShareInvalid
	}
	slides, err := s.Slides.List(ctx, presentation.ID)
	if err != nil {
		return View{}, err
	}
	return View{Presentation: presentation, Slides: slides}, nil
}

func (s *Service) Image(ctx context.Context, token string, id int64) (asset.File, error) {
	view, err := s.Get(ctx, token)
	if err != nil {
		return asset.File{}, err
	}
	for _, allowed := range domain.ImageAssetIDs(view.Slides, view.Presentation.Theme) {
		if allowed == id {
			return s.Assets.Open(ctx, view.Presentation.ID, id)
		}
	}
	return asset.File{}, domain.ErrAssetNotFound
}
