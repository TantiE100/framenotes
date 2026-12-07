package verification

import (
	"context"
	"fmt"
	"log/slog"

	"framenotes/api/internal/application/lookup"
	"framenotes/api/internal/domain"
	"framenotes/api/internal/domain/ports"
)

type Dependencies struct {
	Transactor    ports.Transactor
	Versions      ports.VersionRepository
	Comments      ports.CommentRepository
	Tasks         ports.TaskRepository
	Verifications ports.VerificationRepository
	Transcripts   ports.TranscriptRepository
	Media         ports.MediaStore
	Processor     ports.MediaProcessor
	Verifier      ports.ChangeVerifier
	Queue         ports.JobQueue
}

type UseCase struct {
	Dependencies
}

func NewUseCase(dependencies Dependencies) *UseCase {
	return &UseCase{Dependencies: dependencies}
}

func (u *UseCase) Verify(ctx context.Context, verificationID int64) error {
	verification, err := u.Verifications.Find(ctx, verificationID)
	if err != nil {
		return err
	}
	if verification.Status != domain.VerificationStatusPending {
		return nil
	}
	result, reason, err := u.judge(ctx, verification)
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		slog.WarnContext(ctx, "verification failed", "verification_id", verification.ID, "error", err)
		return u.Verifications.MarkFailed(ctx, verification.ID, reason)
	}
	if err := u.Verifications.Complete(ctx, verification.ID, result); err != nil {
		return err
	}
	slog.InfoContext(ctx, "verification done", "verification_id", verification.ID, "verdict", result.Verdict)
	return nil
}

func (u *UseCase) judge(ctx context.Context, verification domain.Verification) (domain.VerificationResult, string, error) {
	task, err := u.Tasks.Find(ctx, verification.TaskID)
	if err != nil {
		return domain.VerificationResult{}, domain.ErrVerificationFailed.Message, err
	}
	after, err := u.Versions.Find(ctx, verification.VersionID)
	if err != nil {
		return domain.VerificationResult{}, domain.ErrVerificationFailed.Message, err
	}
	versions, err := u.Versions.ListByProject(ctx, after.ProjectID)
	if err != nil {
		return domain.VerificationResult{}, domain.ErrVerificationFailed.Message, err
	}
	before := domain.PreviousVersion(versions, after.Number)
	if before == nil {
		return domain.VerificationResult{}, domain.ErrVerificationFailed.Message, fmt.Errorf("version %d has no previous version", after.ID)
	}
	if skipped, skip := domain.CheckVerifiableTime(task, *before, after); skip {
		return skipped, "", nil
	}
	input, err := u.input(ctx, task, *before, after)
	if err != nil {
		return domain.VerificationResult{}, domain.ErrVerificationFrames.Message, err
	}
	answer, err := u.Verifier.Verify(ctx, input)
	if err != nil {
		return domain.VerificationResult{}, domain.ErrVerificationFailed.Message, fmt.Errorf("verify task %d: %w", task.ID, err)
	}
	normalized, err := answer.Normalize()
	if err != nil {
		return domain.VerificationResult{}, domain.ErrVerificationFailed.Message, err
	}
	return normalized, "", nil
}

func (u *UseCase) input(ctx context.Context, task domain.Task, before, after domain.Version) (domain.VerificationInput, error) {
	comments := make([]domain.Comment, 0, len(task.CommentIDs))
	for _, id := range task.CommentIDs {
		comment, err := u.Comments.Find(ctx, id)
		if err != nil {
			return domain.VerificationInput{}, err
		}
		comments = append(comments, comment)
	}
	beforeImage, err := u.frame(ctx, before, task.AtMs)
	if err != nil {
		return domain.VerificationInput{}, err
	}
	afterImage, err := u.frame(ctx, after, task.AtMs)
	if err != nil {
		return domain.VerificationInput{}, err
	}
	beforeSpeech, err := u.Transcripts.ListByVersion(ctx, before.ID)
	if err != nil {
		return domain.VerificationInput{}, err
	}
	afterSpeech, err := u.Transcripts.ListByVersion(ctx, after.ID)
	if err != nil {
		return domain.VerificationInput{}, err
	}
	return domain.VerificationInput{
		Task:         task,
		Comments:     comments,
		BeforeNumber: before.Number,
		AfterNumber:  after.Number,
		BeforeImage:  beforeImage,
		AfterImage:   afterImage,
		BeforeSpeech: domain.SegmentsAround(beforeSpeech, task.AtMs),
		AfterSpeech:  domain.SegmentsAround(afterSpeech, task.AtMs),
	}, nil
}

