package notes

import (
	"context"
	"fmt"

	"framenotes/api/internal/application/resolve"
	"framenotes/api/internal/domain"
	"framenotes/api/internal/domain/ports"
)

type Dependencies struct {
	Meetings  ports.MeetingRepository
	Speakers  ports.SpeakerRepository
	Notes     ports.NotesRepository
	Tasks     ports.TaskRepository
	FollowUps ports.FollowUpRepository
	Queue     ports.JobQueue
	Tx        ports.Transactor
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

func (s *Service) View(ctx context.Context, meeting domain.Meeting, withFollowUps bool) (domain.NotesView, error) {
	chapters, err := s.Notes.ListChapters(ctx, meeting.ID)
	if err != nil {
		return domain.NotesView{}, fmt.Errorf("list chapters: %w", err)
	}
	decisions, err := s.Notes.ListDecisions(ctx, meeting.ID)
	if err != nil {
		return domain.NotesView{}, fmt.Errorf("list decisions: %w", err)
	}
	tasks, err := s.Tasks.ListByMeeting(ctx, meeting.ID)
	if err != nil {
		return domain.NotesView{}, fmt.Errorf("list tasks: %w", err)
	}
	views, err := s.resolver.TaskViews(ctx, meeting.AccountID, tasks, withFollowUps)
	if err != nil {
		return domain.NotesView{}, err
	}
	labels, _, err := s.resolver.SpeakerLabels(ctx, []int64{meeting.ID})
	if err != nil {
		return domain.NotesView{}, err
	}
	view := domain.NotesView{GeneratedAt: meeting.NotesGeneratedAt, Stale: meeting.NotesStale(), Chapters: chapters, Decisions: decisions, Tasks: views}
	if meeting.Summary != nil {
		rendered := domain.RenderMarkers(*meeting.Summary, labels)
		view.Summary = &rendered
	}
	for index := range view.Chapters {
		view.Chapters[index].Summary = domain.RenderMarkers(view.Chapters[index].Summary, labels)
		view.Chapters[index].Title = domain.RenderMarkers(view.Chapters[index].Title, labels)
	}
	for index := range view.Decisions {
		view.Decisions[index].Text = domain.RenderMarkers(view.Decisions[index].Text, labels)
	}
	return view, nil
}

func (s *Service) Regenerate(ctx context.Context, accountID, meetingID int64) error {
	err := s.Tx.InTx(ctx, func(ctx context.Context) error {
		meeting, err := s.Meetings.FindForUpdate(ctx, accountID, meetingID)
		if err != nil {
			return err
		}
		if err := meeting.EnsureCanRegenerate(); err != nil {
			return err
		}
		if err := s.Meetings.Resume(ctx, meetingID, domain.StepWriteNotes); err != nil {
			return fmt.Errorf("resume meeting: %w", err)
		}
		return nil
	})
	if err != nil {
		return err
	}
	s.Queue.Enqueue(ctx, domain.StepJob(domain.StepWriteNotes, meetingID))
	return nil
}
