package comment

import (
	"context"
	"log/slog"

	"framenotes/api/internal/application/lookup"
	"framenotes/api/internal/domain"
	"framenotes/api/internal/domain/ports"
)

type Dependencies struct {
	Transactor ports.Transactor
	Projects   ports.ProjectRepository
	Versions   ports.VersionRepository
	Comments   ports.CommentRepository
}

type UseCase struct {
	Dependencies
}

func NewUseCase(dependencies Dependencies) *UseCase {
	return &UseCase{Dependencies: dependencies}
}

func (u *UseCase) List(ctx context.Context, access domain.ProjectAccess, number int) ([]domain.Comment, error) {
	located, err := lookup.Version(ctx, u.Versions, access, number)
	if err != nil {
		return nil, err
	}
	return u.Comments.ListByVersion(ctx, located.Version.ID)
}

func (u *UseCase) inOpenRound(ctx context.Context, access domain.ProjectAccess, number int, change func(ctx context.Context, version domain.Version) error) error {
	if !access.Actor.IsReviewer() {
		return domain.ErrActionForbidden
	}
	located, err := lookup.Version(ctx, u.Versions, access, number)
	if err != nil {
		return err
	}
	return u.Transactor.InTx(ctx, func(ctx context.Context) error {
		fresh, err := u.Versions.FindForUpdate(ctx, located.Version.ID)
		if err != nil {
			return err
		}
		if err := domain.EnsureOpenRound(fresh, located.IsLatest); err != nil {
			return err
		}
		if err := change(ctx, fresh); err != nil {
			return err
		}
		return u.Projects.Touch(ctx, access.ProjectID)
	})
}

func (u *UseCase) Create(ctx context.Context, access domain.ProjectAccess, number int, draft domain.CommentDraft) (domain.Comment, error) {
	var created domain.Comment
	err := u.inOpenRound(ctx, access, number, func(ctx context.Context, version domain.Version) error {
		normalized, err := draft.Normalize(version)
		if err != nil {
			return err
		}
		created, err = u.Comments.Create(ctx, version.ID, normalized)
		return err
	})
	if err != nil {
		return domain.Comment{}, err
	}
	slog.InfoContext(ctx, "comment created", "comment_id", created.ID, "version_id", created.VersionID, "frame", created.Frame)
	return created, nil
}

func (u *UseCase) Update(ctx context.Context, access domain.ProjectAccess, number int, id int64, edit domain.CommentEdit) (domain.Comment, error) {
	var updated domain.Comment
	err := u.inOpenRound(ctx, access, number, func(ctx context.Context, version domain.Version) error {
		existing, err := u.Comments.Find(ctx, id)
		if err != nil {
			return err
		}
		if !existing.BelongsTo(version) {
			return domain.ErrCommentNotFound
		}
		normalized, err := edit.Normalize()
		if err != nil {
			return err
		}
		updated, err = u.Comments.Update(ctx, id, normalized)
		return err
	})
	return updated, err
}

func (u *UseCase) Delete(ctx context.Context, access domain.ProjectAccess, number int, id int64) error {
	return u.inOpenRound(ctx, access, number, func(ctx context.Context, version domain.Version) error {
		existing, err := u.Comments.Find(ctx, id)
		if err != nil {
			return err
		}
		if !existing.BelongsTo(version) {
			return domain.ErrCommentNotFound
		}
		return u.Comments.Delete(ctx, id)
	})
}
