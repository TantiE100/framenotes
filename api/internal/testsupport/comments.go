package testsupport

import (
	"context"
	"slices"
	"sync"

	"framenotes/api/internal/domain"
)

type Comments struct {
	Failures
	versions *Versions
	mu       sync.Mutex
	nextID   int64
	items    []domain.Comment
}

func NewComments(versions *Versions) *Comments {
	return &Comments{versions: versions}
}

func copyComment(comment domain.Comment) domain.Comment {
	comment.Drawing = slices.Clone(comment.Drawing)
	return comment
}

func (c *Comments) Add(comment domain.Comment) domain.Comment {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.nextID++
	comment.ID = c.nextID
	comment.CreatedAt = Now()
	comment.UpdatedAt = comment.CreatedAt
	c.items = append(c.items, copyComment(comment))
	return copyComment(comment)
}

func sortComments(comments []domain.Comment) []domain.Comment {
	slices.SortFunc(comments, func(a, b domain.Comment) int {
		if a.Frame != b.Frame {
			return a.Frame - b.Frame
		}
		return int(a.ID - b.ID)
	})
	return comments
}

func (c *Comments) Find(_ context.Context, id int64) (domain.Comment, error) {
	if err := c.check("Find"); err != nil {
		return domain.Comment{}, err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, comment := range c.items {
		if comment.ID == id {
			return copyComment(comment), nil
		}
	}
	return domain.Comment{}, domain.ErrCommentNotFound
}

func (c *Comments) ListByVersion(_ context.Context, versionID int64) ([]domain.Comment, error) {
	if err := c.check("ListByVersion"); err != nil {
		return nil, err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	var listed []domain.Comment
	for _, comment := range c.items {
		if comment.VersionID == versionID {
			listed = append(listed, copyComment(comment))
		}
	}
	return sortComments(listed), nil
}

func (c *Comments) ListByProject(ctx context.Context, projectID int64) ([]domain.Comment, error) {
	if err := c.check("ListByProject"); err != nil {
		return nil, err
	}
	versions, err := c.versions.ListByProject(ctx, projectID)
	if err != nil {
		return nil, err
	}
	var listed []domain.Comment
	for _, version := range versions {
		comments, err := c.ListByVersion(ctx, version.ID)
		if err != nil {
			return nil, err
		}
		listed = append(listed, comments...)
	}
	return listed, nil
}

func (c *Comments) Create(_ context.Context, versionID int64, draft domain.CommentDraft) (domain.Comment, error) {
	if err := c.check("Create"); err != nil {
		return domain.Comment{}, err
	}
	return c.Add(domain.Comment{VersionID: versionID, Frame: draft.Frame, Author: draft.Author, Body: draft.Body, Drawing: draft.Drawing}), nil
}

func (c *Comments) Update(_ context.Context, id int64, edit domain.CommentEdit) (domain.Comment, error) {
	if err := c.check("Update"); err != nil {
		return domain.Comment{}, err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	for i := range c.items {
		if c.items[i].ID == id {
			c.items[i].Body, c.items[i].Drawing, c.items[i].UpdatedAt = edit.Body, slices.Clone(edit.Drawing), Now()
			return copyComment(c.items[i]), nil
		}
	}
	return domain.Comment{}, domain.ErrCommentNotFound
}

func (c *Comments) Delete(_ context.Context, id int64) error {
	if err := c.check("Delete"); err != nil {
		return err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	for i := range c.items {
		if c.items[i].ID == id {
			c.items = slices.Delete(c.items, i, i+1)
			return nil
		}
	}
	return domain.ErrCommentNotFound
}

func (c *Comments) MarkNoChange(_ context.Context, ids []int64) error {
	if err := c.check("MarkNoChange"); err != nil {
		return err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	for i := range c.items {
		if slices.Contains(ids, c.items[i].ID) {
			c.items[i].NoChange = true
		}
	}
	return nil
}
