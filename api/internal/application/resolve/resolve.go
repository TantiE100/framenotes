package resolve

import (
	"context"
	"fmt"

	"framenotes/api/internal/domain"
	"framenotes/api/internal/domain/ports"
)

type Resolver struct {
	Meetings  ports.MeetingRepository
	Speakers  ports.SpeakerRepository
	FollowUps ports.FollowUpRepository
}

func (r Resolver) SpeakerLabels(ctx context.Context, meetingIDs []int64) (map[int64]string, map[int64]domain.Speaker, error) {
	speakers, err := r.Speakers.ListByMeetings(ctx, meetingIDs)
	if err != nil {
		return nil, nil, fmt.Errorf("list speakers: %w", err)
	}
	byID := make(map[int64]domain.Speaker, len(speakers))
	for _, speaker := range speakers {
		byID[speaker.ID] = speaker
	}
	return domain.SpeakerLabels(speakers), byID, nil
}

func (r Resolver) TaskViews(ctx context.Context, accountID int64, tasks []domain.Task, withFollowUps bool) ([]domain.TaskView, error) {
	if len(tasks) == 0 {
		return []domain.TaskView{}, nil
	}
	meetingIDs := make([]int64, 0, len(tasks))
	taskIDs := make([]int64, 0, len(tasks))
	for _, task := range tasks {
		meetingIDs = append(meetingIDs, task.MeetingID)
		taskIDs = append(taskIDs, task.ID)
	}
	var followUps []domain.FollowUp
	if withFollowUps {
		found, err := r.FollowUps.ListByTasks(ctx, taskIDs)
		if err != nil {
			return nil, fmt.Errorf("list follow-ups: %w", err)
		}
		followUps = found
		for _, followUp := range followUps {
			meetingIDs = append(meetingIDs, followUp.MeetingID)
		}
	}
	meetings, err := r.Meetings.ListByIDs(ctx, accountID, meetingIDs)
	if err != nil {
		return nil, fmt.Errorf("list task meetings: %w", err)
	}
	refs := make(map[int64]domain.MeetingRef, len(meetings))
	for _, meeting := range meetings {
		refs[meeting.ID] = domain.MeetingRef{ID: meeting.ID, Title: meeting.Title, RecordedAt: meeting.RecordedAt}
	}
	labels, speakers, err := r.SpeakerLabels(ctx, meetingIDs)
	if err != nil {
		return nil, err
	}
	followUpsByTask := map[int64][]domain.FollowUpView{}
	for _, followUp := range followUps {
		followUpsByTask[followUp.TaskID] = append(followUpsByTask[followUp.TaskID], domain.FollowUpView{FollowUp: followUp, Meeting: refs[followUp.MeetingID]})
	}
	views := make([]domain.TaskView, 0, len(tasks))
	for _, task := range tasks {
		owner := domain.OwnerOf(task, speakers)
		task.Text = domain.RenderMarkers(task.Text, labels)
		view := domain.TaskView{Task: task, Owner: owner, Meeting: refs[task.MeetingID], FollowUps: followUpsByTask[task.ID]}
		if view.FollowUps == nil {
			view.FollowUps = []domain.FollowUpView{}
		}
		views = append(views, view)
	}
	return views, nil
}
