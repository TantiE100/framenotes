package project_test

import (
	"bytes"
	"context"
	"errors"
	"testing"

	"framenotes/api/internal/application/project"
	"framenotes/api/internal/domain"
	"framenotes/api/internal/testsupport"
)

var errDatabase = errors.New("database unavailable")

func newFixture() (*testsupport.World, *project.UseCase) {
	world := testsupport.NewWorld()
	return world, project.NewUseCase(world.Projects, world.Versions, bytes.NewReader(bytes.Repeat([]byte{9, 200, 31}, 100)))
}

func TestCreateNormalizesAndAddsAReviewLink(t *testing.T) {
	_, useCase := newFixture()
	created, err := useCase.Create(context.Background(), 7, domain.ProjectDraft{Name: "  Spot Verano ", Client: " Andina Films "})
	if err != nil || created.Name != "Spot Verano" || created.Client != "Andina Films" || created.CreatedBy != 7 || !domain.ValidReviewToken(created.ReviewToken) {
		t.Fatalf("got %+v %v", created, err)
	}
}

func TestCreateRejectsInvalidDraftsAndRandomFailures(t *testing.T) {
	world, useCase := newFixture()
	if _, err := useCase.Create(context.Background(), 1, domain.ProjectDraft{Name: " ", Client: "x"}); !errors.Is(err, domain.ErrProjectNameRequired) {
		t.Fatalf("name: %v", err)
	}
	if _, err := useCase.Create(context.Background(), 1, domain.ProjectDraft{Name: "x", Client: ""}); !errors.Is(err, domain.ErrProjectClientRequired) {
		t.Fatalf("client: %v", err)
	}
	broken := project.NewUseCase(world.Projects, world.Versions, bytes.NewReader([]byte{1}))
	if _, err := broken.Create(context.Background(), 1, domain.ProjectDraft{Name: "x", Client: "y"}); err == nil {
		t.Fatal("random ran out")
	}
	world.Projects.Fail("Create", errDatabase)
	if _, err := useCase.Create(context.Background(), 1, domain.ProjectDraft{Name: "x", Client: "y"}); !errors.Is(err, errDatabase) {
		t.Fatalf("store: %v", err)
	}
}

func TestListShowsTheStatusOfEachProjectByLastActivity(t *testing.T) {
	world, useCase := newFixture()
	empty := world.Project("vacio")
	review := world.Project("revision")
	approved := world.Project("aprobado")
	processing := world.Project("procesando")
	world.ReadyVersion(review.ID, 1)
	world.Decided(world.ReadyVersion(approved.ID, 1), domain.DecisionApproved, domain.TasksStatusNone)
	world.Versions.Add(domain.Version{ProjectID: processing.ID, Number: 1, Status: domain.VersionStatusProcessing})
	world.Versions.Add(domain.Version{ProjectID: empty.ID, Number: 1, Status: domain.VersionStatusFailed})

	summaries, err := useCase.List(context.Background())
	if err != nil || len(summaries) != 4 {
		t.Fatalf("got %+v %v", summaries, err)
	}
	statuses := map[string]domain.ProjectStatus{}
	for _, summary := range summaries {
		statuses[summary.Project.Name] = summary.Status
	}
	want := map[string]domain.ProjectStatus{
		"vacio": domain.ProjectStatusNoVersions, "revision": domain.ProjectStatusInReview,
		"aprobado": domain.ProjectStatusApproved, "procesando": domain.ProjectStatusProcessing,
	}
	for name, status := range want {
		if statuses[name] != status {
			t.Fatalf("%s: got %s, want %s", name, statuses[name], status)
		}
	}
	if summaries[0].Project.Name != "procesando" {
		t.Fatalf("the latest created is first: %s", summaries[0].Project.Name)
	}
}

func TestListWithoutProjectsIsEmpty(t *testing.T) {
	_, useCase := newFixture()
	summaries, err := useCase.List(context.Background())
	if err != nil || len(summaries) != 0 {
		t.Fatalf("got %+v %v", summaries, err)
	}
}

func TestListReportsStoreFailures(t *testing.T) {
	world, useCase := newFixture()
	world.Project("a")
	world.Versions.Fail("ListByProjects", errDatabase)
	if _, err := useCase.List(context.Background()); !errors.Is(err, errDatabase) {
		t.Fatalf("versions: %v", err)
	}
	world.Projects.Fail("List", errDatabase)
	if _, err := useCase.List(context.Background()); !errors.Is(err, errDatabase) {
		t.Fatalf("projects: %v", err)
	}
}

