package lookup_test

import (
	"context"
	"errors"
	"testing"

	"framenotes/api/internal/application/lookup"
	"framenotes/api/internal/domain"
	"framenotes/api/internal/testsupport"
)

func TestVersionLocatesByNumberAndSaysIfItIsTheLatest(t *testing.T) {
	world := testsupport.NewWorld()
	project := world.Project("spot")
	world.ReadyVersion(project.ID, 1)
	world.ReadyVersion(project.ID, 2)
	world.Versions.Add(domain.Version{ProjectID: project.ID, Number: 3, Status: domain.VersionStatusFailed})

	old, err := lookup.Version(context.Background(), world.Versions, testsupport.ReviewerAccess(project.ID), 1)
	if err != nil || old.IsLatest || old.Latest == nil || old.Latest.Number != 2 || len(old.All) != 3 {
		t.Fatalf("old: %+v %v", old, err)
	}
	latest, err := lookup.Version(context.Background(), world.Versions, testsupport.ReviewerAccess(project.ID), 2)
	if err != nil || !latest.IsLatest {
		t.Fatalf("latest: %+v %v", latest, err)
	}
}

func TestVersionHidesFailedVersionsFromReviewersOnly(t *testing.T) {
	world := testsupport.NewWorld()
	project := world.Project("spot")
	world.Versions.Add(domain.Version{ProjectID: project.ID, Number: 1, Status: domain.VersionStatusFailed, Failure: "dañado"})
	if _, err := lookup.Version(context.Background(), world.Versions, testsupport.ReviewerAccess(project.ID), 1); !errors.Is(err, domain.ErrVersionNotFound) {
		t.Fatalf("reviewer: %v", err)
	}
	found, err := lookup.Version(context.Background(), world.Versions, testsupport.EditorAccess(project.ID), 1)
	if err != nil || found.IsLatest || found.Latest != nil || found.Version.Failure != "dañado" {
		t.Fatalf("editor: %+v %v", found, err)
	}
}

func TestVersionReportsMissingVersionsAndStoreFailures(t *testing.T) {
	world := testsupport.NewWorld()
	project := world.Project("spot")
	world.ReadyVersion(project.ID, 1)
	if _, err := lookup.Version(context.Background(), world.Versions, testsupport.EditorAccess(project.ID), 4); !errors.Is(err, domain.ErrVersionNotFound) {
		t.Fatalf("missing: %v", err)
	}
	broken := errors.New("broken")
	world.Versions.Fail("ListByProject", broken)
	if _, err := lookup.Version(context.Background(), world.Versions, testsupport.EditorAccess(project.ID), 1); !errors.Is(err, broken) {
		t.Fatalf("list: %v", err)
	}
}
