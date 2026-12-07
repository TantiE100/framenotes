package domain

import (
	"errors"
	"reflect"
	"strings"
	"testing"
)

func TestTaskProposalNormalize(t *testing.T) {
	round := []int64{1, 2, 3}
	cases := []struct {
		name     string
		proposal TaskProposal
		want     error
	}{
		{"every comment in a task", TaskProposal{Tasks: []ProposedTask{{Title: "Cambiar la música", CommentIDs: []int64{1, 2, 3}}}}, nil},
		{"split across tasks and no change", TaskProposal{Tasks: []ProposedTask{{Title: "A", CommentIDs: []int64{1}}, {Title: "B", CommentIDs: []int64{1, 2}}}, NoChange: []int64{3}}, nil},
		{"all without change", TaskProposal{NoChange: []int64{1, 2, 3}}, nil},
		{"title at the limit", TaskProposal{Tasks: []ProposedTask{{Title: strings.Repeat("ñ", TaskTitleMaxLength), CommentIDs: []int64{1, 2, 3}}}}, nil},
		{"title over the limit", TaskProposal{Tasks: []ProposedTask{{Title: strings.Repeat("ñ", TaskTitleMaxLength+1), CommentIDs: []int64{1, 2, 3}}}}, ErrProposalTitle},
		{"blank title", TaskProposal{Tasks: []ProposedTask{{Title: "  ", CommentIDs: []int64{1, 2, 3}}}}, ErrProposalTitle},
		{"task without comments", TaskProposal{Tasks: []ProposedTask{{Title: "A"}}, NoChange: []int64{1, 2, 3}}, ErrProposalNoComments},
		{"foreign comment in a task", TaskProposal{Tasks: []ProposedTask{{Title: "A", CommentIDs: []int64{1, 2, 3, 9}}}}, ErrProposalForeignComment},
		{"foreign comment in no change", TaskProposal{Tasks: []ProposedTask{{Title: "A", CommentIDs: []int64{1, 2}}}, NoChange: []int64{3, 9}}, ErrProposalForeignComment},
		{"both a task and no change", TaskProposal{Tasks: []ProposedTask{{Title: "A", CommentIDs: []int64{1, 2, 3}}}, NoChange: []int64{2}}, ErrProposalOverlap},
		{"unclassified", TaskProposal{Tasks: []ProposedTask{{Title: "A", CommentIDs: []int64{1, 2}}}}, ErrProposalUnclassified},
		{"nothing at all", TaskProposal{}, ErrProposalUnclassified},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if _, err := c.proposal.Normalize(round); !errors.Is(err, c.want) {
				t.Fatalf("want %v, got %v", c.want, err)
			}
		})
	}
	if _, err := (TaskProposal{}).Normalize(nil); err != nil {
		t.Fatalf("an empty round needs nothing: %v", err)
	}
}

func TestTaskProposalNormalizeCleansTitlesAndDuplicates(t *testing.T) {
	proposal := TaskProposal{Tasks: []ProposedTask{{Title: "  Subir el logo ", CommentIDs: []int64{2, 2, 1}}}, NoChange: []int64{3, 3}}
	got, err := proposal.Normalize([]int64{1, 2, 3})
	want := TaskProposal{Tasks: []ProposedTask{{Title: "Subir el logo", CommentIDs: []int64{2, 1}}}, NoChange: []int64{3}}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v %v", got, err)
	}
}

func TestProposalDraftsAnchorEachTaskToItsFirstComment(t *testing.T) {
	comments := []Comment{{ID: 1, Frame: 90}, {ID: 2, Frame: 30}, {ID: 3, Frame: 30}, {ID: 4, Frame: 150}}
	proposal := TaskProposal{Tasks: []ProposedTask{
		{Title: "Tarde", CommentIDs: []int64{4}},
		{Title: "Agrupada", CommentIDs: []int64{1, 3, 2}},
		{Title: "Dividida", CommentIDs: []int64{2}},
	}}
	drafts := proposal.Drafts(comments, thirtyFps, 7, 8)
	want := []TaskDraft{
		{ProjectID: 7, VersionID: 8, Title: "Agrupada", AtMs: 1000, CommentIDs: []int64{2, 3, 1}},
		{ProjectID: 7, VersionID: 8, Title: "Dividida", AtMs: 1000, CommentIDs: []int64{2}},
		{ProjectID: 7, VersionID: 8, Title: "Tarde", AtMs: 5000, CommentIDs: []int64{4}},
	}
	if !reflect.DeepEqual(drafts, want) {
		t.Fatalf("got %+v", drafts)
	}
	if proposal.Tasks[1].CommentIDs[0] != 1 {
		t.Fatal("the proposal must not be reordered in place")
	}
}

func closed(task, version int64) Verification {
	return Verification{TaskID: task, VersionID: version, Status: VerificationStatusDone, Confirmation: ConfirmationClosed}
}

