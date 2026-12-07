package ports

import (
	"context"
	"time"

	"framenotes/api/internal/domain"
)

type AccountRepository interface {
	Find(ctx context.Context, id int64) (domain.Account, error)
	FindCredentialsByEmail(ctx context.Context, email string) (domain.AccountCredentials, error)
	Create(ctx context.Context, profile domain.AccountProfile, passwordHash string) (domain.Account, error)
}

type MeetingRepository interface {
	Create(ctx context.Context, draft domain.MeetingDraft) (domain.Meeting, error)
	Find(ctx context.Context, accountID, id int64) (domain.Meeting, error)
	FindForUpdate(ctx context.Context, accountID, id int64) (domain.Meeting, error)
	FindByShareToken(ctx context.Context, token string) (domain.Meeting, error)
	Get(ctx context.Context, id int64) (domain.Meeting, error)
	GetForUpdate(ctx context.Context, id int64) (domain.Meeting, error)
	List(ctx context.Context, accountID int64, after *domain.MeetingCursor, limit int) ([]domain.Meeting, error)
	ListByIDs(ctx context.Context, accountID int64, ids []int64) ([]domain.Meeting, error)
	ListReady(ctx context.Context, accountID int64, limit int) ([]domain.Meeting, error)
	ListWithNotes(ctx context.Context, accountID int64, limit int) ([]domain.Meeting, error)
	ListProcessing(ctx context.Context) ([]domain.Meeting, error)
	UpdateTitle(ctx context.Context, id int64, title string) error
	Advance(ctx context.Context, id int64, progress domain.Progress) error
	Resume(ctx context.Context, id int64, step domain.Step) error
	MarkFailed(ctx context.Context, id int64, failure string) error
	SaveNotesSummary(ctx context.Context, id int64, summary string, questions []string, generatedAt time.Time) error
	MarkTranscriptEdited(ctx context.Context, id int64, at time.Time) error
	SetShareToken(ctx context.Context, id int64, token string) error
	Delete(ctx context.Context, id int64) error
}

type SpeakerRepository interface {
	ListByMeeting(ctx context.Context, meetingID int64) ([]domain.Speaker, error)
	ListByMeetings(ctx context.Context, meetingIDs []int64) ([]domain.Speaker, error)
	Find(ctx context.Context, accountID, meetingID, id int64) (domain.Speaker, error)
	Create(ctx context.Context, meetingID int64, number int) (domain.Speaker, error)
	Rename(ctx context.Context, id int64, name string) error
	ListSuggestions(ctx context.Context, meetingID int64) ([]domain.SpeakerSuggestion, error)
	FindSuggestion(ctx context.Context, accountID, meetingID, speakerID, id int64) (domain.SpeakerSuggestion, error)
	DismissedNames(ctx context.Context, meetingID int64) (map[int64][]string, error)
	SetSuggestionStatus(ctx context.Context, id int64, status domain.SuggestionStatus) error
	DismissPending(ctx context.Context, speakerID int64) error
}

type SegmentRepository interface {
	ListByMeeting(ctx context.Context, meetingID int64) ([]domain.Segment, error)
	Find(ctx context.Context, accountID, meetingID, id int64) (domain.Segment, error)
	ReplaceTranscript(ctx context.Context, meetingID int64, drafts []domain.SegmentDraft) error
	Update(ctx context.Context, segment domain.Segment, editedAt time.Time) error
	Reassign(ctx context.Context, id, speakerID int64) error
	ListWithNeighbors(ctx context.Context, ids []int64) ([]domain.Segment, error)
}

type SceneRepository interface {
	ListByMeeting(ctx context.Context, meetingID int64) ([]domain.Scene, error)
	Find(ctx context.Context, accountID, meetingID, id int64) (domain.Scene, error)
	ListByIDs(ctx context.Context, ids []int64) ([]domain.Scene, error)
	ReplaceScenes(ctx context.Context, meetingID int64, drafts []domain.SceneDraft) ([]domain.Scene, error)
	SaveDescriptions(ctx context.Context, descriptions []domain.SceneDescription, describedAt time.Time) error
}

type NotesRepository interface {
	ReplaceNotes(ctx context.Context, meetingID int64, notes domain.Notes) error
	ListChapters(ctx context.Context, meetingID int64) ([]domain.Chapter, error)
	ListDecisions(ctx context.Context, meetingID int64) ([]domain.Decision, error)
	ListDecisionsByMeetings(ctx context.Context, meetingIDs []int64) ([]domain.Decision, error)
}

type TaskRepository interface {
	Find(ctx context.Context, accountID, id int64) (domain.Task, error)
	ListByMeeting(ctx context.Context, meetingID int64) ([]domain.Task, error)
	ListByMeetings(ctx context.Context, meetingIDs []int64) ([]domain.Task, error)
	ListByAccount(ctx context.Context, accountID int64) ([]domain.Task, error)
	ListOpenBefore(ctx context.Context, accountID int64, before time.Time, excludeMeetingID int64, limit int) ([]domain.Task, error)
	SetDone(ctx context.Context, id int64, doneAt *time.Time) error
}

type FollowUpRepository interface {
	ReplaceForMeeting(ctx context.Context, meetingID int64, followUps []domain.FollowUp) error
	ListByTasks(ctx context.Context, taskIDs []int64) ([]domain.FollowUp, error)
}

type ClipRepository interface {
	Create(ctx context.Context, draft domain.ClipDraft) (domain.Clip, error)
	Find(ctx context.Context, accountID, meetingID, id int64) (domain.Clip, error)
	Get(ctx context.Context, id int64) (domain.Clip, error)
	FindByShareToken(ctx context.Context, token string) (domain.Clip, error)
	ListByMeeting(ctx context.Context, meetingID int64) ([]domain.Clip, error)
	ListProcessing(ctx context.Context) ([]domain.Clip, error)
	MarkReady(ctx context.Context, id int64, readyAt time.Time) error
	MarkFailed(ctx context.Context, id int64, failure string) error
	SetShareToken(ctx context.Context, id int64, token string) error
	Delete(ctx context.Context, id int64) error
}

type SearchRepository interface {
	Search(ctx context.Context, accountID int64, query string, offset, limit int) ([]domain.SearchRow, error)
	Passages(ctx context.Context, accountID int64, question string, limit int) ([]domain.PassageHit, error)
}
