package editing

import (
	"context"
	"slices"
	"time"

	"framenotes/api/internal/domain"
	"framenotes/api/internal/domain/ports"
)

type Clock func() time.Time

type Service struct {
	presentations ports.PresentationRepository
	slides        ports.SlideRepository
	revisions     ports.RevisionRepository
	now           Clock
}

func New(presentations ports.PresentationRepository, slides ports.SlideRepository, revisions ports.RevisionRepository, now Clock) *Service {
	return &Service{presentations: presentations, slides: slides, revisions: revisions, now: now}
}

type Commit struct {
	Presentation domain.Presentation
	Author       domain.Author
	RunID        *int64
	Summary      string
	Changes      []domain.Change
	MergeSlide   int64
}

type Outcome struct {
	Number   int64
	Revision *domain.Revision
	Changes  []domain.Change
}

func (s *Service) Commit(ctx context.Context, commit Commit) (Outcome, error) {
	if len(commit.Changes) == 0 {
		return Outcome{Number: commit.Presentation.Revision}, nil
	}
	applied, err := s.apply(ctx, commit.Presentation.ID, commit.Changes)
	if err != nil {
		return Outcome{}, err
	}
	number, err := s.touch(ctx, commit.Presentation.ID)
	if err != nil {
		return Outcome{}, err
	}
	if err := s.revisions.DeleteUndone(ctx, commit.Presentation.ID); err != nil {
		return Outcome{}, err
	}
	head, err := s.revisions.Head(ctx, commit.Presentation.ID)
	if err != nil {
		return Outcome{}, err
	}
	if head != nil && s.mergeable(*head, commit) {
		head.Changes = domain.MergeChanges(head.Changes, applied)
		head.Number = number
		if err := s.revisions.Update(ctx, *head); err != nil {
			return Outcome{}, err
		}
		return Outcome{Number: number, Revision: head, Changes: applied}, nil
	}
	created, err := s.revisions.Create(ctx, domain.Revision{
		PresentationID: commit.Presentation.ID, Number: number, Author: commit.Author, RunID: commit.RunID, Summary: commit.Summary, Changes: applied,
	})
	if err != nil {
		return Outcome{}, err
	}
	return Outcome{Number: number, Revision: &created, Changes: applied}, nil
}

func (s *Service) mergeable(head domain.Revision, commit Commit) bool {
	if commit.RunID != nil {
		return head.RunID != nil && *head.RunID == *commit.RunID
	}
	return head.MergeableWith(commit.Author, commit.Summary, commit.MergeSlide, s.now())
}

func (s *Service) apply(ctx context.Context, presentationID int64, changes []domain.Change) ([]domain.Change, error) {
	var slideChanges []domain.Change
	indexes := make([]int, 0, len(changes))
	for index, change := range changes {
		if change.Kind != domain.ChangePresentationUpdated {
			slideChanges = append(slideChanges, change)
			indexes = append(indexes, index)
		}
	}
	appliedSlides, err := s.slides.Apply(ctx, presentationID, slideChanges)
	if err != nil {
		return nil, err
	}
	if err := s.slides.Compact(ctx, presentationID); err != nil {
		return nil, err
	}
	applied := slices.Clone(changes)
	for position, index := range indexes {
		applied[index] = appliedSlides[position]
	}
	for _, change := range applied {
		if change.Kind == domain.ChangePresentationUpdated {
			if err := s.presentations.SetDesign(ctx, presentationID, change.AfterState.TemplateID, change.AfterState.Theme); err != nil {
				return nil, err
			}
			if err := s.presentations.SetTitle(ctx, presentationID, change.AfterState.Title); err != nil {
				return nil, err
			}
		}
	}
	return applied, nil
}

func (s *Service) touch(ctx context.Context, presentationID int64) (int64, error) {
	slides, err := s.slides.List(ctx, presentationID)
	if err != nil {
		return 0, err
	}
	return s.presentations.Touch(ctx, presentationID, domain.SearchTextOf(slides))
}

func (s *Service) Check(presentation domain.Presentation, revision int64) error {
	if presentation.Revision != revision {
		return domain.ErrRevisionConflict
	}
	return nil
}

func (s *Service) Undo(ctx context.Context, presentation domain.Presentation) (domain.Revision, int64, error) {
	head, err := s.revisions.Head(ctx, presentation.ID)
	if err != nil {
		return domain.Revision{}, 0, err
	}
	if head == nil {
		return domain.Revision{}, 0, domain.ErrNothingToUndo
	}
	if _, err := s.apply(ctx, presentation.ID, domain.InvertChanges(head.Changes)); err != nil {
		return domain.Revision{}, 0, err
	}
	at := s.now()
	if err := s.revisions.MarkUndone(ctx, head.ID, &at); err != nil {
		return domain.Revision{}, 0, err
	}
	number, err := s.touch(ctx, presentation.ID)
	head.UndoneAt = &at
	return *head, number, err
}

func (s *Service) Redo(ctx context.Context, presentation domain.Presentation) (domain.Revision, int64, error) {
	next, err := s.revisions.NextToRedo(ctx, presentation.ID)
	if err != nil {
		return domain.Revision{}, 0, err
	}
	if next == nil {
		return domain.Revision{}, 0, domain.ErrNothingToRedo
	}
	if _, err := s.apply(ctx, presentation.ID, next.Changes); err != nil {
		return domain.Revision{}, 0, err
	}
	if err := s.revisions.MarkUndone(ctx, next.ID, nil); err != nil {
		return domain.Revision{}, 0, err
	}
	number, err := s.touch(ctx, presentation.ID)
	next.UndoneAt = nil
	return *next, number, err
}

