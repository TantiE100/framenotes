package domain

import (
	"strings"
	"time"
)

const OpenTasksForFollowUp = 100

type FollowUpStatus string

const (
	FollowUpStatusProgressed FollowUpStatus = "progressed"
	FollowUpStatusDone       FollowUpStatus = "done"
	FollowUpStatusBlocked    FollowUpStatus = "blocked"
)

func (s FollowUpStatus) Valid() bool {
	return s == FollowUpStatusProgressed || s == FollowUpStatusDone || s == FollowUpStatusBlocked
}

type FollowUp struct {
	ID        int64
	TaskID    int64
	MeetingID int64
	SegmentID int64
	Status    FollowUpStatus
	Quote     string
	AtMs      int64
	CreatedAt time.Time
}

type FollowUpView struct {
	FollowUp FollowUp
	Meeting  MeetingRef
}

type FollowUpDraft struct {
	TaskID    int64
	SegmentID int64
	Status    FollowUpStatus
	Quote     string
}

type FollowUpContext struct {
	TaskIDs     map[int64]bool
	SegmentText map[int64]string
	SegmentAt   map[int64]int64
}

func ValidateFollowUps(drafts []FollowUpDraft, context FollowUpContext) ([]FollowUp, []Discard) {
	var followUps []FollowUp
	var discards []Discard
	seen := map[int64]bool{}
	for _, draft := range drafts {
		quote := singleSpaced(draft.Quote)
		text, segmentKnown := context.SegmentText[draft.SegmentID]
		switch {
		case !draft.Status.Valid():
			discards = append(discards, Discard{Kind: "follow_up", Reason: "unknown status"})
		case !context.TaskIDs[draft.TaskID]:
			discards = append(discards, Discard{Kind: "follow_up", Reason: "task was not sent"})
		case !segmentKnown:
			discards = append(discards, Discard{Kind: "follow_up", Reason: "unknown segment"})
		case quote == "" || !strings.Contains(Fold(singleSpaced(text)), Fold(quote)):
			discards = append(discards, Discard{Kind: "follow_up", Reason: "quote is not in the segment"})
		case seen[draft.TaskID]:
			discards = append(discards, Discard{Kind: "follow_up", Reason: "task already has a follow-up"})
		default:
			seen[draft.TaskID] = true
			followUps = append(followUps, FollowUp{TaskID: draft.TaskID, SegmentID: draft.SegmentID, Status: draft.Status, Quote: quote, AtMs: context.SegmentAt[draft.SegmentID]})
		}
	}
	return followUps, discards
}
