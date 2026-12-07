package task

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
	Projects      ports.ProjectRepository
	Versions      ports.VersionRepository
	Comments      ports.CommentRepository
	Tasks         ports.TaskRepository
	Verifications ports.VerificationRepository
	Media         ports.MediaStore
	Processor     ports.MediaProcessor
	Writer        ports.TaskWriter
	Queue         ports.JobQueue
}

type UseCase struct {
	Dependencies
}

func NewUseCase(dependencies Dependencies) *UseCase {
	return &UseCase{Dependencies: dependencies}
}

func (u *UseCase) Board(ctx context.Context, access domain.ProjectAccess, number int) (domain.TaskBoard, error) {
	located, err := lookup.Version(ctx, u.Versions, access, number)
	if err != nil {
		return domain.TaskBoard{}, err
	}
	tasks, err := u.Tasks.ListByProject(ctx, access.ProjectID)
	if err != nil {
		return domain.TaskBoard{}, err
	}
	history, err := u.Verifications.ListByProject(ctx, access.ProjectID)
	if err != nil {
		return domain.TaskBoard{}, err
	}
	comments, err := u.Comments.ListByVersion(ctx, located.Version.ID)
	if err != nil {
		return domain.TaskBoard{}, err
	}
	board := domain.TaskBoard{
		TasksStatus: located.Version.TasksStatus,
		Tasks:       domain.TaskViews(tasks, history, located.All, &located.Version),
	}
	for _, comment := range comments {
		if comment.NoChange {
			board.NoChangeComments = append(board.NoChangeComments, comment.ID)
		}
	}
	return board, nil
}

func (u *UseCase) Retry(ctx context.Context, access domain.ProjectAccess, number int) error {
	if !access.Actor.IsEditor() {
		return domain.ErrActionForbidden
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
		if !domain.NewVersionPermissions(access.Actor, fresh, located.IsLatest, 0, 0).RetryTasks {
			return domain.ErrTasksNotRetryable
		}
		return u.Versions.UpdateTasksStatus(ctx, fresh.ID, domain.TasksStatusGenerating)
	})
	if err != nil {
		return err
	}
	u.Queue.Enqueue(ctx, domain.Job{Kind: domain.JobKindGenerateTasks, ID: located.Version.ID})
	return nil
}

func (u *UseCase) Confirm(ctx context.Context, access domain.ProjectAccess, number int, taskID int64, confirmation domain.Confirmation, author string) (domain.TaskView, error) {
	if !access.Actor.IsReviewer() {
		return domain.TaskView{}, domain.ErrActionForbidden
	}
	if !confirmation.Valid() {
		return domain.TaskView{}, domain.ErrConfirmationInvalid
	}
	name, err := domain.NormalizeReviewerName(author)
	if err != nil {
		return domain.TaskView{}, err
	}
	located, err := lookup.Version(ctx, u.Versions, access, number)
	if err != nil {
		return domain.TaskView{}, err
	}
	err = u.Transactor.InTx(ctx, func(ctx context.Context) error {
		fresh, err := u.Versions.FindForUpdate(ctx, located.Version.ID)
		if err != nil {
			return err
		}
		if err := domain.EnsureOpenRound(fresh, located.IsLatest); err != nil {
			return err
		}
		task, err := u.Tasks.Find(ctx, taskID)
		if err != nil {
			return err
		}
		if task.ProjectID != access.ProjectID {
			return domain.ErrTaskNotFound
		}
		verification, err := u.Verifications.FindByTaskAndVersion(ctx, task.ID, fresh.ID)
		if err != nil {
			return err
		}
		if err := u.Verifications.Confirm(ctx, verification.ID, confirmation, name); err != nil {
			return err
		}
		return u.Projects.Touch(ctx, access.ProjectID)
	})
	if err != nil {
		return domain.TaskView{}, err
	}
	slog.InfoContext(ctx, "task confirmed", "task_id", taskID, "version_id", located.Version.ID, "confirmation", confirmation)
	board, err := u.Board(ctx, access, number)
	if err != nil {
		return domain.TaskView{}, err
	}
	for _, view := range board.Tasks {
		if view.Task.ID == taskID {
			return view, nil
		}
	}
	return domain.TaskView{}, domain.ErrTaskNotFound
}

