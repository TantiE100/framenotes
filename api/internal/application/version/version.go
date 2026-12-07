package version

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"

	"framenotes/api/internal/application/lookup"
	"framenotes/api/internal/domain"
	"framenotes/api/internal/domain/ports"
)

type Dependencies struct {
	Transactor    ports.Transactor
	Projects      ports.ProjectRepository
	Versions      ports.VersionRepository
	Comments      ports.CommentRepository
	Tasks         ports.TaskRepository
	Verifications ports.VerificationRepository
	Transcripts   ports.TranscriptRepository
	Media         ports.MediaStore
	Processor     ports.MediaProcessor
	Transcriber   ports.Transcriber
	Queue         ports.JobQueue
}

type UseCase struct {
	Dependencies
}

func NewUseCase(dependencies Dependencies) *UseCase {
	return &UseCase{Dependencies: dependencies}
}

type sizeLimit struct {
	source   io.Reader
	read     int64
	exceeded bool
}

func (s *sizeLimit) Read(buffer []byte) (int, error) {
	count, err := s.source.Read(buffer)
	s.read += int64(count)
	if s.read > domain.UploadMaxBytes {
		s.exceeded = true
		return count, domain.ErrUploadTooLarge
	}
	return count, err
}

func (u *UseCase) Upload(ctx context.Context, access domain.ProjectAccess, source io.Reader) (domain.Version, error) {
	var created domain.Version
	err := u.Transactor.InTx(ctx, func(ctx context.Context) error {
		if _, err := u.Projects.FindForUpdate(ctx, access.ProjectID); err != nil {
			return err
		}
		versions, err := u.Versions.ListByProject(ctx, access.ProjectID)
		if err != nil {
			return fmt.Errorf("list versions of project %d: %w", access.ProjectID, err)
		}
		if err := domain.EnsureUpload(access.Actor, domain.LatestVersion(versions)); err != nil {
			return err
		}
		created, err = u.Versions.Create(ctx, access.ProjectID, domain.NextVersionNumber(versions))
		return err
	})
	if err != nil {
		return domain.Version{}, err
	}
	limited := &sizeLimit{source: source}
	if err := u.Media.SaveSource(ctx, created.ID, limited); err != nil {
		return domain.Version{}, u.discard(ctx, created, uploadFailure(limited, err))
	}
	if err := domain.ValidateUploadSize(limited.read); err != nil {
		return domain.Version{}, u.discard(ctx, created, err)
	}
	if err := u.Projects.Touch(ctx, access.ProjectID); err != nil {
		return domain.Version{}, err
	}
	u.Queue.Enqueue(ctx, domain.Job{Kind: domain.JobKindProcessVersion, ID: created.ID})
	slog.InfoContext(ctx, "version uploaded", "version_id", created.ID, "project_id", access.ProjectID, "number", created.Number, "bytes", limited.read)
	return created, nil
}

func uploadFailure(limited *sizeLimit, err error) error {
	if limited.exceeded {
		return domain.ErrUploadTooLarge
	}
	slog.Warn("saving the upload failed", "error", err)
	return domain.ErrProcessingSave
}

func (u *UseCase) discard(ctx context.Context, version domain.Version, reason error) error {
	cleanup := context.WithoutCancel(ctx)
	u.fail(cleanup, version, reason.Error())
	return reason
}

func (u *UseCase) fail(ctx context.Context, version domain.Version, reason string) {
	if err := u.Versions.MarkFailed(ctx, version.ID, reason); err != nil {
		slog.ErrorContext(ctx, "marking the version as failed did not work", "version_id", version.ID, "error", err)
		return
	}
	if err := u.Media.DeleteVersion(ctx, version.ID); err != nil {
		slog.WarnContext(ctx, "deleting the files of a failed version did not work", "version_id", version.ID, "error", err)
	}
	slog.WarnContext(ctx, "version failed", "version_id", version.ID, "reason", reason)
}

func (u *UseCase) Process(ctx context.Context, versionID int64) error {
	version, err := u.Versions.Find(ctx, versionID)
	if err != nil {
		return err
	}
	if version.Status != domain.VersionStatusProcessing {
		return nil
	}
	err = u.run(ctx, version)
	var known *domain.Error
	if errors.As(err, &known) && (known.Kind == domain.ErrorKindInvalid || known.Kind == domain.ErrorKindUnavailable) {
		u.fail(ctx, version, known.Message)
		return nil
	}
	return err
}

