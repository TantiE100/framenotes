package meeting

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"path/filepath"
	"time"

	"framenotes/api/internal/domain"
	"framenotes/api/internal/domain/ports"
)

type Dependencies struct {
	Meetings  ports.MeetingRepository
	Speakers  ports.SpeakerRepository
	Scenes    ports.SceneRepository
	Store     ports.MediaStore
	Processor ports.MediaProcessor
	Queue     ports.JobQueue
	Tx        ports.Transactor
	Now       func() time.Time
	Random    io.Reader
}

type Service struct {
	Dependencies
}

func NewService(dependencies Dependencies) *Service {
	return &Service{Dependencies: dependencies}
}

type View struct {
	Meeting  domain.Meeting
	Speakers []domain.Speaker
}

type Summary = View

type Page struct {
	Items []Summary
	Next  *domain.MeetingCursor
}

type Upload struct {
	AccountID int64
	Title     string
	Source    domain.Source
	Filename  string
	Content   io.Reader
}

type Limits struct {
	RecordingMaxBytes      int64
	RecordingMaxDurationMs int64
	Extensions             []string
	MediaTypes             []string
	ClipMinDurationMs      int64
	ClipMaxDurationMs      int64
}

func (s *Service) Limits() Limits {
	return Limits{
		RecordingMaxBytes: domain.RecordingMaxBytes, RecordingMaxDurationMs: domain.RecordingMaxDurationMs,
		Extensions: domain.RecordingExtensions, MediaTypes: domain.RecordingMediaTypes,
		ClipMinDurationMs: domain.ClipMinDurationMs, ClipMaxDurationMs: domain.ClipMaxDurationMs,
	}
}

func (s *Service) Upload(ctx context.Context, input Upload) (View, error) {
	if !input.Source.Valid() {
		return View{}, domain.ErrSourceInvalid
	}
	title, err := domain.ResolveTitle(input.Title, input.Filename)
	if err != nil {
		return View{}, err
	}
	extension := domain.Extension(input.Filename)
	if !domain.AllowedExtension(extension) {
		return View{}, domain.ErrMediaFormat
	}
	path, err := s.Store.SaveUpload(ctx, input.Content)
	if err != nil {
		return View{}, fmt.Errorf("save upload: %w", err)
	}
	created, err := s.register(ctx, path, extension, title, input)
	if err != nil {
		if discardErr := s.Store.DiscardUpload(context.WithoutCancel(ctx), path); discardErr != nil {
			slog.WarnContext(ctx, "discard upload failed", "error", discardErr)
		}
		return View{}, err
	}
	s.Queue.Enqueue(ctx, domain.StepJob(domain.StepPrepare, created.ID))
	slog.InfoContext(ctx, "meeting uploaded", "meeting_id", created.ID, "duration_ms", created.DurationMs)
	return View{Meeting: created}, nil
}

func (s *Service) register(ctx context.Context, path, extension, title string, input Upload) (domain.Meeting, error) {
	info, err := s.Processor.Probe(ctx, path)
	if err != nil {
		if ctx.Err() != nil {
			return domain.Meeting{}, ctx.Err()
		}
		slog.WarnContext(ctx, "probe rejected upload", "error", err)
		return domain.Meeting{}, domain.ErrMediaUnreadable
	}
	if err := info.Validate(extension); err != nil {
		return domain.Meeting{}, err
	}
	var created domain.Meeting
	err = s.Tx.InTx(ctx, func(ctx context.Context) error {
		meeting, err := s.Meetings.Create(ctx, domain.MeetingDraft{
			AccountID: input.AccountID, Title: title, Source: input.Source, RecordedAt: domain.ResolveRecordedAt(info.CreationTime, s.Now()),
			DurationMs: info.DurationMs, HasVideo: info.HasVideo, HasAudio: info.HasAudio,
		})
		if err != nil {
			return fmt.Errorf("create meeting: %w", err)
		}
		if err := s.Store.AdoptUpload(ctx, path, meeting.ID, extension); err != nil {
			return fmt.Errorf("adopt upload: %w", err)
		}
		created = meeting
		return nil
	})
	if err != nil {
		return domain.Meeting{}, err
	}
	return created, nil
}

func (s *Service) List(ctx context.Context, accountID int64, after *domain.MeetingCursor) (Page, error) {
	meetings, err := s.Meetings.List(ctx, accountID, after, domain.LibraryPageSize+1)
	if err != nil {
		return Page{}, fmt.Errorf("list meetings: %w", err)
	}
	var next *domain.MeetingCursor
	if len(meetings) > domain.LibraryPageSize {
		meetings = meetings[:domain.LibraryPageSize]
		last := meetings[len(meetings)-1]
		next = &domain.MeetingCursor{RecordedAt: last.RecordedAt, ID: last.ID}
	}
	ids := make([]int64, 0, len(meetings))
	for _, meeting := range meetings {
		ids = append(ids, meeting.ID)
	}
	speakers, err := s.Speakers.ListByMeetings(ctx, ids)
	if err != nil {
		return Page{}, fmt.Errorf("list speakers: %w", err)
	}
	byMeeting := map[int64][]domain.Speaker{}
	for _, speaker := range speakers {
		byMeeting[speaker.MeetingID] = append(byMeeting[speaker.MeetingID], speaker)
	}
	page := Page{Items: make([]Summary, 0, len(meetings)), Next: next}
	for _, meeting := range meetings {
		page.Items = append(page.Items, Summary{Meeting: meeting, Speakers: byMeeting[meeting.ID]})
	}
	return page, nil
}

