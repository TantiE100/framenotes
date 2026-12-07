package testsupport

import (
	"context"
	"slices"
	"sync"

	"framenotes/api/internal/domain"
)

type Tasks struct {
	Failures
	mu     sync.Mutex
	nextID int64
	items  []domain.Task
}

func NewTasks() *Tasks {
	return &Tasks{}
}

func copyTask(task domain.Task) domain.Task {
	task.CommentIDs = slices.Clone(task.CommentIDs)
	return task
}

func (t *Tasks) Add(task domain.Task) domain.Task {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.nextID++
	task.ID = t.nextID
	task.CreatedAt = Now()
	task.CommentIDs = slices.Clone(task.CommentIDs)
	slices.Sort(task.CommentIDs)
	t.items = append(t.items, task)
	return copyTask(task)
}

func (t *Tasks) Find(_ context.Context, id int64) (domain.Task, error) {
	if err := t.check("Find"); err != nil {
		return domain.Task{}, err
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	for _, task := range t.items {
		if task.ID == id {
			return copyTask(task), nil
		}
	}
	return domain.Task{}, domain.ErrTaskNotFound
}

func (t *Tasks) ListByProject(_ context.Context, projectID int64) ([]domain.Task, error) {
	if err := t.check("ListByProject"); err != nil {
		return nil, err
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	var listed []domain.Task
	for _, task := range t.items {
		if task.ProjectID == projectID {
			listed = append(listed, copyTask(task))
		}
	}
	slices.SortFunc(listed, func(a, b domain.Task) int {
		if a.AtMs != b.AtMs {
			return int(a.AtMs - b.AtMs)
		}
		return int(a.ID - b.ID)
	})
	return listed, nil
}

func (t *Tasks) Create(_ context.Context, draft domain.TaskDraft) (domain.Task, error) {
	if err := t.check("Create"); err != nil {
		return domain.Task{}, err
	}
	return t.Add(domain.Task{ProjectID: draft.ProjectID, VersionID: draft.VersionID, Title: draft.Title, AtMs: draft.AtMs, CommentIDs: draft.CommentIDs}), nil
}
