package shared

import (
	"context"

	"framenotes/api/internal/domain"
	"framenotes/api/internal/domain/ports"
)

type Service struct {
	meetings ports.MeetingRepository
	clips    ports.ClipRepository
}

func NewService(meetings ports.MeetingRepository, clips ports.ClipRepository) *Service {
	return &Service{meetings: meetings, clips: clips}
}

type Clip struct {
	Clip    domain.Clip
	Meeting domain.Meeting
}

func (s *Service) Meeting(ctx context.Context, token string) (domain.Meeting, error) {
	if token == "" {
		return domain.Meeting{}, domain.ErrShareInvalid
	}
	return s.meetings.FindByShareToken(ctx, token)
}

func (s *Service) Clip(ctx context.Context, token string) (Clip, error) {
	if token == "" {
		return Clip{}, domain.ErrShareInvalid
	}
	clip, err := s.clips.FindByShareToken(ctx, token)
	if err != nil {
		return Clip{}, err
	}
	if err := clip.EnsureReady(); err != nil {
		return Clip{}, domain.ErrShareInvalid
	}
	meeting, err := s.meetings.Get(ctx, clip.MeetingID)
	if err != nil {
		return Clip{}, domain.ErrShareInvalid
	}
	return Clip{Clip: clip, Meeting: meeting}, nil
}
