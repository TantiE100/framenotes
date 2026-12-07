package assistant_test

import (
	"context"
	"errors"
	"testing"

	"framenotes/api/internal/application/assistant"
	"framenotes/api/internal/domain"
	"framenotes/api/internal/testsupport"
)

var errBroken = errors.New("broken")

type fixture struct {
	world   *testsupport.World
	useCase *assistant.UseCase
	project domain.Project
}

func newFixture() fixture {
	world := testsupport.NewWorld()
	useCase := assistant.NewUseCase(assistant.Dependencies{
		Projects: world.Projects, Versions: world.Versions, Comments: world.Comments, Tasks: world.Tasks,
		Verifications: world.Verifications, Transcripts: world.Transcripts, Assistant: world.Assistant,
	})
	project := world.Project("spot")
	first := world.ReadyVersion(project.ID, 1)
	comment := world.Comment(first.ID, 30, "Cambia la música")
	task := world.Task(project.ID, first.ID, "Cambiar la música", 1000, comment)
	world.Transcripts.Replace(context.Background(), first.ID, []domain.TranscriptSegment{{StartMs: 0, EndMs: 1000, Text: "hola"}})
	world.Decided(first, domain.DecisionChangesRequested, domain.TasksStatusReady)
	second := world.ReadyVersion(project.ID, 2)
	world.Verifications.Add(domain.Verification{TaskID: task.ID, VersionID: second.ID, Status: domain.VerificationStatusDone, Verdict: domain.VerdictResolved})
	world.Versions.Add(domain.Version{ProjectID: project.ID, Number: 3, Status: domain.VersionStatusFailed})
	return fixture{world: world, useCase: useCase, project: project}
}

var question = []domain.ChatMessage{{Role: domain.ChatRoleUser, Content: "¿Qué falta para aprobar?"}}

func TestAskStreamsTheAnswerFromTheWholeProject(t *testing.T) {
	f := newFixture()
	var received []string
	err := f.useCase.Ask(context.Background(), testsupport.ReviewerAccess(f.project.ID), question, func(delta string) error {
		received = append(received, delta)
		return nil
	})
	if err != nil || len(received) != 3 || received[0] != "El proyecto " {
		t.Fatalf("got %v %v", received, err)
	}
	digests := f.world.Assistant.Digests()
	if len(digests) != 1 {
		t.Fatalf("digests: %+v", digests)
	}
	digest := digests[0]
	if digest.Project.ID != f.project.ID || digest.Status != domain.ProjectStatusInReview || len(digest.Versions) != 2 || len(digest.Tasks) != 1 {
		t.Fatalf("digest: %+v", digest)
	}
	if len(digest.Versions[0].Comments) != 1 || len(digest.Versions[0].Transcript) != 1 || digest.Versions[0].Version.Number != 1 {
		t.Fatalf("every version carries its comments and speech: %+v", digest.Versions[0])
	}
	if digest.Tasks[0].Verification == nil || digest.Tasks[0].Verification.Verdict != domain.VerdictResolved {
		t.Fatalf("tasks carry their latest verdict: %+v", digest.Tasks[0])
	}
	if conversations := f.world.Assistant.Conversations(); len(conversations) != 1 || conversations[0][0].Content != question[0].Content {
		t.Fatalf("the conversation reaches the model: %+v", conversations)
	}
}

func TestTheDigestHidesFailedVersionsForEveryActor(t *testing.T) {
	f := newFixture()
	for _, access := range []domain.ProjectAccess{testsupport.EditorAccess(f.project.ID), testsupport.ReviewerAccess(f.project.ID)} {
		if err := f.useCase.Ask(context.Background(), access, question, func(string) error { return nil }); err != nil {
			t.Fatal(err)
		}
	}
	for _, digest := range f.world.Assistant.Digests() {
		for _, version := range digest.Versions {
			if version.Version.Status == domain.VersionStatusFailed {
				t.Fatal("a failed version says nothing about the project")
			}
		}
	}
}

func TestAskOnlyKnowsItsOwnProject(t *testing.T) {
	f := newFixture()
	other := f.world.Project("otro")
	f.world.ReadyVersion(other.ID, 1)
	if err := f.useCase.Ask(context.Background(), testsupport.ReviewerAccess(other.ID), question, func(string) error { return nil }); err != nil {
		t.Fatal(err)
	}
	digest := f.world.Assistant.Digests()[0]
	if digest.Project.ID != other.ID || len(digest.Versions) != 1 || len(digest.Tasks) != 0 {
		t.Fatalf("nothing from other projects leaks: %+v", digest)
	}
}

func TestAskTurnsModelFailuresIntoAUserFacingError(t *testing.T) {
	f := newFixture()
	f.world.Assistant.Fail("Answer", errBroken)
	err := f.useCase.Ask(context.Background(), testsupport.ReviewerAccess(f.project.ID), question, func(string) error { return nil })
	if !errors.Is(err, domain.ErrAssistantFailed) {
		t.Fatalf("got %v", err)
	}
	f.world.Assistant.Heal("Answer")
	f.world.Assistant.FailAfter = 1
	var received int
	err = f.useCase.Ask(context.Background(), testsupport.ReviewerAccess(f.project.ID), question, func(string) error { received++; return nil })
	if !errors.Is(err, domain.ErrAssistantFailed) || received != 1 {
		t.Fatalf("a failure in the middle of the answer: %v after %d deltas", err, received)
	}
}

func TestAskReportsAClientThatWentAwayAndAStop(t *testing.T) {
	f := newFixture()
	gone := errors.New("client closed the connection")
	err := f.useCase.Ask(context.Background(), testsupport.ReviewerAccess(f.project.ID), question, func(string) error { return gone })
	if !errors.Is(err, gone) {
		t.Fatalf("got %v", err)
	}
	cancelled, cancel := context.WithCancel(context.Background())
	cancel()
	f.world.Assistant.Fail("Answer", errBroken)
	if err := f.useCase.Ask(cancelled, testsupport.ReviewerAccess(f.project.ID), question, func(string) error { return nil }); !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v", err)
	}
}

func TestAskReportsStoreFailures(t *testing.T) {
	cases := []struct {
		name string
		fail func(w *testsupport.World)
	}{
		{"project", func(w *testsupport.World) { w.Projects.Fail("Find", errBroken) }},
		{"versions", func(w *testsupport.World) { w.Versions.Fail("ListByProject", errBroken) }},
		{"comments", func(w *testsupport.World) { w.Comments.Fail("ListByVersion", errBroken) }},
		{"transcripts", func(w *testsupport.World) { w.Transcripts.Fail("ListByVersion", errBroken) }},
		{"tasks", func(w *testsupport.World) { w.Tasks.Fail("ListByProject", errBroken) }},
		{"verifications", func(w *testsupport.World) { w.Verifications.Fail("ListByProject", errBroken) }},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := newFixture()
			c.fail(f.world)
			err := f.useCase.Ask(context.Background(), testsupport.ReviewerAccess(f.project.ID), question, func(string) error { return nil })
			if !errors.Is(err, errBroken) || len(f.world.Assistant.Digests()) != 0 {
				t.Fatalf("got %v", err)
			}
		})
	}
}
