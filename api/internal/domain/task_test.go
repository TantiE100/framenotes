package domain

import (
	"testing"
	"time"
)

func day(d int) time.Time { return time.Date(2026, 12, d, 14, 0, 0, 0, time.UTC) }

func taskViews() []TaskView {
	martin := &TaskOwner{Key: "name:martin", Label: "Martín"}
	ana := &TaskOwner{Key: "name:ana", Label: "Ana"}
	meetingOne := MeetingRef{ID: 1, Title: "Uno", RecordedAt: day(1)}
	meetingTwo := MeetingRef{ID: 2, Title: "Dos", RecordedAt: day(8)}
	done5, done6 := day(5), day(6)
	return []TaskView{
		{Task: Task{ID: 1, AtMs: 5}, Owner: martin, Meeting: meetingOne},
		{Task: Task{ID: 2, AtMs: 1}, Owner: martin, Meeting: meetingTwo},
		{Task: Task{ID: 3, AtMs: 9}, Owner: ana, Meeting: meetingOne},
		{Task: Task{ID: 4, AtMs: 2}, Meeting: meetingTwo},
		{Task: Task{ID: 5, AtMs: 3}, Owner: martin, Meeting: meetingTwo},
		{Task: Task{ID: 6, DoneAt: &done5}, Owner: ana, Meeting: meetingOne},
		{Task: Task{ID: 7, DoneAt: &done6}, Meeting: meetingTwo},
	}
}

func ids(views []TaskView) []int64 {
	var result []int64
	for _, view := range views {
		result = append(result, view.Task.ID)
	}
	return result
}

func equalIDs(a, b []int64) bool {
	if len(a) != len(b) {
		return false
	}
	for index := range a {
		if a[index] != b[index] {
			return false
		}
	}
	return true
}

func TestSelectTasks(t *testing.T) {
	cases := []struct {
		name   string
		filter TaskFilter
		want   []int64
	}{
		{"open by owner label, newest meeting first, then moment, without owner last", TaskFilter{Status: TaskStatusOpen}, []int64{3, 2, 5, 1, 4}},
		{"by owner", TaskFilter{Status: TaskStatusOpen, OwnerKey: "name:martin"}, []int64{2, 5, 1}},
		{"without owner", TaskFilter{Status: TaskStatusOpen, OwnerKey: OwnerFilterNone}, []int64{4}},
		{"by meeting", TaskFilter{Status: TaskStatusOpen, MeetingID: 1}, []int64{3, 1}},
		{"filters combine", TaskFilter{Status: TaskStatusOpen, OwnerKey: "name:martin", MeetingID: 1}, []int64{1}},
		{"unknown owner", TaskFilter{Status: TaskStatusOpen, OwnerKey: "name:nadie"}, nil},
		{"done, most recent first", TaskFilter{Status: TaskStatusDone}, []int64{7, 6}},
		{"done by owner", TaskFilter{Status: TaskStatusDone, OwnerKey: "name:ana"}, []int64{6}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := ids(SelectTasks(taskViews(), c.filter)); !equalIDs(got, c.want) {
				t.Fatalf("expected %v, got %v", c.want, got)
			}
		})
	}
}

func TestSelectTasksCapsDoneTasks(t *testing.T) {
	var views []TaskView
	for index := 0; index < DoneTasksLimit+1; index++ {
		at := day(1).Add(time.Duration(index) * time.Minute)
		views = append(views, TaskView{Task: Task{ID: int64(index + 1), DoneAt: &at}})
	}
	got := SelectTasks(views, TaskFilter{Status: TaskStatusDone})
	if len(got) != DoneTasksLimit || got[0].Task.ID != DoneTasksLimit+1 {
		t.Fatalf("%d tasks, first %d", len(got), got[0].Task.ID)
	}
	exact := SelectTasks(views[:DoneTasksLimit], TaskFilter{Status: TaskStatusDone})
	if len(exact) != DoneTasksLimit {
		t.Fatal("exactly the limit is whole")
	}
}

func TestBuildTaskFilters(t *testing.T) {
	filters := BuildTaskFilters(taskViews())
	if len(filters.Owners) != 2 || filters.Owners[0].Label != "Ana" || filters.Owners[0].OpenCount != 1 || filters.Owners[1].Label != "Martín" || filters.Owners[1].OpenCount != 3 {
		t.Fatalf("owners %+v", filters.Owners)
	}
	if len(filters.Meetings) != 2 || filters.Meetings[0].Meeting.ID != 2 || filters.Meetings[0].OpenCount != 3 || filters.Meetings[1].OpenCount != 2 {
		t.Fatalf("meetings %+v", filters.Meetings)
	}
	empty := BuildTaskFilters(nil)
	if empty.Owners == nil || empty.Meetings == nil {
		t.Fatal("empty filters are empty lists, not null")
	}
	if !(Task{DoneAt: &time.Time{}}).Done() || (Task{}).Done() {
		t.Fatal("done")
	}
}