func (u *UseCase) step(ctx context.Context, err error, failure *domain.Error) error {
	if err == nil {
		return nil
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	slog.WarnContext(ctx, "processing step failed", "error", err, "reason", failure.Message)
	return failure
}

func (u *UseCase) run(ctx context.Context, version domain.Version) error {
	source, video := u.Media.SourcePath(version.ID), u.Media.VideoPath(version.ID)
	info, err := u.Processor.Probe(ctx, source)
	if err := u.step(ctx, err, domain.ErrProcessingUnreadable); err != nil {
		return err
	}
	if err := info.Validate(); err != nil {
		return err
	}
	if err := u.step(ctx, u.Processor.Normalize(ctx, source, video, info), domain.ErrProcessingNormalize); err != nil {
		return err
	}
	played, err := u.Processor.Probe(ctx, video)
	if err := u.step(ctx, err, domain.ErrProcessingUnreadable); err != nil {
		return err
	}
	media := domain.VersionMedia{DurationMs: played.DurationMs, FrameRate: played.FrameRate, Width: played.Width, Height: played.Height, HasAudio: played.HasAudio}
	if media.DurationMs <= 0 || !media.FrameRate.Valid() || media.Width <= 0 || media.Height <= 0 {
		return domain.ErrProcessingUnreadable
	}
	err = u.Processor.Poster(ctx, video, u.Media.PosterPath(version.ID), media.PosterMs())
	if err := u.step(ctx, err, domain.ErrProcessingPoster); err != nil {
		return err
	}
	waveform, segments, err := u.listen(ctx, version, video, media)
	if err != nil {
		return err
	}
	return u.finish(ctx, version, media, waveform, segments)
}

func (u *UseCase) listen(ctx context.Context, version domain.Version, video string, media domain.VersionMedia) ([]float64, []domain.TranscriptSegment, error) {
	if !media.HasAudio {
		return domain.FlatWaveform(), nil, nil
	}
	peaks, err := u.Processor.Waveform(ctx, video, domain.WaveformPeaks)
	if err := u.step(ctx, err, domain.ErrProcessingWaveform); err != nil {
		return nil, nil, err
	}
	waveform, err := domain.NormalizeWaveform(peaks)
	if err := u.step(ctx, err, domain.ErrProcessingWaveform); err != nil {
		return nil, nil, err
	}
	audio := u.Media.AudioPath(version.ID)
	if err := u.step(ctx, u.Processor.ExtractAudio(ctx, video, audio), domain.ErrProcessingAudio); err != nil {
		return nil, nil, err
	}
	spoken, err := u.Transcriber.Transcribe(ctx, audio)
	if err := u.step(ctx, err, domain.ErrProcessingTranscribe); err != nil {
		return nil, nil, err
	}
	if err := u.Media.Remove(ctx, audio); err != nil {
		slog.WarnContext(ctx, "removing the extracted audio did not work", "version_id", version.ID, "error", err)
	}
	return waveform, domain.CleanSegments(spoken, media.DurationMs), nil
}

func (u *UseCase) finish(ctx context.Context, version domain.Version, media domain.VersionMedia, waveform []float64, segments []domain.TranscriptSegment) error {
	var verifications []domain.Verification
	err := u.Transactor.InTx(ctx, func(ctx context.Context) error {
		if err := u.Versions.MarkReady(ctx, version.ID, media, waveform); err != nil {
			return err
		}
		if err := u.Transcripts.Replace(ctx, version.ID, segments); err != nil {
			return err
		}
		scheduled, err := u.schedule(ctx, version)
		if err != nil {
			return err
		}
		verifications = scheduled
		return u.Projects.Touch(ctx, version.ProjectID)
	})
	if err != nil {
		return err
	}
	for _, verification := range verifications {
		u.Queue.Enqueue(ctx, domain.Job{Kind: domain.JobKindVerifyTask, ID: verification.ID})
	}
	slog.InfoContext(ctx, "version ready", "version_id", version.ID, "number", version.Number, "verifications", len(verifications))
	return nil
}

func (u *UseCase) schedule(ctx context.Context, version domain.Version) ([]domain.Verification, error) {
	if version.Number < 2 {
		return nil, nil
	}
	tasks, err := u.Tasks.ListByProject(ctx, version.ProjectID)
	if err != nil {
		return nil, fmt.Errorf("list tasks of project %d: %w", version.ProjectID, err)
	}
	history, err := u.Verifications.ListByProject(ctx, version.ProjectID)
	if err != nil {
		return nil, fmt.Errorf("list verifications of project %d: %w", version.ProjectID, err)
	}
	var scheduled []domain.Verification
	for _, task := range domain.OpenTasks(tasks, history) {
		verification, err := u.Verifications.FindByTaskAndVersion(ctx, task.ID, version.ID)
		if errors.Is(err, domain.ErrVerificationNotFound) {
			verification, err = u.Verifications.Create(ctx, task.ID, version.ID)
		}
		if err != nil {
			return nil, err
		}
		scheduled = append(scheduled, verification)
	}
	return scheduled, nil
}

func (u *UseCase) Detail(ctx context.Context, access domain.ProjectAccess, number int) (domain.VersionView, error) {
	located, err := lookup.Version(ctx, u.Versions, access, number)
	if err != nil {
		return domain.VersionView{}, err
	}
	comments, err := u.Comments.ListByVersion(ctx, located.Version.ID)
	if err != nil {
		return domain.VersionView{}, err
	}
	openTasks, err := u.countOpenTasks(ctx, access.ProjectID)
	if err != nil {
		return domain.VersionView{}, err
	}
	return domain.VersionView{
		Detail: domain.VersionDetail{
			Version:     located.Version,
			IsLatest:    located.IsLatest,
			NewComments: len(comments),
			OpenTasks:   openTasks,
			Permissions: domain.NewVersionPermissions(access.Actor, located.Version, located.IsLatest, len(comments), openTasks),
		},
		Upload: domain.EnsureUpload(access.Actor, located.Latest) == nil,
	}, nil
}

func (u *UseCase) countOpenTasks(ctx context.Context, projectID int64) (int, error) {
	tasks, err := u.Tasks.ListByProject(ctx, projectID)
	if err != nil {
		return 0, err
	}
	history, err := u.Verifications.ListByProject(ctx, projectID)
	if err != nil {
		return 0, err
	}
	return len(domain.OpenTasks(tasks, history)), nil
}

func (u *UseCase) readyFile(ctx context.Context, access domain.ProjectAccess, number int, path func(int64) string) (string, error) {
	located, err := lookup.Version(ctx, u.Versions, access, number)
	if err != nil {
		return "", err
	}
	if located.Version.Status != domain.VersionStatusReady {
		return "", domain.ErrMediaMissing
	}
	file := path(located.Version.ID)
	exists, err := u.Media.Exists(ctx, file)
	if err != nil {
		return "", err
	}
	if !exists {
		return "", domain.ErrMediaMissing
	}
	return file, nil
}

func (u *UseCase) Video(ctx context.Context, access domain.ProjectAccess, number int) (string, error) {
	return u.readyFile(ctx, access, number, u.Media.VideoPath)
}

func (u *UseCase) Poster(ctx context.Context, access domain.ProjectAccess, number int) (string, error) {
	return u.readyFile(ctx, access, number, u.Media.PosterPath)
}

func (u *UseCase) Transcript(ctx context.Context, access domain.ProjectAccess, number int) ([]domain.TranscriptSegment, error) {
	located, err := lookup.Version(ctx, u.Versions, access, number)
	if err != nil {
		return nil, err
	}
	return u.Transcripts.ListByVersion(ctx, located.Version.ID)
}

func (u *UseCase) Decide(ctx context.Context, access domain.ProjectAccess, number int, author string, decision domain.Decision) error {
	if !access.Actor.IsReviewer() {
		return domain.ErrActionForbidden
	}
	name, err := domain.NormalizeReviewerName(author)
	if err != nil {
		return err
	}
	located, err := lookup.Version(ctx, u.Versions, access, number)
	if err != nil {
		return err
	}
	err = u.Transactor.InTx(ctx, func(ctx context.Context) error {
		fresh, err := u.Versions.FindForUpdate(ctx, located.Version.ID)
		if err != nil {
			return err
		}
		if err := domain.EnsureOpenRound(fresh, located.IsLatest); err != nil {
			return err
		}
		comments, err := u.Comments.ListByVersion(ctx, fresh.ID)
		if err != nil {
			return err
		}
		openTasks, err := u.countOpenTasks(ctx, access.ProjectID)
		if err != nil {
			return err
		}
		if err := domain.ValidateDecision(decision, len(comments), openTasks); err != nil {
			return err
		}
		if err := u.Versions.Decide(ctx, fresh.ID, decision, name); err != nil {
			return err
		}
		if decision == domain.DecisionChangesRequested {
			if err := u.Versions.UpdateTasksStatus(ctx, fresh.ID, domain.TasksStatusGenerating); err != nil {
				return err
			}
		}
		return u.Projects.Touch(ctx, access.ProjectID)
	})
	if err != nil {
		return err
	}
	slog.InfoContext(ctx, "version decided", "version_id", located.Version.ID, "decision", decision)
	if decision == domain.DecisionChangesRequested {
		u.Queue.Enqueue(ctx, domain.Job{Kind: domain.JobKindGenerateTasks, ID: located.Version.ID})
	}
	return nil
}

func (u *UseCase) Recover(ctx context.Context) error {
	processing, err := u.Versions.ListByStatus(ctx, domain.VersionStatusProcessing)
	if err != nil {
		return err
	}
	for _, version := range processing {
		u.Queue.Enqueue(ctx, domain.Job{Kind: domain.JobKindProcessVersion, ID: version.ID})
	}
	return nil
}