func TestDetailDependsOnTheActor(t *testing.T) {
	world, useCase := newFixture()
	p := world.Project("spot")
	world.ReadyVersion(p.ID, 1)
	world.Versions.Add(domain.Version{ProjectID: p.ID, Number: 2, Status: domain.VersionStatusFailed, Failure: "dañado"})

	asEditor, err := useCase.Detail(context.Background(), testsupport.EditorAccess(p.ID))
	if err != nil || len(asEditor.Versions) != 2 || asEditor.Latest == nil || asEditor.Latest.Number != 1 || asEditor.Status != domain.ProjectStatusInReview || asEditor.Permissions.Upload {
		t.Fatalf("editor: %+v %v", asEditor, err)
	}
	asReviewer, err := useCase.Detail(context.Background(), testsupport.ReviewerAccess(p.ID))
	if err != nil || len(asReviewer.Versions) != 1 || asReviewer.Permissions.Upload {
		t.Fatalf("reviewer never sees a failed version: %+v %v", asReviewer, err)
	}
}

func TestDetailAllowsUploadingWhenTheClientAskedForChanges(t *testing.T) {
	world, useCase := newFixture()
	p := world.Project("spot")
	world.Decided(world.ReadyVersion(p.ID, 1), domain.DecisionChangesRequested, domain.TasksStatusReady)
	detail, err := useCase.Detail(context.Background(), testsupport.EditorAccess(p.ID))
	if err != nil || !detail.Permissions.Upload || detail.Status != domain.ProjectStatusChangesRequested {
		t.Fatalf("got %+v %v", detail, err)
	}
}

func TestDetailFailures(t *testing.T) {
	world, useCase := newFixture()
	if _, err := useCase.Detail(context.Background(), testsupport.EditorAccess(99)); !errors.Is(err, domain.ErrProjectNotFound) {
		t.Fatalf("missing: %v", err)
	}
	p := world.Project("spot")
	world.Versions.Fail("ListByProject", errDatabase)
	if _, err := useCase.Detail(context.Background(), testsupport.EditorAccess(p.ID)); !errors.Is(err, errDatabase) {
		t.Fatalf("versions: %v", err)
	}
}

func TestEditorAccessNeedsAnExistingProject(t *testing.T) {
	world, useCase := newFixture()
	p := world.Project("spot")
	access, err := useCase.EditorAccess(context.Background(), 5, p.ID)
	if err != nil || access.ProjectID != p.ID || !access.Actor.IsEditor() || access.Actor.EditorID != 5 {
		t.Fatalf("got %+v %v", access, err)
	}
	if _, err := useCase.EditorAccess(context.Background(), 5, 99); !errors.Is(err, domain.ErrProjectNotFound) {
		t.Fatalf("missing: %v", err)
	}
}

func TestReviewAccessResolvesOnlyAValidTokenOfAnExistingProject(t *testing.T) {
	world, useCase := newFixture()
	created, err := useCase.Create(context.Background(), 1, domain.ProjectDraft{Name: "Spot", Client: "Andina Films"})
	if err != nil {
		t.Fatal(err)
	}
	access, err := useCase.ReviewAccess(context.Background(), created.ReviewToken)
	if err != nil || access.ProjectID != created.ID || !access.Actor.IsReviewer() {
		t.Fatalf("got %+v %v", access, err)
	}
	if _, err := useCase.ReviewAccess(context.Background(), "not-a-token"); !errors.Is(err, domain.ErrReviewLinkInvalid) {
		t.Fatalf("malformed: %v", err)
	}
	unknown, _ := domain.NewReviewToken(bytes.NewReader(bytes.Repeat([]byte{1}, 32)))
	if _, err := useCase.ReviewAccess(context.Background(), unknown); !errors.Is(err, domain.ErrReviewLinkInvalid) {
		t.Fatalf("unknown: %v", err)
	}
	world.Projects.Fail("FindByReviewToken", errDatabase)
	if _, err := useCase.ReviewAccess(context.Background(), created.ReviewToken); !errors.Is(err, errDatabase) {
		t.Fatalf("store: %v", err)
	}
}
