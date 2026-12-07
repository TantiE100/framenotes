package comment_test

import (
	"context"
	"errors"
	"testing"

	"framenotes/api/internal/application/comment"
	"framenotes/api/internal/domain"
	"framenotes/api/internal/testsupport"
)

var errBroken = errors.New("broken")

type fixture struct {
	world   *testsupport.World
	useCase *comment.UseCase
	project domain.Project
	version domain.Version
}

func newFixture() fixture {
	world := testsupport.NewWorld()
	useCase := comment.NewUseCase(comment.Dependencies{Transactor: world.Transactor, Projects: world.Projects, Versions: world.Versions, Comments: world.Comments})
	project := world.Project("spot")
	return fixture{world: world, useCase: useCase, project: project, version: world.ReadyVersion(project.ID, 1)}
}

func (f fixture) reviewer() domain.ProjectAccess { return testsupport.ReviewerAccess(f.project.ID) }
func (f fixture) editor() domain.ProjectAccess   { return testsupport.EditorAccess(f.project.ID) }

func draft(frame int) domain.CommentDraft {
	return domain.CommentDraft{Frame: frame, Author: " Lucía Rojas ", Body: " El logo se ve chico ", Drawing: []domain.Stroke{{Tool: domain.DrawingToolRect, Points: []domain.Point{{X: 0.1, Y: 0.1}, {X: 0.5, Y: 0.5}}}}}
}

func TestCreateAnchorsTheCommentToItsFrame(t *testing.T) {
	f := newFixture()
	before := f.world.Projects.Touches(f.project.ID)
	created, err := f.useCase.Create(context.Background(), f.reviewer(), 1, draft(45))
	if err != nil {
		t.Fatal(err)
	}
	if created.Frame != 45 || created.Author != "Lucía Rojas" || created.Body != "El logo se ve chico" || created.VersionID != f.version.ID || len(created.Drawing) != 1 {
		t.Fatalf("got %+v", created)
	}
	if f.world.Projects.Touches(f.project.ID) != before+1 {
		t.Fatal("activity is updated")
	}
}

func TestCreateValidatesTheDraftAgainstTheVersion(t *testing.T) {
	cases := []struct {
		name  string
		draft domain.CommentDraft
		want  error
	}{
		{"last frame", domain.CommentDraft{Frame: 299, Author: "A", Body: "x"}, nil},
		{"frame past the end", domain.CommentDraft{Frame: 300, Author: "A", Body: "x"}, domain.ErrFrameOutOfRange},
		{"blank text", domain.CommentDraft{Frame: 1, Author: "A", Body: " ", Drawing: draft(1).Drawing}, domain.ErrCommentBodyRequired},
		{"blank author", domain.CommentDraft{Frame: 1, Author: " ", Body: "x"}, domain.ErrReviewerNameRequired},
		{"bad drawing", domain.CommentDraft{Frame: 1, Author: "A", Body: "x", Drawing: []domain.Stroke{{Tool: "brush"}}}, domain.ErrDrawingTool},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := newFixture()
			_, err := f.useCase.Create(context.Background(), f.reviewer(), 1, c.draft)
			if !errors.Is(err, c.want) {
				t.Fatalf("want %v, got %v", c.want, err)
			}
		})
	}
}

func TestOnlyAnOpenRoundOfTheLatestVersionAdmitsChanges(t *testing.T) {
	cases := []struct {
		name    string
		arrange func(f fixture) int
		want    error
	}{
		{"open round", func(f fixture) int { return 1 }, nil},
		{"round closed", func(f fixture) int {
			f.world.Decided(f.version, domain.DecisionChangesRequested, domain.TasksStatusReady)
			return 1
		}, domain.ErrRoundClosed},
		{"approved", func(f fixture) int {
			f.world.Decided(f.version, domain.DecisionApproved, domain.TasksStatusNone)
			return 1
		}, domain.ErrVersionApproved},
		{"old version", func(f fixture) int {
			f.world.Decided(f.version, domain.DecisionChangesRequested, domain.TasksStatusReady)
			f.world.ReadyVersion(f.project.ID, 2)
			return 1
		}, domain.ErrVersionNotLatest},
		{"processing", func(f fixture) int {
			f.world.Decided(f.version, domain.DecisionChangesRequested, domain.TasksStatusReady)
			f.world.Versions.Add(domain.Version{ProjectID: f.project.ID, Number: 2, Status: domain.VersionStatusProcessing})
			return 2
		}, domain.ErrVersionNotReady},
		{"missing", func(f fixture) int { return 7 }, domain.ErrVersionNotFound},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := newFixture()
			number := c.arrange(f)
			existing := f.world.Comment(f.version.ID, 5, "previo")
			_, createErr := f.useCase.Create(context.Background(), f.reviewer(), number, draft(10))
			_, updateErr := f.useCase.Update(context.Background(), f.reviewer(), number, existing.ID, domain.CommentEdit{Body: "nuevo"})
			deleteErr := f.useCase.Delete(context.Background(), f.reviewer(), number, existing.ID)
			for name, err := range map[string]error{"create": createErr, "update": updateErr} {
				if !errors.Is(err, c.want) {
					t.Fatalf("%s: want %v, got %v", name, c.want, err)
				}
			}
			if c.want != nil && !errors.Is(deleteErr, c.want) {
				t.Fatalf("delete: want %v, got %v", c.want, deleteErr)
			}
		})
	}
}

