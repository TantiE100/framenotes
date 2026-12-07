package project

import (
	"context"
	"fmt"
	"io"

	"framenotes/api/internal/domain"
	"framenotes/api/internal/domain/ports"
)

type UseCase struct {
	projects ports.ProjectRepository
	versions ports.VersionRepository
	random   io.Reader
}

func NewUseCase(projects ports.ProjectRepository, versions ports.VersionRepository, random io.Reader) *UseCase {
	return &UseCase{projects: projects, versions: versions, random: random}
}

func (u *UseCase) List(ctx context.Context) ([]domain.ProjectSummary, error) {
	projects, err := u.projects.List(ctx)
	if err != nil {
		return nil, err
	}
	ids := make([]int64, len(projects))
	for i, project := range projects {
		ids[i] = project.ID
	}
	versions, err := u.versions.ListByProjects(ctx, ids)
	if err != nil {
		return nil, err
	}
	byProject := map[int64][]domain.Version{}
	for _, version := range versions {
		byProject[version.ProjectID] = append(byProject[version.ProjectID], version)
	}
	summaries := make([]domain.ProjectSummary, 0, len(projects))
	for _, project := range projects {
		latest := domain.LatestVersion(byProject[project.ID])
		summaries = append(summaries, domain.ProjectSummary{Project: project, Latest: latest, Status: domain.DeriveProjectStatus(latest)})
	}
	return summaries, nil
}

func (u *UseCase) Create(ctx context.Context, editorID int64, draft domain.ProjectDraft) (domain.Project, error) {
	normalized, err := draft.Normalize()
	if err != nil {
		return domain.Project{}, err
	}
	token, err := domain.NewReviewToken(u.random)
	if err != nil {
		return domain.Project{}, err
	}
	return u.projects.Create(ctx, normalized, token, editorID)
}

func (u *UseCase) Detail(ctx context.Context, access domain.ProjectAccess) (domain.ProjectDetail, error) {
	project, err := u.projects.Find(ctx, access.ProjectID)
	if err != nil {
		return domain.ProjectDetail{}, err
	}
	versions, err := u.versions.ListByProject(ctx, project.ID)
	if err != nil {
		return domain.ProjectDetail{}, fmt.Errorf("list versions of project %d: %w", project.ID, err)
	}
	latest := domain.LatestVersion(versions)
	return domain.ProjectDetail{
		Project:     project,
		Versions:    domain.CurrentVersions(versions, access.Actor),
		Latest:      latest,
		Status:      domain.DeriveProjectStatus(latest),
		Permissions: domain.NewProjectPermissions(access.Actor, latest),
	}, nil
}

func (u *UseCase) EditorAccess(ctx context.Context, editorID, projectID int64) (domain.ProjectAccess, error) {
	project, err := u.projects.Find(ctx, projectID)
	if err != nil {
		return domain.ProjectAccess{}, err
	}
	return domain.ProjectAccess{ProjectID: project.ID, Actor: domain.Actor{Kind: domain.ActorKindEditor, EditorID: editorID}}, nil
}

func (u *UseCase) ReviewAccess(ctx context.Context, token string) (domain.ProjectAccess, error) {
	if !domain.ValidReviewToken(token) {
		return domain.ProjectAccess{}, domain.ErrReviewLinkInvalid
	}
	project, err := u.projects.FindByReviewToken(ctx, token)
	if err != nil {
		return domain.ProjectAccess{}, err
	}
	return domain.ProjectAccess{ProjectID: project.ID, Actor: domain.Actor{Kind: domain.ActorKindReviewer}}, nil
}
