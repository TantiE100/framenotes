package verification_test

import (
	"context"
	"errors"
	"testing"

	"framenotes/api/internal/application/verification"
	"framenotes/api/internal/domain"
	"framenotes/api/internal/testsupport"
)

var errBroken = errors.New("broken")

type fixture struct {
	world        *testsupport.World
	useCase      *verification.UseCase
	project      domain.Project
	first        domain.Version
	second       domain.Version
	task         domain.Task
	verification domain.Verification
}

func newFixture() fixture {
	world := testsupport.NewWorld()
	useCase := verification.NewUseCase(verification.Dependencies{
		Transactor: world.Transactor, Versions: world.Versions, Comments: world.Comments, Tasks: world.Tasks,
		Verifications: world.Verifications, Transcripts: world.Transcripts, Media: world.Media,
		Processor: world.Processor, Verifier: world.Verifier, Queue: world.Queue,
	})
	project := world.Project("spot")
	first := world.ReadyVersion(project.ID, 1)
	comment := world.Comment(first.ID, 240, "Cambia la música")
	task := world.Task(project.ID, first.ID, "Cambiar la música", 8000, comment)
	world.Decided(first, domain.DecisionChangesRequested, domain.TasksStatusReady)
	second := world.ReadyVersion(project.ID, 2)
	pending, _ := world.Verifications.Create(context.Background(), task.ID, second.ID)
	world.Transcripts.Replace(context.Background(), first.ID, []domain.TranscriptSegment{
		{StartMs: 0, EndMs: 1000, Text: "muy lejos"}, {StartMs: 2000, EndMs: 6000, Text: "cerca de la tarea"},
	})
	world.Transcripts.Replace(context.Background(), second.ID, []domain.TranscriptSegment{{StartMs: 4000, EndMs: 9000, Text: "nuevo texto"}})
	return fixture{world: world, useCase: useCase, project: project, first: first, second: second, task: task, verification: pending}
}

func (f fixture) reviewer() domain.ProjectAccess { return testsupport.ReviewerAccess(f.project.ID) }
func (f fixture) editor() domain.ProjectAccess   { return testsupport.EditorAccess(f.project.ID) }

func (f fixture) current(t *testing.T) domain.Verification {
	t.Helper()
	found, err := f.world.Verifications.Find(context.Background(), f.verification.ID)
	if err != nil {
		t.Fatal(err)
	}
	return found
}

func TestVerifyComparesTheFramesAndTheSpeechOfBothVersions(t *testing.T) {
	f := newFixture()
	f.world.Verifier.Result = domain.VerificationResult{Verdict: domain.VerdictUnresolved, Explanation: "  La música sigue igual.  "}
	if err := f.useCase.Verify(context.Background(), f.verification.ID); err != nil {
		t.Fatal(err)
	}
	done := f.current(t)
	if done.Status != domain.VerificationStatusDone || done.Verdict != domain.VerdictUnresolved || done.Explanation != "La música sigue igual." || done.Confirmation != domain.ConfirmationNone {
		t.Fatalf("the AI proposes, the client confirms: %+v", done)
	}
	inputs := f.world.Verifier.Inputs()
	if len(inputs) != 1 {
		t.Fatalf("inputs: %+v", inputs)
	}
	input := inputs[0]
	if input.BeforeNumber != 1 || input.AfterNumber != 2 || input.Task.ID != f.task.ID || len(input.Comments) != 1 || input.Comments[0].Body != "Cambia la música" {
		t.Fatalf("input: %+v", input)
	}
	if string(input.BeforeImage) == "" || string(input.AfterImage) == "" || string(input.BeforeImage) == string(input.AfterImage) {
		t.Fatalf("each side has its own frame: %q %q", input.BeforeImage, input.AfterImage)
	}
	if len(input.BeforeSpeech) != 1 || input.BeforeSpeech[0].Text != "cerca de la tarea" || len(input.AfterSpeech) != 1 {
		t.Fatalf("only the speech within five seconds: %+v %+v", input.BeforeSpeech, input.AfterSpeech)
	}
	if !f.world.Media.Has(f.world.Media.FramePath(f.first.ID, 8000)) || !f.world.Media.Has(f.world.Media.FramePath(f.second.ID, 8000)) {
		t.Fatal("both frames are kept to show them side by side")
	}
}

