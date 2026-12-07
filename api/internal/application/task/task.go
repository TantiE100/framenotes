package task

import (
	"context"
	"fmt"
	"time"

	"framenotes/api/internal/application/resolve"
	"framenotes/api/internal/domain"
	"framenotes/api/internal/domain/ports"
)

type Dependencies struct {
	Meetings  ports.MeetingRepository
	Speakers  ports.SpeakerRepository
	Tasks     ports.TaskRepository
	FollowUps ports.FollowUpRepository
	Tx        ports.Transactor
	Now       func() time.Time
}

type Service struct {
	Dependencies
	resolver resolve.Resolver
}

func NewService(dependencies Dependencies) *Service {
	return &Service{
		Dependencies: dependencies,
		resolver:     resolve.Resolver{Meetings: dependencies.Meetings, Speakers: dependencies.Speakers, FollowUps: dependencies.FollowUps},
	}
}

func (s *Service) views(ctx context.Context, accountID int64) ([]domain.TaskView, error) {
	tasks, err := s.Tasks.ListByAccount(ctx, accountID)
	if err != nil {
		return nil, fmt.Errorf("list tasks: %w", err)
	}
	return s.resolver.TaskViews(ctx, accountID, tasks, true)
}

func (s *Service) List(ctx context.Context, accountID int64, filter domain.TaskFilter) ([]domain.TaskView, error) {
	if !filter.Status.Valid() {
		return nil, domain.ErrTaskStatusInvalid
	}
	if err := domain.ValidateOwnerKey(filter.OwnerKey); err != nil {
		return nil, err
	}
	views, err := s.views(ctx, accountID)
	if err != nil {
		return nil, err
	}
	selected := domain.SelectTasks(views, filter)
	if selected == nil {
		selected = []domain.TaskView{}
	}
	return selected, nil
}

func (s *Service) Filters(ctx context.Context, accountID int64) (domain.TaskFilters, error) {
	views, err := s.views(ctx, accountID)
	if err != nil {
		return domain.TaskFilters{}, err
	}
	return domain.BuildTaskFilters(views), nil
}

func (s *Service) SetDone(ctx context.Context, accountID, id int64, done bool) (domain.TaskView, error) {
	err := s.Tx.InTx(ctx, func(ctx context.Context) error {
		task, err := s.Tasks.Find(ctx, accountID, id)
		if err != nil {
			return err
		}
		if task.Done() == done {
			return nil
		}
		var doneAt *time.Time
		if done {
			now := s.Now()
			doneAt = &now
		}
		return s.Tasks.SetDone(ctx, id, doneAt)
	})
	if err != nil {
		return domain.TaskView{}, err
	}
	task, err := s.Tasks.Find(ctx, accountID, id)
	if err != nil {
		return domain.TaskView{}, err
	}
	views, err := s.resolver.TaskViews(ctx, accountID, []domain.Task{task}, true)
	if err != nil {
		return domain.TaskView{}, err
	}
	return views[0], nil
}
