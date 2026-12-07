package domain

import (
	"slices"
	"strconv"
	"strings"
	"time"
)

const (
	OwnerFilterNone = "none"
	DoneTasksLimit  = 100
	OwnerKeyMax     = 80
)

var (
	ErrTaskNotFound      = notFound("No encontramos esta tarea.").WithCode("task_not_found")
	ErrOwnerKeyTooLong   = invalid("El responsable no es válido.").WithField("owner")
	ErrTaskStatusInvalid = invalid("El estado debe ser open o done.").WithField("status")
)

type TaskStatus string

const (
	TaskStatusOpen TaskStatus = "open"
	TaskStatusDone TaskStatus = "done"
)

func (s TaskStatus) Valid() bool {
	return s == TaskStatusOpen || s == TaskStatusDone
}

type Task struct {
	ID             int64
	MeetingID      int64
	Text           string
	OwnerSpeakerID *int64
	OwnerName      string
	DueOn          *time.Time
	DueText        string
	SegmentID      *int64
	SceneID        *int64
	AtMs           int64
	DoneAt         *time.Time
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

type MeetingRef struct {
	ID         int64
	Title      string
	RecordedAt time.Time
}

type TaskOwner struct {
	Key       string
	Label     string
	SpeakerID *int64
}

type TaskView struct {
	Task      Task
	Owner     *TaskOwner
	Meeting   MeetingRef
	FollowUps []FollowUpView
}

type TaskFilter struct {
	Status    TaskStatus
	OwnerKey  string
	MeetingID int64
}

type OwnerOption struct {
	Key       string
	Label     string
	OpenCount int
}

type MeetingOption struct {
	Meeting   MeetingRef
	OpenCount int
}

type TaskFilters struct {
	Owners   []OwnerOption
	Meetings []MeetingOption
}

func (t Task) Done() bool {
	return t.DoneAt != nil
}

func OwnerOf(task Task, speakers map[int64]Speaker) *TaskOwner {
	if task.OwnerSpeakerID != nil {
		if speaker, found := speakers[*task.OwnerSpeakerID]; found {
			key := "speaker:" + strconv.FormatInt(speaker.ID, 10)
			if speaker.Name != "" {
				key = "name:" + Fold(speaker.Name)
			}
			id := speaker.ID
			return &TaskOwner{Key: key, Label: speaker.Label(), SpeakerID: &id}
		}
	}
	if task.OwnerName != "" {
		return &TaskOwner{Key: "name:" + Fold(task.OwnerName), Label: task.OwnerName}
	}
	return nil
}

func ValidateOwnerKey(key string) error {
	if textLength(key) > OwnerKeyMax {
		return ErrOwnerKeyTooLong
	}
	return nil
}

func matchesFilter(view TaskView, filter TaskFilter) bool {
	if view.Task.Done() != (filter.Status == TaskStatusDone) {
		return false
	}
	if filter.MeetingID != 0 && view.Meeting.ID != filter.MeetingID {
		return false
	}
	switch filter.OwnerKey {
	case "":
		return true
	case OwnerFilterNone:
		return view.Owner == nil
	}
	return view.Owner != nil && view.Owner.Key == filter.OwnerKey
}

func SelectTasks(views []TaskView, filter TaskFilter) []TaskView {
	var selected []TaskView
	for _, view := range views {
		if matchesFilter(view, filter) {
			selected = append(selected, view)
		}
	}
	if filter.Status == TaskStatusDone {
		slices.SortStableFunc(selected, func(a, b TaskView) int { return b.Task.DoneAt.Compare(*a.Task.DoneAt) })
		return selected[:min(len(selected), DoneTasksLimit)]
	}
	slices.SortStableFunc(selected, compareOpenTasks)
	return selected
}

func compareOpenTasks(a, b TaskView) int {
	switch {
	case a.Owner == nil && b.Owner != nil:
		return 1
	case a.Owner != nil && b.Owner == nil:
		return -1
	case a.Owner != nil && b.Owner != nil:
		if byLabel := strings.Compare(Fold(a.Owner.Label), Fold(b.Owner.Label)); byLabel != 0 {
			return byLabel
		}
	}
	if byDate := b.Meeting.RecordedAt.Compare(a.Meeting.RecordedAt); byDate != 0 {
		return byDate
	}
	return int(a.Task.AtMs - b.Task.AtMs)
}

func BuildTaskFilters(views []TaskView) TaskFilters {
	owners := map[string]*OwnerOption{}
	meetings := map[int64]*MeetingOption{}
	var ownerOrder []string
	var meetingOrder []int64
	for _, view := range views {
		if view.Task.Done() {
			continue
		}
		if view.Owner != nil {
			option, found := owners[view.Owner.Key]
			if !found {
				option = &OwnerOption{Key: view.Owner.Key, Label: view.Owner.Label}
				owners[view.Owner.Key] = option
				ownerOrder = append(ownerOrder, view.Owner.Key)
			}
			option.OpenCount++
		}
		option, found := meetings[view.Meeting.ID]
		if !found {
			option = &MeetingOption{Meeting: view.Meeting}
			meetings[view.Meeting.ID] = option
			meetingOrder = append(meetingOrder, view.Meeting.ID)
		}
		option.OpenCount++
	}
	filters := TaskFilters{Owners: []OwnerOption{}, Meetings: []MeetingOption{}}
	for _, key := range ownerOrder {
		filters.Owners = append(filters.Owners, *owners[key])
	}
	for _, id := range meetingOrder {
		filters.Meetings = append(filters.Meetings, *meetings[id])
	}
	slices.SortStableFunc(filters.Owners, func(a, b OwnerOption) int { return strings.Compare(Fold(a.Label), Fold(b.Label)) })
	slices.SortStableFunc(filters.Meetings, func(a, b MeetingOption) int { return b.Meeting.RecordedAt.Compare(a.Meeting.RecordedAt) })
	return filters
}