func TestVerifyUsesTheLastVersionThatDidNotFailAsTheBefore(t *testing.T) {
	f := newFixture()
	f.world.Versions.Add(domain.Version{ProjectID: f.project.ID, Number: 2, Status: domain.VersionStatusFailed})
	third := f.world.ReadyVersion(f.project.ID, 3)
	pending, _ := f.world.Verifications.Create(context.Background(), f.task.ID, third.ID)
	if err := f.useCase.Verify(context.Background(), pending.ID); err != nil {
		t.Fatal(err)
	}
	inputs := f.world.Verifier.Inputs()
	if len(inputs) != 1 || inputs[0].BeforeNumber != 2 || inputs[0].AfterNumber != 3 {
		t.Fatalf("a carried task is compared with the version right before: %+v", inputs)
	}
}

func TestVerifyIsUnconfirmedWithoutCallingTheAIWhenTheTimeDoesNotExist(t *testing.T) {
	cases := map[string]func(f fixture){
		"the new version is shorter": func(f fixture) {
			f.world.Versions.MarkReady(context.Background(), f.second.ID, domain.VersionMedia{DurationMs: 4000, FrameRate: domain.FrameRate{Num: 30, Den: 1}, Width: 1, Height: 1}, nil)
		},
		"the previous version is shorter": func(f fixture) {
			f.world.Versions.MarkReady(context.Background(), f.first.ID, domain.VersionMedia{DurationMs: 4000, FrameRate: domain.FrameRate{Num: 30, Den: 1}, Width: 1, Height: 1}, nil)
		},
	}
	for name, arrange := range cases {
		t.Run(name, func(t *testing.T) {
			f := newFixture()
			arrange(f)
			if err := f.useCase.Verify(context.Background(), f.verification.ID); err != nil {
				t.Fatal(err)
			}
			done := f.current(t)
			if done.Status != domain.VerificationStatusDone || done.Verdict != domain.VerdictUnconfirmed || done.Explanation == "" || len(f.world.Verifier.Inputs()) != 0 {
				t.Fatalf("got %+v", done)
			}
		})
	}
}

func TestVerifyFailuresAreRecordedWithAReasonForRetrying(t *testing.T) {
	cases := []struct {
		name   string
		fail   func(f fixture)
		reason string
	}{
		{"the AI fails", func(f fixture) { f.world.Verifier.Fail("Verify", errBroken) }, domain.ErrVerificationFailed.Message},
		{"the answer breaks the rules", func(f fixture) {
			f.world.Verifier.Result = domain.VerificationResult{Verdict: "maybe", Explanation: "x"}
		}, domain.ErrVerificationFailed.Message},
		{"a frame cannot be extracted", func(f fixture) { f.world.Processor.Fail("Frame", errBroken) }, domain.ErrVerificationFrames.Message},
		{"a frame cannot be read", func(f fixture) { f.world.Media.Fail("Read", errBroken) }, domain.ErrVerificationFrames.Message},
		{"a frame cannot be checked", func(f fixture) { f.world.Media.Fail("Exists", errBroken) }, domain.ErrVerificationFrames.Message},
		{"a comment is missing", func(f fixture) { f.world.Comments.Fail("Find", errBroken) }, domain.ErrVerificationFrames.Message},
		{"the speech of the previous version is unavailable", func(f fixture) { f.world.Transcripts.Fail("ListByVersion", errBroken) }, domain.ErrVerificationFrames.Message},
		{"the task is missing", func(f fixture) { f.world.Tasks.Fail("Find", errBroken) }, domain.ErrVerificationFailed.Message},
		{"the versions cannot be listed", func(f fixture) { f.world.Versions.Fail("ListByProject", errBroken) }, domain.ErrVerificationFailed.Message},
		{"the new version is missing", func(f fixture) { f.world.Versions.Fail("Find", errBroken) }, domain.ErrVerificationFailed.Message},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := newFixture()
			c.fail(f)
			if err := f.useCase.Verify(context.Background(), f.verification.ID); err != nil {
				t.Fatalf("a failed verification is recorded, not raised: %v", err)
			}
			failed := f.current(t)
			if failed.Status != domain.VerificationStatusFailed || failed.Explanation != c.reason || failed.Verdict != domain.VerdictNone {
				t.Fatalf("got %+v", failed)
			}
		})
	}
}

