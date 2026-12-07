package presentation

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"framenotes/api/internal/application/editing"
	"framenotes/api/internal/domain"
)

type SlideChange struct {
	Slide     domain.Slide
	Revision  int64
	Can       domain.Can
	UndoLabel *string
	RedoLabel *string
}

func (s *Service) EditSlide(ctx context.Context, accountID, id, slideID, revision int64, edits []domain.SlideEdit) (SlideChange, error) {
	if len(edits) == 0 || len(edits) > domain.MaxEditsPerRequest {
		return SlideChange{}, domain.ErrEditCount
	}
	var result domain.Slide
	var number int64
	_, err := s.Mutate(ctx, accountID, id, revision, func(ctx context.Context, presentation domain.Presentation) error {
		slides, err := s.slides.List(ctx, id)
		if err != nil {
			return err
		}
		index := slices.IndexFunc(slides, func(item domain.Slide) bool { return item.ID == slideID })
		if index < 0 {
			return domain.ErrSlideNotFound
		}
		original := slides[index]
		current := original
		catalog, err := s.calc.Catalog(ctx, id)
		if err != nil {
			return err
		}
		for _, edit := range edits {
			if !edit.Op.Valid() {
				return domain.ErrEditOp
			}
			if edit.Op == domain.EditSetImage {
				if _, err := s.assets.Find(ctx, id, edit.AssetID); err != nil {
					return err
				}
			}
			if current, err = current.ApplyEdit(edit); err != nil {
				return err
			}
			if edit.Op == domain.EditSetChart {
				element := &current.Content.Elements[mustIndex(current, edit.ElementID)]
				if err := s.calc.BuildChart(ctx, catalog, element); err != nil {
					return err
				}
			}
		}
		if err := current.ValidateStructure(false); err != nil {
			return err
		}
		current = current.Refresh()
		outcome, err := s.editing.Commit(ctx, editing.Commit{
			Presentation: presentation, Author: domain.AuthorUser, Summary: domain.EditSummary(edits, original, original.Position),
			Changes: domain.Diff(slides, replaceSlide(slides, current)), MergeSlide: slideID,
		})
		if err != nil {
			return err
		}
		number = outcome.Number
		result = current
		return nil
	})
	if err != nil {
		return SlideChange{}, err
	}
	return s.slideChange(ctx, accountID, id, slideID, number, result)
}

func mustIndex(slide domain.Slide, elementID string) int {
	index, _ := slide.Content.Element(elementID)
	return index
}

func replaceSlide(slides []domain.Slide, replacement domain.Slide) []domain.Slide {
	result := slices.Clone(slides)
	for index := range result {
		if result[index].ID == replacement.ID {
			result[index] = replacement
		}
	}
	return result
}

func (s *Service) slideChange(ctx context.Context, accountID, id, slideID, number int64, fallback domain.Slide) (SlideChange, error) {
	view, err := s.Get(ctx, accountID, id)
	if err != nil {
		return SlideChange{}, err
	}
	slide := fallback
	for _, item := range view.Slides {
		if item.ID == slideID {
			slide = item
		}
	}
	return SlideChange{Slide: slide, Revision: view.Presentation.Revision, Can: view.Can, UndoLabel: view.UndoLabel, RedoLabel: view.RedoLabel}, nil
}

func (s *Service) DuplicateSlide(ctx context.Context, accountID, id, slideID, revision int64) (SlideChange, error) {
	var created int64
	_, err := s.Mutate(ctx, accountID, id, revision, func(ctx context.Context, presentation domain.Presentation) error {
		slides, err := s.slides.List(ctx, id)
		if err != nil {
			return err
		}
		index := slices.IndexFunc(slides, func(item domain.Slide) bool { return item.ID == slideID })
		if index < 0 {
			return domain.ErrSlideNotFound
		}
		copied := slides[index].Clone()
		copied.ID = 0
		inserted, err := domain.InsertSlide(slides, slides[index].Position+1, copied)
		if err != nil {
			return err
		}
		outcome, err := s.editing.Commit(ctx, editing.Commit{
			Presentation: presentation, Author: domain.AuthorUser, Summary: fmt.Sprintf("Duplicó la diapositiva %d", slides[index].Position), Changes: domain.Diff(slides, inserted),
		})
		if err != nil {
			return err
		}
		for _, change := range outcome.Changes {
			if change.Kind == domain.ChangeSlideCreated {
				created = change.SlideID
			}
		}
		return nil
	})
	if err != nil {
		return SlideChange{}, err
	}
	if created == 0 {
		return SlideChange{}, errors.New("duplicated slide was not created")
	}
	return s.slideChange(ctx, accountID, id, created, 0, domain.Slide{})
}

func (s *Service) DeleteSlide(ctx context.Context, accountID, id, slideID, revision int64) (View, error) {
	return s.Mutate(ctx, accountID, id, revision, func(ctx context.Context, presentation domain.Presentation) error {
		slides, err := s.slides.List(ctx, id)
		if err != nil {
			return err
		}
		position := 0
		for _, item := range slides {
			if item.ID == slideID {
				position = item.Position
			}
		}
		remaining, err := domain.DeleteSlides(slides, []int64{slideID})
		if err != nil {
			return err
		}
		_, err = s.editing.Commit(ctx, editing.Commit{Presentation: presentation, Author: domain.AuthorUser, Summary: fmt.Sprintf("Eliminó la diapositiva %d", position), Changes: domain.Diff(slides, remaining)})
		return err
	})
}

func (s *Service) Reorder(ctx context.Context, accountID, id, revision int64, order []int64) (View, error) {
	return s.Mutate(ctx, accountID, id, revision, func(ctx context.Context, presentation domain.Presentation) error {
		slides, err := s.slides.List(ctx, id)
		if err != nil {
			return err
		}
		reordered, err := domain.ReorderSlides(slides, order)
		if err != nil {
			return err
		}
		_, err = s.editing.Commit(ctx, editing.Commit{Presentation: presentation, Author: domain.AuthorUser, Summary: "Reordenó las diapositivas", Changes: domain.Diff(slides, reordered)})
		return err
	})
}
