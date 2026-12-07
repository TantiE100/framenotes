package agent

import (
	"context"

	"framenotes/api/internal/application/editing"
	"framenotes/api/internal/domain"
)

const summaryLength = 120

func (e *execution) commitOf(presentation domain.Presentation, changes []domain.Change) editing.Commit {
	runID := e.run.ID
	return editing.Commit{Presentation: presentation, Author: domain.AuthorAgent, RunID: &runID, Summary: truncate(e.run.Request, summaryLength), Changes: changes}
}

func truncate(text string, limit int) string {
	runes := []rune(text)
	if len(runes) <= limit {
		return text
	}
	return string(runes[:limit-1]) + "…"
}

func (e *execution) noteRevision(revision *domain.Revision) {
	if revision != nil && e.run.RevisionID == nil {
		id := revision.ID
		e.run.RevisionID = &id
	}
}

func (e *execution) commit(ctx context.Context, mutate func(slides []domain.Slide) ([]domain.Slide, error), extra []domain.Change) (editing.Outcome, []domain.Slide, error) {
	var outcome editing.Outcome
	var before, after []domain.Slide
	err := e.service.Tx.InTx(ctx, func(ctx context.Context) error {
		presentation, err := e.service.Presentations.FindForUpdate(ctx, e.presentation.AccountID, e.presentation.ID)
		if err != nil {
			return err
		}
		if before, err = e.service.Slides.List(ctx, presentation.ID); err != nil {
			return err
		}
		next := before
		if mutate != nil {
			if next, err = mutate(before); err != nil {
				return err
			}
		}
		changes := append(domain.Diff(before, next), extra...)
		if outcome, err = e.service.Editing.Commit(ctx, e.commitOf(presentation, changes)); err != nil {
			return err
		}
		after, err = e.service.Slides.List(ctx, presentation.ID)
		return err
	})
	if err != nil {
		return editing.Outcome{}, nil, err
	}
	e.noteRevision(outcome.Revision)
	e.afterCommit(ctx, outcome, before, after)
	return outcome, after, nil
}

func (e *execution) afterCommit(ctx context.Context, outcome editing.Outcome, before, after []domain.Slide) {
	if current, err := e.service.Presentations.FindByID(ctx, e.presentation.ID); err == nil {
		e.presentation = current
	}
	positions := make([]domain.SlidePosition, len(after))
	for index, slide := range after {
		positions[index] = domain.SlidePosition{SlideID: slide.ID, Position: slide.Position}
	}
	byID := map[int64]domain.Slide{}
	for _, slide := range after {
		byID[slide.ID] = slide
	}
	for _, change := range outcome.Changes {
		if change.Kind == domain.ChangePresentationUpdated {
			continue
		}
		event := domain.SlideEvent{SlideID: change.SlideID, Positions: positions, Revision: outcome.Number}
		switch change.Kind {
		case domain.ChangeSlideCreated:
			slide := byID[change.SlideID]
			event.Change, event.Slide = domain.SlideCreated, &slide
		case domain.ChangeSlideDeleted:
			event.Change = domain.SlideDeleted
		default:
			slide := byID[change.SlideID]
			event.Slide = &slide
			event.Change = domain.SlideUpdated
			if change.Before != nil && change.After != nil && change.Before.Layout == change.After.Layout && domain.SameContent(change.Before.Content, change.After.Content) {
				event.Change = domain.SlideMoved
			}
		}
		if change.Kind != domain.ChangeSlideDeleted && !containsID(e.run.SlideIDs, change.SlideID) && event.Change != domain.SlideMoved {
			e.run.SlideIDs = append(e.run.SlideIDs, change.SlideID)
		}
		ids := append([]int64(nil), e.run.SlideIDs...)
		e.service.Events.Update(e.run.ID, func(run *domain.Run) { run.SlideIDs = ids }, &domain.RunEvent{Name: domain.EventSlide, Data: event})
	}
	_ = e.service.Agent.UpdateRun(ctx, e.run)
}

func (e *execution) publishPresentation(number int64) {
	event := domain.PresentationEvent{Title: e.presentation.Title, TemplateID: e.presentation.TemplateID, TemplateName: e.presentation.TemplateName, Theme: e.presentation.Theme, Revision: number}
	e.service.Events.Update(e.run.ID, nil, &domain.RunEvent{Name: domain.EventPresentation, Data: event})
}

func containsID(ids []int64, id int64) bool {
	for _, candidate := range ids {
		if candidate == id {
			return true
		}
	}
	return false
}