func TestVerifyFailsWhenThereIsNoPreviousVersion(t *testing.T) {
	f := newFixture()
	pending, _ := f.world.Verifications.Create(context.Background(), f.task.ID, f.first.ID)
	if err := f.useCase.Verify(context.Background(), pending.ID); err != nil {
		t.Fatal(err)
	}
	failed, _ := f.world.Verifications.Find(context.Background(), pending.ID)
	if failed.Status != domain.VerificationStatusFailed {
		t.Fatalf("got %+v", failed)
	}
}

func TestVerifyLeavesItPendingWhenStoppedAndSkipsWhatIsNotPending(t *testing.T) {
	f := newFixture()
	f.world.Verifier.Fail("Verify", errBroken)
	cancelled, cancel := context.WithCancel(context.Background())
	cancel()
	if err := f.useCase.Verify(cancelled, f.verification.ID); !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v", err)
	}
	if f.current(t).Status != domain.VerificationStatusPending {
		t.Fatal("it resumes on the next start")
	}
	f.world.Verifier.Heal("Verify")
	if err := f.useCase.Verify(context.Background(), f.verification.ID); err != nil {
		t.Fatal(err)
	}
	if err := f.useCase.Verify(context.Background(), f.verification.ID); err != nil || len(f.world.Verifier.Inputs()) != 2 {
		t.Fatalf("a finished verification is not run again: %v %d", err, len(f.world.Verifier.Inputs()))
	}
	if err := f.useCase.Verify(context.Background(), 999); !errors.Is(err, domain.ErrVerificationNotFound) {
		t.Fatalf("missing: %v", err)
	}
}

func TestVerifyReportsStoreFailuresWhenRecording(t *testing.T) {
	f := newFixture()
	f.world.Verifications.Fail("Complete", errBroken)
	if err := f.useCase.Verify(context.Background(), f.verification.ID); !errors.Is(err, errBroken) {
		t.Fatalf("complete: %v", err)
	}
	f.world.Verifications.Heal("Complete")
	f.world.Verifier.Fail("Verify", errBroken)
	f.world.Verifications.Fail("MarkFailed", errBroken)
	if err := f.useCase.Verify(context.Background(), f.verification.ID); !errors.Is(err, errBroken) {
		t.Fatalf("mark failed: %v", err)
	}
}

func TestRetryRequeuesAFailedVerification(t *testing.T) {
	f := newFixture()
	f.world.Verifications.MarkFailed(context.Background(), f.verification.ID, "falló")
	for _, access := range []domain.ProjectAccess{f.reviewer(), f.editor()} {
		f.world.Verifications.MarkFailed(context.Background(), f.verification.ID, "falló")
		f.world.Queue.Clear()
		if err := f.useCase.Retry(context.Background(), access, 2, f.task.ID); err != nil {
			t.Fatal(err)
		}
		if got := f.current(t); got.Status != domain.VerificationStatusPending || got.Explanation != "" {
			t.Fatalf("got %+v", got)
		}
		jobs := f.world.Queue.Jobs()
		if len(jobs) != 1 || jobs[0] != (domain.Job{Kind: domain.JobKindVerifyTask, ID: f.verification.ID}) {
			t.Fatalf("jobs: %+v", jobs)
		}
	}
}

func TestRetryRefusals(t *testing.T) {
	cases := []struct {
		name    string
		arrange func(f fixture)
		number  int
		taskID  func(f fixture) int64
		want    error
	}{
		{"a verification that did not fail", func(f fixture) {}, 2, func(f fixture) int64 { return f.task.ID }, domain.ErrVerificationNotRetryable},
		{"a missing task", func(f fixture) {}, 2, func(f fixture) int64 { return 999 }, domain.ErrTaskNotFound},
		{"a task of another project", func(f fixture) {}, 2, func(f fixture) int64 { return f.world.Task(f.world.Project("otro").ID, 1, "x", 0).ID }, domain.ErrTaskNotFound},
		{"a version without that verification", func(f fixture) {}, 1, func(f fixture) int64 { return f.task.ID }, domain.ErrVerificationNotFound},
		{"a missing version", func(f fixture) {}, 7, func(f fixture) int64 { return f.task.ID }, domain.ErrVersionNotFound},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := newFixture()
			c.arrange(f)
			if err := f.useCase.Retry(context.Background(), f.reviewer(), c.number, c.taskID(f)); !errors.Is(err, c.want) {
				t.Fatalf("want %v, got %v", c.want, err)
			}
			if len(f.world.Queue.Jobs()) != 0 {
				t.Fatal("nothing is queued")
			}
		})
	}
	f := newFixture()
	f.world.Verifications.MarkFailed(context.Background(), f.verification.ID, "falló")
	f.world.Verifications.Fail("MarkPending", errBroken)
	if err := f.useCase.Retry(context.Background(), f.reviewer(), 2, f.task.ID); !errors.Is(err, errBroken) {
		t.Fatalf("store: %v", err)
	}
	f.world.Verifications.Heal("MarkPending")
	f.world.Verifications.Fail("FindForUpdate", errBroken)
	if err := f.useCase.Retry(context.Background(), f.reviewer(), 2, f.task.ID); !errors.Is(err, errBroken) {
		t.Fatalf("lock: %v", err)
	}
}

