package assistant

import (
	"context"
	"log/slog"

	"framenotes/api/internal/domain"
	"framenotes/api/internal/domain/ports"
)

type Dependencies struct {
	Projects      ports.ProjectRepository
	Versions      ports.VersionRepository
	Comments      ports.CommentRepository
	Tasks         ports.TaskRepository
	Verifications ports.VerificationRepository
	Transcripts   ports.TranscriptRepository
	Assistant     ports.Assistant
}

type UseCase struct {
	Dependencies
}

func NewUseCase(dependencies Dependencies) *UseCase {
	return &UseCase{Dependencies: dependencies}
}

func (u *UseCase) Ask(ctx context.Context, access domain.ProjectAccess, conversation []domain.ChatMessage, emit func(delta string) error) error {
	digest, err := u.digest(ctx, access)
	if err != nil {
		return err
	}
	var emitFailure error
	forward := func(delta string) error {
		emitFailure = emit(delta)
		return emitFailure
	}
	if err := u.Assistant.Answer(ctx, digest, conversation, forward); err != nil {
		if emitFailure != nil {
			return emitFailure
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		slog.WarnContext(ctx, "assistant failed", "project_id", access.ProjectID, "error", err)
		return domain.ErrAssistantFailed
	}
	return nil
}

func (u *UseCase) digest(ctx context.Context, access domain.ProjectAccess) (domain.ProjectDigest, error) {
	project, err := u.Projects.Find(ctx, access.ProjectID)
	if err != nil {
		return domain.ProjectDigest{}, err
	}
	versions, err := u.Versions.ListByProject(ctx, project.ID)
	if err != nil {
		return domain.ProjectDigest{}, err
	}
	digest := domain.ProjectDigest{Project: project, Status: domain.DeriveProjectStatus(domain.LatestVersion(versions))}
	for _, version := range domain.CurrentVersions(versions, domain.Actor{Kind: domain.ActorKindReviewer}) {
		comments, err := u.Comments.ListByVersion(ctx, version.ID)
		if err != nil {
			return domain.ProjectDigest{}, err
		}
		speech, err := u.Transcripts.ListByVersion(ctx, version.ID)
		if err != nil {
			return domain.ProjectDigest{}, err
		}
		digest.Versions = append(digest.Versions, domain.VersionDigest{Version: version, Comments: comments, Transcript: speech})
	}
	tasks, err := u.Tasks.ListByProject(ctx, project.ID)
	if err != nil {
		return domain.ProjectDigest{}, err
	}
	history, err := u.Verifications.ListByProject(ctx, project.ID)
	if err != nil {
		return domain.ProjectDigest{}, err
	}
	digest.Tasks = domain.TaskViews(tasks, history, versions, nil)
	return digest, nil
}
