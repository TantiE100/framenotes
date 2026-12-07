package lookup

import (
	"context"
	"fmt"

	"framenotes/api/internal/domain"
	"framenotes/api/internal/domain/ports"
)

type Located struct {
	Version  domain.Version
	Latest   *domain.Version
	IsLatest bool
	All      []domain.Version
}

func Version(ctx context.Context, versions ports.VersionRepository, access domain.ProjectAccess, number int) (Located, error) {
	version, err := versions.FindByNumber(ctx, access.ProjectID, number)
	if err != nil {
		return Located{}, err
	}
	if version.Status == domain.VersionStatusFailed && !access.Actor.IsEditor() {
		return Located{}, domain.ErrVersionNotFound
	}
	all, err := versions.ListByProject(ctx, access.ProjectID)
	if err != nil {
		return Located{}, fmt.Errorf("list versions of project %d: %w", access.ProjectID, err)
	}
	latest := domain.LatestVersion(all)
	return Located{Version: version, Latest: latest, IsLatest: latest != nil && latest.ID == version.ID, All: all}, nil
}