func TestTheEditorCannotWrite(t *testing.T) {
	f := newFixture()
	existing := f.world.Comment(f.version.ID, 5, "previo")
	if _, err := f.useCase.Create(context.Background(), f.editor(), 1, draft(1)); !errors.Is(err, domain.ErrActionForbidden) {
		t.Fatalf("create: %v", err)
	}
	if _, err := f.useCase.Update(context.Background(), f.editor(), 1, existing.ID, domain.CommentEdit{Body: "x"}); !errors.Is(err, domain.ErrActionForbidden) {
		t.Fatalf("update: %v", err)
	}
	if err := f.useCase.Delete(context.Background(), f.editor(), 1, existing.ID); !errors.Is(err, domain.ErrActionForbidden) {
		t.Fatalf("delete: %v", err)
	}
}

func TestUpdateChangesTextAndDrawing(t *testing.T) {
	f := newFixture()
	existing := f.world.Comment(f.version.ID, 5, "previo")
	updated, err := f.useCase.Update(context.Background(), f.reviewer(), 1, existing.ID, domain.CommentEdit{Body: "  Mejor así  ", Drawing: draft(1).Drawing})
	if err != nil || updated.Body != "Mejor así" || len(updated.Drawing) != 1 || updated.Frame != 5 {
		t.Fatalf("got %+v %v", updated, err)
	}
	if _, err := f.useCase.Update(context.Background(), f.reviewer(), 1, existing.ID, domain.CommentEdit{Body: " "}); !errors.Is(err, domain.ErrCommentBodyRequired) {
		t.Fatalf("blank: %v", err)
	}
}

func TestACommentOfAnotherVersionOrMissingIsNotFound(t *testing.T) {
	f := newFixture()
	f.world.Decided(f.version, domain.DecisionChangesRequested, domain.TasksStatusReady)
	second := f.world.ReadyVersion(f.project.ID, 2)
	old := f.world.Comment(f.version.ID, 5, "de la v1")
	if _, err := f.useCase.Update(context.Background(), f.reviewer(), 2, old.ID, domain.CommentEdit{Body: "x"}); !errors.Is(err, domain.ErrCommentNotFound) {
		t.Fatalf("update: %v", err)
	}
	if err := f.useCase.Delete(context.Background(), f.reviewer(), 2, old.ID); !errors.Is(err, domain.ErrCommentNotFound) {
		t.Fatalf("delete: %v", err)
	}
	if err := f.useCase.Delete(context.Background(), f.reviewer(), 2, 999); !errors.Is(err, domain.ErrCommentNotFound) {
		t.Fatalf("missing: %v", err)
	}
	if _, err := f.useCase.Update(context.Background(), f.reviewer(), 2, 999, domain.CommentEdit{Body: "x"}); !errors.Is(err, domain.ErrCommentNotFound) {
		t.Fatalf("missing: %v", err)
	}
	mine := f.world.Comment(second.ID, 5, "de la v2")
	if err := f.useCase.Delete(context.Background(), f.reviewer(), 2, mine.ID); err != nil {
		t.Fatalf("delete own: %v", err)
	}
	if _, err := f.world.Comments.Find(context.Background(), mine.ID); !errors.Is(err, domain.ErrCommentNotFound) {
		t.Fatal("the comment is gone")
	}
}

func TestListIsOrderedByFrameAndOpenToBothActors(t *testing.T) {
	f := newFixture()
	f.world.Comment(f.version.ID, 90, "tarde")
	f.world.Comment(f.version.ID, 10, "temprano")
	for _, access := range []domain.ProjectAccess{f.reviewer(), f.editor()} {
		listed, err := f.useCase.List(context.Background(), access, 1)
		if err != nil || len(listed) != 2 || listed[0].Body != "temprano" {
			t.Fatalf("got %+v %v", listed, err)
		}
	}
	if _, err := f.useCase.List(context.Background(), f.reviewer(), 5); !errors.Is(err, domain.ErrVersionNotFound) {
		t.Fatalf("missing: %v", err)
	}
	f.world.Versions.Add(domain.Version{ProjectID: f.project.ID, Number: 2, Status: domain.VersionStatusFailed})
	if _, err := f.useCase.List(context.Background(), f.reviewer(), 2); !errors.Is(err, domain.ErrVersionNotFound) {
		t.Fatalf("failed versions are hidden from the client: %v", err)
	}
}

func TestStoreFailuresAreReported(t *testing.T) {
	cases := []struct {
		name string
		fail func(w *testsupport.World)
	}{
		{"create", func(w *testsupport.World) { w.Comments.Fail("Create", errBroken) }},
		{"touch", func(w *testsupport.World) { w.Projects.Fail("Touch", errBroken) }},
		{"lock", func(w *testsupport.World) { w.Versions.Fail("FindForUpdate", errBroken) }},
		{"transaction", func(w *testsupport.World) { w.Transactor.Fail("InTx", errBroken) }},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := newFixture()
			c.fail(f.world)
			if _, err := f.useCase.Create(context.Background(), f.reviewer(), 1, draft(1)); !errors.Is(err, errBroken) {
				t.Fatalf("got %v", err)
			}
		})
	}
	f := newFixture()
	existing := f.world.Comment(f.version.ID, 5, "previo")
	f.world.Comments.Fail("Find", errBroken)
	if _, err := f.useCase.Update(context.Background(), f.reviewer(), 1, existing.ID, domain.CommentEdit{Body: "x"}); !errors.Is(err, errBroken) {
		t.Fatalf("update: %v", err)
	}
	if err := f.useCase.Delete(context.Background(), f.reviewer(), 1, existing.ID); !errors.Is(err, errBroken) {
		t.Fatalf("delete: %v", err)
	}
	f.world.Comments.Fail("ListByVersion", errBroken)
	if _, err := f.useCase.List(context.Background(), f.reviewer(), 1); !errors.Is(err, errBroken) {
		t.Fatalf("list: %v", err)
	}
}
