package presentation

import (
	"context"
	"path/filepath"
	"strings"

	"framenotes/api/internal/domain"
)

type remap struct {
	datasets map[int64]int64
	assets   map[int64]int64
	sources  map[int64]int64
}

func (s *Service) Duplicate(ctx context.Context, accountID, id int64) (View, error) {
	var created domain.Presentation
	err := s.tx.InTx(ctx, func(ctx context.Context) error {
		original, err := s.presentations.Find(ctx, accountID, id)
		if err != nil {
			return err
		}
		created, err = s.presentations.Create(ctx, domain.Presentation{
			AccountID: accountID, Title: domain.CopyTitle(original.Title), TemplateID: original.TemplateID, Theme: original.Theme, Prompt: original.Prompt, SearchText: original.SearchText,
		})
		if err != nil {
			return err
		}
		mapping, err := s.copyResources(ctx, original, created)
		if err != nil {
			return err
		}
		slides, err := s.slides.List(ctx, id)
		if err != nil {
			return err
		}
		copied := make([]domain.Slide, len(slides))
		for index, slide := range slides {
			copied[index] = remapSlide(slide, mapping)
		}
		if _, err := s.slides.CreateInitial(ctx, created.ID, copied); err != nil {
			return err
		}
		if original.Theme.LogoAssetID != nil {
			if mapped, found := mapping.assets[*original.Theme.LogoAssetID]; found {
				theme := original.Theme
				theme.LogoAssetID = &mapped
				return s.presentations.SetTheme(ctx, created.ID, theme)
			}
		}
		return nil
	})
	if err != nil {
		return View{}, err
	}
	return s.Get(ctx, accountID, created.ID)
}

func (s *Service) copyResources(ctx context.Context, from, to domain.Presentation) (remap, error) {
	mapping := remap{datasets: map[int64]int64{}, assets: map[int64]int64{}, sources: map[int64]int64{}}
	sources, err := s.sources.List(ctx, from.ID)
	if err != nil {
		return mapping, err
	}
	for _, item := range sources {
		chunks, err := s.sources.Chunks(ctx, item.ID)
		if err != nil {
			return mapping, err
		}
		item.PresentationID = to.ID
		duplicate, err := s.sources.Create(ctx, item)
		if err != nil {
			return mapping, err
		}
		if err := s.sources.ReplaceChunks(ctx, duplicate.ID, chunks); err != nil {
			return mapping, err
		}
		mapping.sources[item.ID] = duplicate.ID
	}
	datasets, err := s.datasets.List(ctx, from.ID)
	if err != nil {
		return mapping, err
	}
	for _, item := range datasets {
		path, err := s.store.Copy(ctx, item.Path, "datasets", item.ID*1000000+to.ID, strings.TrimPrefix(filepath.Ext(item.Path), "."))
		if err != nil {
			return mapping, err
		}
		duplicate, err := s.datasets.Copy(ctx, item.ID, to.ID, path)
		if err != nil {
			return mapping, err
		}
		mapping.datasets[item.ID] = duplicate.ID
	}
	assets, err := s.assets.List(ctx, from.ID)
	if err != nil {
		return mapping, err
	}
	for _, item := range assets {
		path, err := s.store.Copy(ctx, item.Path, "assets", item.ID*1000000+to.ID, strings.TrimPrefix(filepath.Ext(item.Path), "."))
		if err != nil {
			return mapping, err
		}
		item.PresentationID, item.Path = &to.ID, path
		duplicate, err := s.assets.Create(ctx, item)
		if err != nil {
			return mapping, err
		}
		mapping.assets[item.ID] = duplicate.ID
	}
	return mapping, nil
}

func remapQuery(query *domain.DataQuery, mapping remap) *domain.DataQuery {
	if query == nil {
		return nil
	}
	copied := *query
	if mapped, found := mapping.datasets[copied.DatasetID]; found {
		copied.DatasetID = mapped
	}
	return &copied
}

func remapSlide(slide domain.Slide, mapping remap) domain.Slide {
	next := slide.Clone()
	next.ID = 0
	for index := range next.Content.Elements {
		element := &next.Content.Elements[index]
		element.Query = remapQuery(element.Query, mapping)
		if mapped, found := mapping.assets[element.AssetID]; found {
			element.AssetID = mapped
		}
	}
	for key, figure := range next.Content.Figures {
		if figure.Formula != nil {
			formula := *figure.Formula
			formula.Operands = make([]domain.DataQuery, len(figure.Formula.Operands))
			for position, operand := range figure.Formula.Operands {
				formula.Operands[position] = *remapQuery(&operand, mapping)
			}
			figure.Formula = &formula
			next.Content.Figures[key] = figure
		}
	}
	for index := range next.Content.Citations {
		if id := next.Content.Citations[index].SourceID; id != nil {
			if mapped, found := mapping.sources[*id]; found {
				next.Content.Citations[index].SourceID = &mapped
			}
		}
	}
	return next
}