func TestTaskStatusFollowsTheLatestVerification(t *testing.T) {
	cases := []struct {
		name          string
		verifications []Verification
		want          TaskStatus
	}{
		{"never verified", nil, TaskStatusOpen},
		{"closed", []Verification{closed(1, 2)}, TaskStatusClosed},
		{"reopened", []Verification{{VersionID: 2, Confirmation: ConfirmationReopened}}, TaskStatusOpen},
		{"unconfirmed", []Verification{{VersionID: 2}}, TaskStatusOpen},
		{"reopened after a version closed it", []Verification{closed(1, 2), {VersionID: 3, Confirmation: ConfirmationReopened}}, TaskStatusOpen},
		{"order of arrival does not matter", []Verification{{VersionID: 3, Confirmation: ConfirmationReopened}, closed(1, 2)}, TaskStatusOpen},
		{"closed in the latest", []Verification{{VersionID: 2, Confirmation: ConfirmationReopened}, closed(1, 3)}, TaskStatusClosed},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := TaskStatusOf(c.verifications); got != c.want {
				t.Fatalf("got %s", got)
			}
		})
	}
}

func TestTaskViews(t *testing.T) {
	versions := []Version{
		{ID: 10, Number: 1, Status: VersionStatusReady, Decision: DecisionChangesRequested},
		{ID: 20, Number: 2, Status: VersionStatusReady, Decision: DecisionChangesRequested},
		{ID: 30, Number: 3, Status: VersionStatusReady},
	}
	tasks := []Task{
		{ID: 1, VersionID: 10, AtMs: 5000},
		{ID: 2, VersionID: 10, AtMs: 1000},
		{ID: 3, VersionID: 20, AtMs: 1000},
	}
	verifications := []Verification{
		{ID: 1, TaskID: 1, VersionID: 20, Status: VerificationStatusDone, Verdict: VerdictResolved, Confirmation: ConfirmationClosed},
		{ID: 2, TaskID: 2, VersionID: 20, Status: VerificationStatusDone, Verdict: VerdictUnresolved, Confirmation: ConfirmationReopened},
		{ID: 3, TaskID: 2, VersionID: 30, Status: VerificationStatusPending},
	}

	all := TaskViews(tasks, verifications, versions, nil)
	ids := []int64{}
	for _, view := range all {
		ids = append(ids, view.Task.ID)
	}
	if !reflect.DeepEqual(ids, []int64{2, 3, 1}) {
		t.Fatalf("ordered by time, then id: %v", ids)
	}
	if all[0].Status != TaskStatusOpen || all[2].Status != TaskStatusClosed || all[1].Status != TaskStatusOpen {
		t.Fatalf("statuses: %+v", all)
	}
	if !all[0].Carried || all[1].Carried || !all[2].Carried {
		t.Fatalf("a task is carried when its round is older than the latest one that asked for changes: %+v", all)
	}
	if all[0].OriginNumber != 1 || all[1].OriginNumber != 2 {
		t.Fatal("origin numbers")
	}
	if all[0].Verification == nil || all[0].Verification.ID != 3 || all[1].Verification != nil {
		t.Fatalf("without a version the latest verification shows: %+v", all)
	}

	third := TaskViews(tasks, verifications, versions, &versions[2])
	if len(third) != 1 || third[0].Task.ID != 2 || third[0].Verification.ID != 3 {
		t.Fatalf("v3 shows what it verifies: %+v", third)
	}
	second := TaskViews(tasks, verifications, versions, &versions[1])
	secondIDs := []int64{}
	for _, view := range second {
		secondIDs = append(secondIDs, view.Task.ID)
	}
	if !reflect.DeepEqual(secondIDs, []int64{2, 3, 1}) {
		t.Fatalf("v2 shows what it verifies and what its own round generated: %v", secondIDs)
	}
	if second[1].Verification != nil || second[0].Verification.ID != 2 {
		t.Fatalf("v2 verifications: %+v", second)
	}
	first := TaskViews(tasks, verifications, versions, &versions[0])
	if len(first) != 2 || first[0].Verification != nil {
		t.Fatalf("v1 shows only its own round: %+v", first)
	}
	first[0].Task.Title = "changed"
	if tasks[1].Title != "" {
		t.Fatal("views are copies")
	}
}

func TestNothingIsCarriedUntilARoundAsksForChanges(t *testing.T) {
	versions := []Version{{ID: 1, Number: 1, Status: VersionStatusReady}}
	views := TaskViews([]Task{{ID: 1, VersionID: 1}}, nil, versions, nil)
	if views[0].Carried {
		t.Fatal("not carried")
	}
}

func TestOpenTasksSkipsTheClosedOnes(t *testing.T) {
	tasks := []Task{{ID: 1, VersionID: 1}, {ID: 2, VersionID: 1}}
	open := OpenTasks(tasks, []Verification{closed(1, 2)})
	if len(open) != 1 || open[0].ID != 2 {
		t.Fatalf("got %+v", open)
	}
	if len(OpenTasks(nil, nil)) != 0 {
		t.Fatal("no tasks")
	}
}