func (s *Service) Get(ctx context.Context, accountID, id int64) (View, error) {
	meeting, err := s.Meetings.Find(ctx, accountID, id)
	if err != nil {
		return View{}, err
	}
	return s.view(ctx, meeting)
}

func (s *Service) view(ctx context.Context, meeting domain.Meeting) (View, error) {
	speakers, err := s.Speakers.ListByMeeting(ctx, meeting.ID)
	if err != nil {
		return View{}, fmt.Errorf("list speakers: %w", err)
	}
	return View{Meeting: meeting, Speakers: speakers}, nil
}

func (s *Service) Rename(ctx context.Context, accountID, id int64, title string) (View, error) {
	normalized, err := domain.NormalizeTitle(title)
	if err != nil {
		return View{}, err
	}
	var updated domain.Meeting
	err = s.Tx.InTx(ctx, func(ctx context.Context) error {
		meeting, err := s.Meetings.FindForUpdate(ctx, accountID, id)
		if err != nil {
			return err
		}
		if err := s.Meetings.UpdateTitle(ctx, id, normalized); err != nil {
			return fmt.Errorf("update title: %w", err)
		}
		meeting.Title = normalized
		updated = meeting
		return nil
	})
	if err != nil {
		return View{}, err
	}
	return s.view(ctx, updated)
}

func (s *Service) Delete(ctx context.Context, accountID, id int64) error {
	err := s.Tx.InTx(ctx, func(ctx context.Context) error {
		if _, err := s.Meetings.FindForUpdate(ctx, accountID, id); err != nil {
			return err
		}
		return s.Meetings.Delete(ctx, id)
	})
	if err != nil {
		return err
	}
	if err := s.Store.DeleteMeeting(context.WithoutCancel(ctx), id); err != nil {
		slog.ErrorContext(ctx, "delete meeting files failed", "meeting_id", id, "error", err)
	}
	slog.InfoContext(ctx, "meeting deleted", "meeting_id", id)
	return nil
}

func (s *Service) Retry(ctx context.Context, accountID, id int64) (View, error) {
	var resumed domain.Meeting
	err := s.Tx.InTx(ctx, func(ctx context.Context) error {
		meeting, err := s.Meetings.FindForUpdate(ctx, accountID, id)
		if err != nil {
			return err
		}
		if err := meeting.EnsureCanRetry(); err != nil {
			return err
		}
		if err := s.Meetings.Resume(ctx, id, meeting.Step); err != nil {
			return fmt.Errorf("resume meeting: %w", err)
		}
		meeting.Status, meeting.Failure = domain.MeetingStatusProcessing, ""
		resumed = meeting
		return nil
	})
	if err != nil {
		return View{}, err
	}
	s.Queue.Enqueue(ctx, domain.StepJob(resumed.Step, id))
	return s.view(ctx, resumed)
}

func (s *Service) Share(ctx context.Context, accountID, id int64, enabled bool) (View, error) {
	var updated domain.Meeting
	err := s.Tx.InTx(ctx, func(ctx context.Context) error {
		meeting, err := s.Meetings.FindForUpdate(ctx, accountID, id)
		if err != nil {
			return err
		}
		token := meeting.ShareToken
		switch {
		case enabled && token == "":
			token, err = domain.NewShareToken(s.Random)
			if err != nil {
				return err
			}
		case !enabled:
			token = ""
		}
		if token != meeting.ShareToken {
			if err := s.Meetings.SetShareToken(ctx, id, token); err != nil {
				return fmt.Errorf("set share token: %w", err)
			}
		}
		meeting.ShareToken = token
		updated = meeting
		return nil
	})
	if err != nil {
		return View{}, err
	}
	return s.view(ctx, updated)
}

func (s *Service) Media(ctx context.Context, meeting domain.Meeting) (string, error) {
	return s.existing(ctx, s.Store.MediaPath(meeting.ID))
}

func (s *Service) Poster(ctx context.Context, meeting domain.Meeting) (string, error) {
	if !meeting.HasVideo {
		return "", domain.ErrMediaMissing
	}
	return s.existing(ctx, s.Store.PosterPath(meeting.ID))
}

func (s *Service) existing(ctx context.Context, path string) (string, error) {
	exists, err := s.Store.Exists(ctx, path)
	if err != nil {
		return "", fmt.Errorf("check %s: %w", filepath.Base(path), err)
	}
	if !exists {
		return "", domain.ErrMediaMissing
	}
	return path, nil
}

func (s *Service) SceneFrame(ctx context.Context, meeting domain.Meeting, sceneID int64, thumbnail bool) (string, error) {
	scene, err := s.Scenes.Find(ctx, meeting.AccountID, meeting.ID, sceneID)
	if err != nil {
		return "", err
	}
	if thumbnail {
		return s.existing(ctx, s.Store.SceneThumbnailPath(meeting.ID, scene.ID))
	}
	return s.existing(ctx, s.Store.ScenePath(meeting.ID, scene.ID))
}

func (s *Service) ListScenes(ctx context.Context, meeting domain.Meeting) ([]domain.Scene, error) {
	scenes, err := s.Scenes.ListByMeeting(ctx, meeting.ID)
	if err != nil {
		return nil, fmt.Errorf("list scenes: %w", err)
	}
	return scenes, nil
}

func (s *Service) ListSpeakers(ctx context.Context, meeting domain.Meeting) ([]domain.Speaker, error) {
	speakers, err := s.Speakers.ListByMeeting(ctx, meeting.ID)
	if err != nil {
		return nil, fmt.Errorf("list speakers: %w", err)
	}
	return speakers, nil
}