func TestFrameServesTheBeforeAndAfterOfAVerification(t *testing.T) {
	f := newFixture()
	if err := f.useCase.Verify(context.Background(), f.verification.ID); err != nil {
		t.Fatal(err)
	}
	for _, access := range []domain.ProjectAccess{f.reviewer(), f.editor()} {
		before, err := f.useCase.Frame(context.Background(), access, 2, f.task.ID, domain.FrameSideBefore)
		if err != nil || before != f.world.Media.FramePath(f.first.ID, 8000) {
			t.Fatalf("before: %q %v", before, err)
		}
		after, err := f.useCase.Frame(context.Background(), access, 2, f.task.ID, domain.FrameSideAfter)
		if err != nil || after != f.world.Media.FramePath(f.second.ID, 8000) {
			t.Fatalf("after: %q %v", after, err)
		}
	}
}

func TestFrameRefusals(t *testing.T) {
	f := newFixture()
	if _, err := f.useCase.Frame(context.Background(), f.reviewer(), 2, f.task.ID, domain.FrameSide("middle")); !errors.Is(err, domain.ErrFrameSideInvalid) {
		t.Fatalf("side: %v", err)
	}
	if _, err := f.useCase.Frame(context.Background(), f.reviewer(), 2, f.task.ID, domain.FrameSideAfter); !errors.Is(err, domain.ErrFrameMissing) {
		t.Fatalf("not extracted yet: %v", err)
	}
	if _, err := f.useCase.Frame(context.Background(), f.reviewer(), 1, f.task.ID, domain.FrameSideBefore); !errors.Is(err, domain.ErrVerificationNotFound) {
		t.Fatalf("no verification in v1: %v", err)
	}
	f.world.Verifications.Add(domain.Verification{TaskID: f.task.ID, VersionID: f.first.ID})
	if _, err := f.useCase.Frame(context.Background(), f.reviewer(), 1, f.task.ID, domain.FrameSideBefore); !errors.Is(err, domain.ErrFrameMissing) {
		t.Fatalf("the first version has nothing before it: %v", err)
	}
	if _, err := f.useCase.Frame(context.Background(), f.reviewer(), 9, f.task.ID, domain.FrameSideAfter); !errors.Is(err, domain.ErrVersionNotFound) {
		t.Fatalf("missing version: %v", err)
	}
	if _, err := f.useCase.Frame(context.Background(), f.reviewer(), 2, 999, domain.FrameSideAfter); !errors.Is(err, domain.ErrTaskNotFound) {
		t.Fatalf("missing task: %v", err)
	}
	f.world.Media.Fail("Exists", errBroken)
	if _, err := f.useCase.Frame(context.Background(), f.reviewer(), 2, f.task.ID, domain.FrameSideAfter); !errors.Is(err, errBroken) {
		t.Fatalf("exists: %v", err)
	}
}

func TestRecoverRequeuesPendingVerifications(t *testing.T) {
	f := newFixture()
	other, _ := f.world.Verifications.Create(context.Background(), f.world.Task(f.project.ID, f.first.ID, "otra", 0).ID, f.second.ID)
	f.world.Verifications.Complete(context.Background(), other.ID, domain.VerificationResult{Verdict: domain.VerdictResolved, Explanation: "x"})
	if err := f.useCase.Recover(context.Background()); err != nil {
		t.Fatal(err)
	}
	jobs := f.world.Queue.Jobs()
	if len(jobs) != 1 || jobs[0] != (domain.Job{Kind: domain.JobKindVerifyTask, ID: f.verification.ID}) {
		t.Fatalf("jobs: %+v", jobs)
	}
	f.world.Verifications.Fail("ListByStatus", errBroken)
	if err := f.useCase.Recover(context.Background()); !errors.Is(err, errBroken) {
		t.Fatalf("got %v", err)
	}
}
