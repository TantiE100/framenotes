package presentation

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"framenotes/api/internal/domain"
)

func (s *Service) Undo(ctx context.Context, accountID, id, revision int64) (View, error) {
	return s.Mutate(ctx, accountID, id, revision, func(ctx context.Context, presentation domain.Presentation) error {
		_, _, err := s.editing.Undo(ctx, presentation)
		return err
	})
}

func (s *Service) Redo(ctx context.Context, accountID, id, revision int64) (View, error) {
	return s.Mutate(ctx, accountID, id, revision, func(ctx context.Context, presentation domain.Presentation) error {
		_, _, err := s.editing.Redo(ctx, presentation)
		return err
	})
}

type RevisionPage struct {
	Items []domain.Revision
	Next  *string
}

func (s *Service) Revisions(ctx context.Context, accountID, id int64, cursor string) (RevisionPage, error) {
	if _, err := s.presentations.Find(ctx, accountID, id); err != nil {
		return RevisionPage{}, err
	}
	before, err := parseID(cursor)
	if err != nil {
		return RevisionPage{}, err
	}
	page, err := s.revisionsRepo.Page(ctx, id, before, domain.PageSizeRevisions)
	if err != nil {
		return RevisionPage{}, err
	}
	items, err := s.editing.Describe(ctx, id, page.Items)
	if err != nil {
		return RevisionPage{}, err
	}
	result := RevisionPage{Items: items}
	if page.More && len(items) > 0 {
		next := strconv.FormatInt(items[len(items)-1].ID, 10)
		result.Next = &next
	}
	return result, nil
}

func parseID(cursor string) (int64, error) {
	if cursor == "" {
		return 0, nil
	}
	id, err := strconv.ParseInt(cursor, 10, 64)
	if err != nil || id < 1 {
		return 0, domain.ErrCursorInvalid
	}
	return id, nil
}

func (s *Service) Restore(ctx context.Context, accountID, id, revisionID, revision int64) (View, error) {
	return s.Mutate(ctx, accountID, id, revision, func(ctx context.Context, presentation domain.Presentation) error {
		target, err := s.revisionsRepo.Find(ctx, id, revisionID)
		if err != nil {
			return err
		}
		_, err = s.editing.Restore(ctx, presentation, target, fmt.Sprintf("Restauró la versión %d", target.Number))
		return err
	})
}

func (s *Service) Revert(ctx context.Context, accountID, id, revisionID, revision int64) (View, error) {
	return s.Mutate(ctx, accountID, id, revision, func(ctx context.Context, presentation domain.Presentation) error {
		target, err := s.revisionsRepo.Find(ctx, id, revisionID)
		if err != nil {
			return err
		}
		_, err = s.editing.Revert(ctx, presentation, target, "Revirtió: "+target.Summary)
		return err
	})
}

type Messages struct {
	Items []domain.Message
	Next  *string
}

func (s *Service) Messages(ctx context.Context, accountID, id int64, cursor string) (Messages, error) {
	if _, err := s.presentations.Find(ctx, accountID, id); err != nil {
		return Messages{}, err
	}
	before, err := parseID(cursor)
	if err != nil {
		return Messages{}, err
	}
	runs, more, err := s.agent.RunPage(ctx, id, before, domain.PageSizeMessages/2)
	if err != nil {
		return Messages{}, err
	}
	result := Messages{}
	for index := len(runs) - 1; index >= 0; index-- {
		run := runs[index]
		result.Items = append(result.Items, domain.Message{ID: domain.UserMessageID(run.ID), Role: "user", Text: run.Request, Selection: run.Selection, CreatedAt: run.StartedAt})
		reply := run
		result.Items = append(result.Items, domain.Message{ID: domain.AssistantMessageID(run.ID), Role: "assistant", Text: run.Text, Run: &reply, CreatedAt: replyTime(run)})
	}
	if more && len(runs) > 0 {
		next := strconv.FormatInt(runs[len(runs)-1].ID, 10)
		result.Next = &next
	}
	return result, nil
}

func replyTime(run domain.Run) time.Time {
	if run.FinishedAt != nil {
		return *run.FinishedAt
	}
	return run.StartedAt
}