func (s *Service) Labels(ctx context.Context, presentationID int64) (undo, redo *string, err error) {
	head, err := s.revisions.Head(ctx, presentationID)
	if err != nil {
		return nil, nil, err
	}
	next, err := s.revisions.NextToRedo(ctx, presentationID)
	if err != nil {
		return nil, nil, err
	}
	if head != nil {
		undo = &head.Summary
	}
	if next != nil {
		redo = &next.Summary
	}
	return undo, redo, nil
}

func (s *Service) later(ctx context.Context, presentationID, number int64) ([]domain.Revision, error) {
	revisions, err := s.revisions.After(ctx, presentationID, number)
	if err != nil {
		return nil, err
	}
	live := revisions[:0]
	for _, revision := range revisions {
		if revision.UndoneAt == nil {
			live = append(live, revision)
		}
	}
	return live, nil
}

func (s *Service) Describe(ctx context.Context, presentationID int64, revisions []domain.Revision) ([]domain.Revision, error) {
	head, err := s.revisions.Head(ctx, presentationID)
	if err != nil {
		return nil, err
	}
	for index := range revisions {
		revision := &revisions[index]
		revision.CanRestore = revision.UndoneAt == nil && (head == nil || head.ID != revision.ID)
		if revision.UndoneAt != nil {
			continue
		}
		later, err := s.later(ctx, presentationID, revision.Number)
		if err != nil {
			return nil, err
		}
		var others [][]domain.Change
		for _, item := range later {
			others = append(others, item.Changes)
		}
		revision.CanRevert = len(revision.Changes) > 0 && !domain.ConflictsWith(revision.Changes, others)
	}
	return revisions, nil
}

func (s *Service) Restore(ctx context.Context, presentation domain.Presentation, target domain.Revision, summary string) (Outcome, error) {
	if target.UndoneAt != nil {
		return Outcome{}, domain.ErrRevisionNotFound
	}
	current, err := s.slides.List(ctx, presentation.ID)
	if err != nil {
		return Outcome{}, err
	}
	later, err := s.later(ctx, presentation.ID, target.Number)
	if err != nil {
		return Outcome{}, err
	}
	state := slices.Clone(current)
	for index := len(later) - 1; index >= 0; index-- {
		state = domain.ApplyChanges(state, domain.InvertChanges(later[index].Changes))
	}
	changes := domain.Diff(current, domain.Renumber(state))
	if first := firstPresentationChange(later); first != nil {
		after := *first.BeforeState
		now := domain.PresentationState{Title: presentation.Title, TemplateID: presentation.TemplateID, Theme: presentation.Theme}
		if after.Title != now.Title || after.TemplateID != now.TemplateID && (after.TemplateID == nil || now.TemplateID == nil || *after.TemplateID != *now.TemplateID) || !sameTheme(after.Theme, now.Theme) {
			changes = append(changes, domain.Change{Kind: domain.ChangePresentationUpdated, BeforeState: &now, AfterState: &after})
		}
	}
	return s.Commit(ctx, Commit{Presentation: presentation, Author: domain.AuthorSystem, Summary: summary, Changes: changes})
}

func firstPresentationChange(revisions []domain.Revision) *domain.Change {
	for _, revision := range revisions {
		for _, change := range revision.Changes {
			if change.Kind == domain.ChangePresentationUpdated {
				found := change
				return &found
			}
		}
	}
	return nil
}

func sameTheme(a, b domain.Theme) bool {
	return a.Family == b.Family && a.Colors == b.Colors && slices.Equal(a.Palette, b.Palette) && a.Fonts == b.Fonts && a.Transition == b.Transition &&
		(a.LogoAssetID == nil) == (b.LogoAssetID == nil) && (a.LogoAssetID == nil || *a.LogoAssetID == *b.LogoAssetID)
}

func (s *Service) Revert(ctx context.Context, presentation domain.Presentation, target domain.Revision, summary string) (Outcome, error) {
	if target.UndoneAt != nil {
		return Outcome{}, domain.ErrRevisionNotFound
	}
	later, err := s.later(ctx, presentation.ID, target.Number)
	if err != nil {
		return Outcome{}, err
	}
	var others [][]domain.Change
	for _, item := range later {
		others = append(others, item.Changes)
	}
	if domain.ConflictsWith(target.Changes, others) {
		return Outcome{}, domain.ErrRevisionConflictHistory
	}
	current, err := s.slides.List(ctx, presentation.ID)
	if err != nil {
		return Outcome{}, err
	}
	result := domain.ApplyChanges(current, domain.InvertChanges(target.Changes))
	slices.SortStableFunc(result, func(a, b domain.Slide) int {
		if a.Position != b.Position {
			return a.Position - b.Position
		}
		return int(a.ID - b.ID)
	})
	changes := domain.Diff(current, domain.Renumber(result))
	for _, change := range target.Changes {
		if change.Kind == domain.ChangePresentationUpdated {
			now := domain.PresentationState{Title: presentation.Title, TemplateID: presentation.TemplateID, Theme: presentation.Theme}
			changes = append(changes, domain.Change{Kind: domain.ChangePresentationUpdated, BeforeState: &now, AfterState: change.BeforeState})
		}
	}
	return s.Commit(ctx, Commit{Presentation: presentation, Author: domain.AuthorSystem, Summary: summary, Changes: changes})
}

func (s *Service) Touch(ctx context.Context, presentationID int64) (int64, error) {
	return s.touch(ctx, presentationID)
}
