package clip

import (
	"context"
	"fmt"
	"io"
	"log/slog"

	"framenotes/api/internal/domain"
	"framenotes/api/internal/domain/ports"
)

type Dependencies struct {
	Meetings ports.MeetingRepository
	Segments ports.SegmentRepository
	Clips    ports.ClipRepository
	Store    ports.MediaStore
	Queue    ports.JobQueue
	Tx       ports.Transactor
	Random   io.Reader
}

type Service struct {
	Dependencies
}

func NewService(dependencies Dependencies) *Service {
	return &Service{Dependencies: dependencies}
}

type Input struct {
	Title string
	Start domain.ClipBound
	End   domain.ClipBound
}

func (s *Service) Create(ctx context.Context, accountID, meetingID int64, input Input) (domain.Clip, error) {
	title, err := domain.NormalizeClipTitle(input.Title)
	if err != nil {
		return domain.Clip{}, err
	}
	var created domain.Clip
	err = s.Tx.InTx(ctx, func(ctx context.Context) error {
		meeting, err := s.Meetings.FindForUpdate(ctx, accountID, meetingID)
		if err != nil {
			return err
		}
		if err := meeting.EnsureTranscriptEditable(); err != nil {
			return err
		}
		segments, err := s.Segments.ListByMeeting(ctx, meetingID)
		if err != nil {
			return fmt.Errorf("list segments: %w", err)
		}
		draft, err := domain.ResolveClipRange(segments, input.Start, input.End)
		if err != nil {
			return err
		}
		draft.MeetingID, draft.Title = meetingID, title
		created, err = s.Clips.Create(ctx, draft)
		if err != nil {
			return fmt.Errorf("create clip: %w", err)
		}
		return nil
	})
	if err != nil {
		return domain.Clip{}, err
	}
	s.Queue.Enqueue(ctx, domain.ClipJob(created.ID))
	return created, nil
}

func (s *Service) List(ctx context.Context, accountID, meetingID int64) ([]domain.Clip, error) {
	if _, err := s.Meetings.Find(ctx, accountID, meetingID); err != nil {
		return nil, err
	}
	clips, err := s.Clips.ListByMeeting(ctx, meetingID)
	if err != nil {
		return nil, fmt.Errorf("list clips: %w", err)
	}
	return clips, nil
}

func (s *Service) Get(ctx context.Context, accountID, meetingID, id int64) (domain.Clip, error) {
	return s.Clips.Find(ctx, accountID, meetingID, id)
}

func (s *Service) Delete(ctx context.Context, accountID, meetingID, id int64) error {
	err := s.Tx.InTx(ctx, func(ctx context.Context) error {
		clip, err := s.Clips.Find(ctx, accountID, meetingID, id)
		if err != nil {
			return err
		}
		return s.Clips.Delete(ctx, clip.ID)
	})
	if err != nil {
		return err
	}
	if err := s.Store.DeleteClip(context.WithoutCancel(ctx), meetingID, id); err != nil {
		slog.ErrorContext(ctx, "delete clip file failed", "clip_id", id, "error", err)
	}
	return nil
}

func (s *Service) Video(ctx context.Context, clip domain.Clip) (string, error) {
	if err := clip.EnsureReady(); err != nil {
		return "", err
	}
	path := s.Store.ClipPath(clip.MeetingID, clip.ID)
	exists, err := s.Store.Exists(ctx, path)
	if err != nil {
		return "", fmt.Errorf("check clip file: %w", err)
	}
	if !exists {
		return "", domain.ErrMediaMissing
	}
	return path, nil
}

func (s *Service) Share(ctx context.Context, accountID, meetingID, id int64, enabled bool) (domain.Clip, error) {
	var updated domain.Clip
	err := s.Tx.InTx(ctx, func(ctx context.Context) error {
		clip, err := s.Clips.Find(ctx, accountID, meetingID, id)
		if err != nil {
			return err
		}
		if enabled {
			if err := clip.EnsureReady(); err != nil {
				return err
			}
		}
		token := clip.ShareToken
		switch {
		case enabled && token == "":
			if token, err = domain.NewShareToken(s.Random); err != nil {
				return err
			}
		case !enabled:
			token = ""
		}
		if token != clip.ShareToken {
			if err := s.Clips.SetShareToken(ctx, clip.ID, token); err != nil {
				return fmt.Errorf("set clip share token: %w", err)
			}
		}
		clip.ShareToken = token
		updated = clip
		return nil
	})
	return updated, err
}