func (u *UseCase) frame(ctx context.Context, version domain.Version, atMs int64) ([]byte, error) {
	path := u.Media.FramePath(version.ID, atMs)
	exists, err := u.Media.Exists(ctx, path)
	if err != nil {
		return nil, err
	}
	if !exists {
		if err := u.Processor.Frame(ctx, u.Media.VideoPath(version.ID), atMs, path); err != nil {
			return nil, fmt.Errorf("extract frame at %d ms of version %d: %w", atMs, version.ID, err)
		}
	}
	return u.Media.Read(ctx, path)
}

func (u *UseCase) verificationOf(ctx context.Context, located lookup.Located, access domain.ProjectAccess, taskID int64) (domain.Task, domain.Verification, error) {
	task, err := u.Tasks.Find(ctx, taskID)
	if err != nil {
		return domain.Task{}, domain.Verification{}, err
	}
	if task.ProjectID != access.ProjectID {
		return domain.Task{}, domain.Verification{}, domain.ErrTaskNotFound
	}
	verification, err := u.Verifications.FindByTaskAndVersion(ctx, task.ID, located.Version.ID)
	return task, verification, err
}

func (u *UseCase) Retry(ctx context.Context, access domain.ProjectAccess, number int, taskID int64) error {
	located, err := lookup.Version(ctx, u.Versions, access, number)
	if err != nil {
		return err
	}
	var retried domain.Verification
	err = u.Transactor.InTx(ctx, func(ctx context.Context) error {
		_, found, err := u.verificationOf(ctx, located, access, taskID)
		if err != nil {
			return err
		}
		locked, err := u.Verifications.FindForUpdate(ctx, found.ID)
		if err != nil {
			return err
		}
		if !locked.Retryable() {
			return domain.ErrVerificationNotRetryable
		}
		retried = locked
		return u.Verifications.MarkPending(ctx, locked.ID)
	})
	if err != nil {
		return err
	}
	u.Queue.Enqueue(ctx, domain.Job{Kind: domain.JobKindVerifyTask, ID: retried.ID})
	return nil
}

func (u *UseCase) Frame(ctx context.Context, access domain.ProjectAccess, number int, taskID int64, side domain.FrameSide) (string, error) {
	if !side.Valid() {
		return "", domain.ErrFrameSideInvalid
	}
	located, err := lookup.Version(ctx, u.Versions, access, number)
	if err != nil {
		return "", err
	}
	task, _, err := u.verificationOf(ctx, located, access, taskID)
	if err != nil {
		return "", err
	}
	shown := located.Version
	if side == domain.FrameSideBefore {
		before := domain.PreviousVersion(located.All, located.Version.Number)
		if before == nil {
			return "", domain.ErrFrameMissing
		}
		shown = *before
	}
	path := u.Media.FramePath(shown.ID, task.AtMs)
	exists, err := u.Media.Exists(ctx, path)
	if err != nil {
		return "", err
	}
	if !exists {
		return "", domain.ErrFrameMissing
	}
	return path, nil
}

func (u *UseCase) Recover(ctx context.Context) error {
	pending, err := u.Verifications.ListByStatus(ctx, domain.VerificationStatusPending)
	if err != nil {
		return err
	}
	for _, verification := range pending {
		u.Queue.Enqueue(ctx, domain.Job{Kind: domain.JobKindVerifyTask, ID: verification.ID})
	}
	return nil
}