func (u *UseCase) Generate(ctx context.Context, versionID int64) error {
	version, err := u.Versions.Find(ctx, versionID)
	if err != nil {
		return err
	}
	if version.TasksStatus != domain.TasksStatusGenerating {
		return nil
	}
	proposal, comments, err := u.propose(ctx, version)
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		slog.WarnContext(ctx, "generating tasks failed", "version_id", version.ID, "error", err)
		return u.Versions.UpdateTasksStatus(ctx, version.ID, domain.TasksStatusFailed)
	}
	return u.store(ctx, version, proposal, comments)
}

func (u *UseCase) propose(ctx context.Context, version domain.Version) (domain.TaskProposal, []domain.Comment, error) {
	comments, err := u.Comments.ListByVersion(ctx, version.ID)
	if err != nil {
		return domain.TaskProposal{}, nil, err
	}
	if len(comments) == 0 {
		return domain.TaskProposal{}, nil, nil
	}
	project, err := u.Projects.Find(ctx, version.ProjectID)
	if err != nil {
		return domain.TaskProposal{}, nil, err
	}
	input := domain.TaskInput{Project: project, VersionNumber: version.Number}
	ids := make([]int64, 0, len(comments))
	for _, comment := range comments {
		atMs := comment.AtMs(version.Media.FrameRate)
		image, err := u.frame(ctx, version, atMs)
		if err != nil {
			return domain.TaskProposal{}, nil, err
		}
		input.Comments = append(input.Comments, domain.CommentFrame{Comment: comment, AtMs: atMs, Image: image})
		ids = append(ids, comment.ID)
	}
	proposed, err := u.Writer.Propose(ctx, input)
	if err != nil {
		return domain.TaskProposal{}, nil, fmt.Errorf("propose tasks: %w", err)
	}
	normalized, err := proposed.Normalize(ids)
	return normalized, comments, err
}

func (u *UseCase) frame(ctx context.Context, version domain.Version, atMs int64) ([]byte, error) {
	path := u.Media.FramePath(version.ID, atMs)
	exists, err := u.Media.Exists(ctx, path)
	if err != nil {
		return nil, err
	}
	if !exists {
		if err := u.Processor.Frame(ctx, u.Media.VideoPath(version.ID), atMs, path); err != nil {
			return nil, fmt.Errorf("extract frame at %d ms: %w", atMs, err)
		}
	}
	return u.Media.Read(ctx, path)
}

func (u *UseCase) store(ctx context.Context, version domain.Version, proposal domain.TaskProposal, comments []domain.Comment) error {
	drafts := proposal.Drafts(comments, version.Media.FrameRate, version.ProjectID, version.ID)
	err := u.Transactor.InTx(ctx, func(ctx context.Context) error {
		for _, draft := range drafts {
			if _, err := u.Tasks.Create(ctx, draft); err != nil {
				return err
			}
		}
		if len(proposal.NoChange) > 0 {
			if err := u.Comments.MarkNoChange(ctx, proposal.NoChange); err != nil {
				return err
			}
		}
		if err := u.Versions.UpdateTasksStatus(ctx, version.ID, domain.TasksStatusReady); err != nil {
			return err
		}
		return u.Projects.Touch(ctx, version.ProjectID)
	})
	if err != nil {
		return err
	}
	slog.InfoContext(ctx, "tasks generated", "version_id", version.ID, "tasks", len(drafts), "no_change", len(proposal.NoChange))
	return nil
}

func (u *UseCase) Recover(ctx context.Context) error {
	generating, err := u.Versions.ListByTasksStatus(ctx, domain.TasksStatusGenerating)
	if err != nil {
		return err
	}
	for _, version := range generating {
		u.Queue.Enqueue(ctx, domain.Job{Kind: domain.JobKindGenerateTasks, ID: version.ID})
	}
	return nil
}
