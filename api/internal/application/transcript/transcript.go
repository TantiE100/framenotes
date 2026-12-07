package transcript

import (
	"context"
	"time"

	"framenotes/api/internal/domain"
	"framenotes/api/internal/domain/ports"
)

type Dependencies struct {
	Meetings ports.MeetingRepository
	Speakers ports.SpeakerRepository
	Segments ports.SegmentRepository
	Tx       ports.Transactor
	Now      func() time.Time
}

type Service struct {
	Dependencies
}

func NewService(dependencies Dependencies) *Service {
	return &Service{Dependencies: dependencies}
}

type SpeakerDetail struct {
	Speaker     domain.Speaker
	Suggestions []domain.SpeakerSuggestion
}

func (s *Service) ListSegments(ctx context.Context, meeting domain.Meeting) ([]domain.Segment, error) {
	if !meeting.TranscriptReady() {
		return []domain.Segment{}, nil
	}
	return s.Segments.ListByMeeting(ctx, meeting.ID)
}

func (s *Service) ListSpeakers(ctx context.Context, meeting domain.Meeting) ([]SpeakerDetail, error) {
	return s.details(ctx, meeting.ID)
}

func (s *Service) details(ctx context.Context, meetingID int64) ([]SpeakerDetail, error) {
	speakers, err := s.Speakers.ListByMeeting(ctx, meetingID)
	if err != nil {
		return nil, err
	}
	suggestions, err := s.Speakers.ListSuggestions(ctx, meetingID)
	if err != nil {
		return nil, err
	}
	details := make([]SpeakerDetail, 0, len(speakers))
	for _, speaker := range speakers {
		detail := SpeakerDetail{Speaker: speaker, Suggestions: []domain.SpeakerSuggestion{}}
		for _, suggestion := range suggestions {
			if suggestion.SpeakerID == speaker.ID && suggestion.Status == domain.SuggestionStatusPending {
				detail.Suggestions = append(detail.Suggestions, suggestion)
			}
		}
		details = append(details, detail)
	}
	return details, nil
}

func (s *Service) detail(ctx context.Context, meetingID, speakerID int64) (SpeakerDetail, error) {
	details, err := s.details(ctx, meetingID)
	if err != nil {
		return SpeakerDetail{}, err
	}
	for _, detail := range details {
		if detail.Speaker.ID == speakerID {
			return detail, nil
		}
	}
	return SpeakerDetail{}, domain.ErrSpeakerNotFound
}

func (s *Service) EditSegment(ctx context.Context, accountID, meetingID, segmentID int64, edit domain.SegmentEdit) (domain.Segment, error) {
	if edit.Empty() {
		return domain.Segment{}, domain.ErrSegmentEditEmpty
	}
	var updated domain.Segment
	err := s.Tx.InTx(ctx, func(ctx context.Context) error {
		meeting, err := s.Meetings.FindForUpdate(ctx, accountID, meetingID)
		if err != nil {
			return err
		}
		if err := meeting.EnsureTranscriptEditable(); err != nil {
			return err
		}
		segment, err := s.Segments.Find(ctx, accountID, meetingID, segmentID)
		if err != nil {
			return err
		}
		if edit.SpeakerID != nil {
			if _, err := s.Speakers.Find(ctx, accountID, meetingID, *edit.SpeakerID); err != nil {
				return err
			}
			if err := s.Segments.Reassign(ctx, segment.ID, *edit.SpeakerID); err != nil {
				return err
			}
			segment.SpeakerID = *edit.SpeakerID
		}
		if edit.Text != nil {
			corrected, err := segment.Correct(*edit.Text)
			if err != nil {
				return err
			}
			now := s.Now()
			if err := s.Segments.Update(ctx, corrected, now); err != nil {
				return err
			}
			corrected.EditedAt = &now
			segment = corrected
		}
		updated = segment
		return s.Meetings.MarkTranscriptEdited(ctx, meetingID, s.Now())
	})
	return updated, err
}

func (s *Service) CreateSpeaker(ctx context.Context, accountID, meetingID int64) (SpeakerDetail, error) {
	var created domain.Speaker
	err := s.Tx.InTx(ctx, func(ctx context.Context) error {
		meeting, err := s.Meetings.FindForUpdate(ctx, accountID, meetingID)
		if err != nil {
			return err
		}
		if err := meeting.EnsureTranscriptEditable(); err != nil {
			return err
		}
		speakers, err := s.Speakers.ListByMeeting(ctx, meetingID)
		if err != nil {
			return err
		}
		created, err = s.Speakers.Create(ctx, meetingID, domain.NextSpeakerNumber(speakers))
		return err
	})
	if err != nil {
		return SpeakerDetail{}, err
	}
	return SpeakerDetail{Speaker: created, Suggestions: []domain.SpeakerSuggestion{}}, nil
}

func (s *Service) RenameSpeaker(ctx context.Context, accountID, meetingID, speakerID int64, name *string) (SpeakerDetail, error) {
	normalized := ""
	if name != nil {
		var err error
		if normalized, err = domain.NormalizeSpeakerName(*name); err != nil {
			return SpeakerDetail{}, err
		}
	}
	err := s.Tx.InTx(ctx, func(ctx context.Context) error {
		meeting, err := s.Meetings.FindForUpdate(ctx, accountID, meetingID)
		if err != nil {
			return err
		}
		if err := meeting.EnsureTranscriptEditable(); err != nil {
			return err
		}
		if _, err := s.Speakers.Find(ctx, accountID, meetingID, speakerID); err != nil {
			return err
		}
		return s.Speakers.Rename(ctx, speakerID, normalized)
	})
	if err != nil {
		return SpeakerDetail{}, err
	}
	return s.detail(ctx, meetingID, speakerID)
}

func (s *Service) AcceptSuggestion(ctx context.Context, accountID, meetingID, speakerID, suggestionID int64) (SpeakerDetail, error) {
	err := s.Tx.InTx(ctx, func(ctx context.Context) error {
		meeting, err := s.Meetings.FindForUpdate(ctx, accountID, meetingID)
		if err != nil {
			return err
		}
		if err := meeting.EnsureTranscriptEditable(); err != nil {
			return err
		}
		suggestion, err := s.Speakers.FindSuggestion(ctx, accountID, meetingID, speakerID, suggestionID)
		if err != nil {
			return err
		}
		if suggestion.Status != domain.SuggestionStatusPending {
			return domain.ErrSuggestionNotFound
		}
		if err := s.Speakers.Rename(ctx, speakerID, suggestion.Name); err != nil {
			return err
		}
		return s.Speakers.DismissPending(ctx, speakerID)
	})
	if err != nil {
		return SpeakerDetail{}, err
	}
	return s.detail(ctx, meetingID, speakerID)
}

func (s *Service) DismissSuggestion(ctx context.Context, accountID, meetingID, speakerID, suggestionID int64) error {
	return s.Tx.InTx(ctx, func(ctx context.Context) error {
		suggestion, err := s.Speakers.FindSuggestion(ctx, accountID, meetingID, speakerID, suggestionID)
		if err != nil {
			return err
		}
		if suggestion.Status != domain.SuggestionStatusPending {
			return domain.ErrSuggestionNotFound
		}
		return s.Speakers.SetSuggestionStatus(ctx, suggestion.ID, domain.SuggestionStatusDismissed)
	})
}
