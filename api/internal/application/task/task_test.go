package task_test

import (
	"context"
	"errors"
	"testing"

	"framenotes/api/internal/application/task"
	"framenotes/api/internal/domain"
	"framenotes/api/internal/testsupport"
)

var errBroken = errors.New("broken")

type fixture struct {
	world   *testsupport.World
	useCase *task.UseCase
	project domain.Project
	first   domain.Version
}

func newFixture() fixture {
	world := testsupport.NewWorld()
	useCase := task.NewUseCase(task.Dependencies{
		Transactor: world.Transactor, Projects: world.Projects, Versions: world.Versions, Comments: world.Comments,
		Tasks: world.Tasks, Verifications: world.Verifications, Media: world.Media, Processor: world.Processor,
		Writer: world.Writer, Queue: world.Queue,
	})
	project := world.Project("spot")
	return fixture{world: world, useCase: useCase, project: project, first: world.ReadyVersion(project.ID, 1)}
}

func (f fixture) reviewer() domain.ProjectAccess { return testsupport.ReviewerAccess(f.project.ID) }
func (f fixture) editor() domain.ProjectAccess   { return testsupport.EditorAccess(f.project.ID) }

func (f fixture) requestChanges(version domain.Version) domain.Version {
	return f.world.Decided(version, domain.DecisionChangesRequested, domain.TasksStatusGenerating)
}

func (f fixture) taskStatus(t *testing.T, versionID int64) domain.TasksStatus {
	t.Helper()
	version, err := f.world.Versions.Find(context.Background(), versionID)
	if err != nil {
		t.Fatal(err)
	}
	return version.TasksStatus
}

func TestGenerateTurnsEveryCommentIntoATask(t *testing.T) {
	f := newFixture()
	late := f.world.Comment(f.first.ID, 150, "Sube el volumen")
	early := f.world.Comment(f.first.ID, 30, "El logo se ve chico")
	f.requestChanges(f.first)
	before := f.world.Projects.Touches(f.project.ID)

	if err := f.useCase.Generate(context.Background(), f.first.ID); err != nil {
		t.Fatal(err)
	}
	tasks, _ := f.world.Tasks.ListByProject(context.Background(), f.project.ID)
	if len(tasks) != 2 || tasks[0].AtMs != 1000 || tasks[0].CommentIDs[0] != early.ID || tasks[1].AtMs != 5000 || tasks[1].CommentIDs[0] != late.ID {
		t.Fatalf("tasks: %+v", tasks)
	}
	if f.taskStatus(t, f.first.ID) != domain.TasksStatusReady || f.world.Projects.Touches(f.project.ID) != before+1 {
		t.Fatal("the round is ready and the activity updated")
	}
	inputs := f.world.Writer.Inputs()
	if len(inputs) != 1 || inputs[0].VersionNumber != 1 || inputs[0].Project.ID != f.project.ID || len(inputs[0].Comments) != 2 {
		t.Fatalf("input: %+v", inputs)
	}
	for _, frame := range inputs[0].Comments {
		if len(frame.Image) == 0 || frame.AtMs != frame.Comment.AtMs(f.first.Media.FrameRate) {
			t.Fatalf("every comment carries its own frame: %+v", frame)
		}
		if !f.world.Media.Has(f.world.Media.FramePath(f.first.ID, frame.AtMs)) {
			t.Fatal("the frame is stored where the store says")
		}
	}
}

func TestGenerateGroupsSplitsAndSeparatesCommentsWithoutChange(t *testing.T) {
	f := newFixture()
	a := f.world.Comment(f.first.ID, 60, "Cambia la música")
	b := f.world.Comment(f.first.ID, 30, "Pon otra música")
	c := f.world.Comment(f.first.ID, 90, "Me gusta el final, pero baja el logo y alarga la escena")
	praise := f.world.Comment(f.first.ID, 120, "¡Excelente toma!")
	f.requestChanges(f.first)
	f.world.Writer.Script = func(input domain.TaskInput) (domain.TaskProposal, error) {
		return domain.TaskProposal{
			Tasks: []domain.ProposedTask{
				{Title: "Cambiar la música", CommentIDs: []int64{a.ID, b.ID}},
				{Title: "Bajar el logo", CommentIDs: []int64{c.ID}},
				{Title: "Alargar la escena", CommentIDs: []int64{c.ID}},
			},
			NoChange: []int64{praise.ID},
		}, nil
	}
	if err := f.useCase.Generate(context.Background(), f.first.ID); err != nil {
		t.Fatal(err)
	}
	tasks, _ := f.world.Tasks.ListByProject(context.Background(), f.project.ID)
	if len(tasks) != 3 {
		t.Fatalf("tasks: %+v", tasks)
	}
	if tasks[0].Title != "Cambiar la música" || tasks[0].AtMs != 1000 || len(tasks[0].CommentIDs) != 2 {
		t.Fatalf("a grouped task is anchored to its earliest comment: %+v", tasks[0])
	}
	if tasks[1].CommentIDs[0] != c.ID || tasks[2].CommentIDs[0] != c.ID {
		t.Fatalf("a comment with two requests feeds two tasks: %+v", tasks)
	}
	marked, _ := f.world.Comments.Find(context.Background(), praise.ID)
	untouched, _ := f.world.Comments.Find(context.Background(), a.ID)
	if !marked.NoChange || untouched.NoChange {
		t.Fatal("only the praise is marked without change")
	}
}

func TestGenerateWithoutCommentsNeedsNoAI(t *testing.T) {
	f := newFixture()
	f.requestChanges(f.first)
	f.world.Writer.Fail("Propose", errBroken)
	if err := f.useCase.Generate(context.Background(), f.first.ID); err != nil {
		t.Fatal(err)
	}
	if f.taskStatus(t, f.first.ID) != domain.TasksStatusReady || len(f.world.Writer.Inputs()) != 0 {
		t.Fatal("open tasks alone can request changes: the round is ready without calling the AI")
	}
}

func TestGenerateFailuresLeaveTheRoundFailedAndRetryable(t *testing.T) {
	cases := []struct {
		name string
		fail func(f fixture)
	}{
		{"the AI fails", func(f fixture) { f.world.Writer.Fail("Propose", errBroken) }},
		{"the proposal breaks the rules", func(f fixture) {
			f.world.Writer.Script = func(domain.TaskInput) (domain.TaskProposal, error) { return domain.TaskProposal{}, nil }
		}},
		{"a title is too long", func(f fixture) {
			f.world.Writer.Script = func(input domain.TaskInput) (domain.TaskProposal, error) {
				return domain.TaskProposal{Tasks: []domain.ProposedTask{{Title: string(make([]byte, 200)), CommentIDs: []int64{input.Comments[0].Comment.ID}}}}, nil
			}
		}},
		{"the frame cannot be extracted", func(f fixture) { f.world.Processor.Fail("Frame", errBroken) }},
		{"the frame cannot be read", func(f fixture) { f.world.Media.Fail("Read", errBroken) }},
		{"the store cannot say if the frame exists", func(f fixture) { f.world.Media.Fail("Exists", errBroken) }},
		{"the project cannot be read", func(f fixture) { f.world.Projects.Fail("Find", errBroken) }},
		{"the comments cannot be read", func(f fixture) { f.world.Comments.Fail("ListByVersion", errBroken) }},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := newFixture()
			f.world.Comment(f.first.ID, 30, "El logo se ve chico")
			f.requestChanges(f.first)
			c.fail(f)
			if err := f.useCase.Generate(context.Background(), f.first.ID); err != nil {
				t.Fatalf("a failed generation is recorded, not raised: %v", err)
			}
			if f.taskStatus(t, f.first.ID) != domain.TasksStatusFailed {
				t.Fatalf("status %q", f.taskStatus(t, f.first.ID))
			}
			if tasks, _ := f.world.Tasks.ListByProject(context.Background(), f.project.ID); len(tasks) != 0 {
				t.Fatalf("nothing is stored: %+v", tasks)
			}
		})
	}
}

func TestGenerateLeavesTheRoundGeneratingWhenStopped(t *testing.T) {
	f := newFixture()
	f.world.Comment(f.first.ID, 30, "x")
	f.requestChanges(f.first)
	f.world.Writer.Fail("Propose", errBroken)
	cancelled, cancel := context.WithCancel(context.Background())
	cancel()
	if err := f.useCase.Generate(cancelled, f.first.ID); !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v", err)
	}
	if f.taskStatus(t, f.first.ID) != domain.TasksStatusGenerating {
		t.Fatal("it resumes on the next start")
	}
}

func TestGenerateReusesFramesAndSkipsRoundsThatAreNotGenerating(t *testing.T) {
	f := newFixture()
	comment := f.world.Comment(f.first.ID, 30, "x")
	f.requestChanges(f.first)
	f.world.Media.Put(f.world.Media.FramePath(f.first.ID, comment.AtMs(f.first.Media.FrameRate)), []byte("cached"))
	f.world.Processor.Fail("Frame", errBroken)
	if err := f.useCase.Generate(context.Background(), f.first.ID); err != nil || f.taskStatus(t, f.first.ID) != domain.TasksStatusReady {
		t.Fatalf("a stored frame is not extracted again: %v", err)
	}
	if err := f.useCase.Generate(context.Background(), f.first.ID); err != nil {
		t.Fatalf("a ready round is left alone: %v", err)
	}
	if tasks, _ := f.world.Tasks.ListByProject(context.Background(), f.project.ID); len(tasks) != 1 {
		t.Fatalf("no duplicate tasks: %+v", tasks)
	}
	if err := f.useCase.Generate(context.Background(), 999); !errors.Is(err, domain.ErrVersionNotFound) {
		t.Fatalf("missing: %v", err)
	}
}

func TestGenerateReportsTechnicalFailuresOfTheStore(t *testing.T) {
	cases := []struct {
		name string
		fail func(w *testsupport.World)
	}{
		{"creating a task", func(w *testsupport.World) { w.Tasks.Fail("Create", errBroken) }},
		{"marking no change", func(w *testsupport.World) { w.Comments.Fail("MarkNoChange", errBroken) }},
		{"touching the project", func(w *testsupport.World) { w.Projects.Fail("Touch", errBroken) }},
		{"finding the version", func(w *testsupport.World) { w.Versions.Fail("Find", errBroken) }},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := newFixture()
			comment := f.world.Comment(f.first.ID, 30, "x")
			praise := f.world.Comment(f.first.ID, 60, "bien")
			f.requestChanges(f.first)
			f.world.Writer.Script = func(domain.TaskInput) (domain.TaskProposal, error) {
				return domain.TaskProposal{Tasks: []domain.ProposedTask{{Title: "A", CommentIDs: []int64{comment.ID}}}, NoChange: []int64{praise.ID}}, nil
			}
			c.fail(f.world)
			if err := f.useCase.Generate(context.Background(), f.first.ID); !errors.Is(err, errBroken) {
				t.Fatalf("got %v", err)
			}
		})
	}
}

func TestBoardShowsTheTasksOfAVersionWithTheirVerification(t *testing.T) {
	f := newFixture()
	comment := f.world.Comment(f.first.ID, 30, "El logo se ve chico")
	praise := f.world.Comment(f.first.ID, 60, "Bien")
	f.world.Comments.MarkNoChange(context.Background(), []int64{praise.ID})
	original := f.world.Task(f.project.ID, f.first.ID, "Subir el logo", 1000, comment)
	f.world.Decided(f.first, domain.DecisionChangesRequested, domain.TasksStatusReady)
	second := f.world.ReadyVersion(f.project.ID, 2)
	f.world.Verifications.Add(domain.Verification{TaskID: original.ID, VersionID: second.ID, Status: domain.VerificationStatusDone, Verdict: domain.VerdictUnresolved})

	board, err := f.useCase.Board(context.Background(), f.reviewer(), 2)
	if err != nil || len(board.Tasks) != 1 || board.Tasks[0].Verification == nil || board.Tasks[0].Verification.Verdict != domain.VerdictUnresolved || board.Tasks[0].Status != domain.TaskStatusOpen {
		t.Fatalf("v2: %+v %v", board, err)
	}
	if board.TasksStatus != domain.TasksStatusNone || len(board.NoChangeComments) != 0 {
		t.Fatalf("v2 has no round of its own yet: %+v", board)
	}
	firstBoard, err := f.useCase.Board(context.Background(), f.editor(), 1)
	if err != nil || firstBoard.TasksStatus != domain.TasksStatusReady || len(firstBoard.NoChangeComments) != 1 || firstBoard.NoChangeComments[0] != praise.ID || len(firstBoard.Tasks) != 1 {
		t.Fatalf("v1: %+v %v", firstBoard, err)
	}
}

func TestBoardFailures(t *testing.T) {
	f := newFixture()
	f.world.Versions.Add(domain.Version{ProjectID: f.project.ID, Number: 2, Status: domain.VersionStatusFailed})
	if _, err := f.useCase.Board(context.Background(), f.reviewer(), 2); !errors.Is(err, domain.ErrVersionNotFound) {
		t.Fatalf("hidden: %v", err)
	}
	if _, err := f.useCase.Board(context.Background(), f.reviewer(), 5); !errors.Is(err, domain.ErrVersionNotFound) {
		t.Fatalf("missing: %v", err)
	}
	for name, failing := range map[string]interface {
		Fail(string, error)
		Heal(string)
	}{"tasks": f.world.Tasks, "verifications": f.world.Verifications} {
		failing.Fail("ListByProject", errBroken)
		if _, err := f.useCase.Board(context.Background(), f.reviewer(), 1); !errors.Is(err, errBroken) {
			t.Fatalf("%s: %v", name, err)
		}
		failing.Heal("ListByProject")
	}
	f.world.Comments.Fail("ListByVersion", errBroken)
	if _, err := f.useCase.Board(context.Background(), f.reviewer(), 1); !errors.Is(err, errBroken) {
		t.Fatalf("comments: %v", err)
	}
}

func TestRetryRestartsAFailedGeneration(t *testing.T) {
	f := newFixture()
	f.world.Decided(f.first, domain.DecisionChangesRequested, domain.TasksStatusFailed)
	if err := f.useCase.Retry(context.Background(), f.editor(), 1); err != nil {
		t.Fatal(err)
	}
	if f.taskStatus(t, f.first.ID) != domain.TasksStatusGenerating {
		t.Fatal("generating again")
	}
	jobs := f.world.Queue.Jobs()
	if len(jobs) != 1 || jobs[0] != (domain.Job{Kind: domain.JobKindGenerateTasks, ID: f.first.ID}) {
		t.Fatalf("jobs: %+v", jobs)
	}
}

func TestRetryRefusals(t *testing.T) {
	cases := []struct {
		name    string
		arrange func(f fixture)
		access  func(f fixture) domain.ProjectAccess
		want    error
	}{
		{"a reviewer", func(f fixture) { f.world.Decided(f.first, domain.DecisionChangesRequested, domain.TasksStatusFailed) }, fixture.reviewer, domain.ErrActionForbidden},
		{"tasks are ready", func(f fixture) { f.world.Decided(f.first, domain.DecisionChangesRequested, domain.TasksStatusReady) }, fixture.editor, domain.ErrTasksNotRetryable},
		{"still generating", func(f fixture) {
			f.world.Decided(f.first, domain.DecisionChangesRequested, domain.TasksStatusGenerating)
		}, fixture.editor, domain.ErrTasksNotRetryable},
		{"no decision", func(f fixture) {}, fixture.editor, domain.ErrTasksNotRetryable},
		{"missing version", func(f fixture) { f.world.Versions.Fail("FindByNumber", domain.ErrVersionNotFound) }, fixture.editor, domain.ErrVersionNotFound},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := newFixture()
			c.arrange(f)
			if err := f.useCase.Retry(context.Background(), c.access(f), 1); !errors.Is(err, c.want) {
				t.Fatalf("want %v, got %v", c.want, err)
			}
			if len(f.world.Queue.Jobs()) != 0 {
				t.Fatal("nothing is queued")
			}
		})
	}
	f := newFixture()
	f.world.Decided(f.first, domain.DecisionChangesRequested, domain.TasksStatusFailed)
	f.world.Versions.Fail("UpdateTasksStatus", errBroken)
	if err := f.useCase.Retry(context.Background(), f.editor(), 1); !errors.Is(err, errBroken) {
		t.Fatalf("store: %v", err)
	}
}

type confirmation struct {
	f      fixture
	second domain.Version
	task   domain.Task
}

func newConfirmation() confirmation {
	f := newFixture()
	comment := f.world.Comment(f.first.ID, 30, "El logo se ve chico")
	original := f.world.Task(f.project.ID, f.first.ID, "Subir el logo", 1000, comment)
	f.world.Decided(f.first, domain.DecisionChangesRequested, domain.TasksStatusReady)
	second := f.world.ReadyVersion(f.project.ID, 2)
	f.world.Verifications.Add(domain.Verification{TaskID: original.ID, VersionID: second.ID, Status: domain.VerificationStatusDone, Verdict: domain.VerdictResolved})
	return confirmation{f: f, second: second, task: original}
}

func TestConfirmClosesAndReopensWhateverTheVerdict(t *testing.T) {
	c := newConfirmation()
	closed, err := c.f.useCase.Confirm(context.Background(), c.f.reviewer(), 2, c.task.ID, domain.ConfirmationClosed, " Lucía Rojas ")
	if err != nil || closed.Status != domain.TaskStatusClosed || closed.Verification.ConfirmedBy != "Lucía Rojas" || closed.Verification.Confirmation != domain.ConfirmationClosed {
		t.Fatalf("closed: %+v %v", closed, err)
	}
	reopened, err := c.f.useCase.Confirm(context.Background(), c.f.reviewer(), 2, c.task.ID, domain.ConfirmationReopened, "Lucía Rojas")
	if err != nil || reopened.Status != domain.TaskStatusOpen {
		t.Fatalf("a mistake can be undone while the round is open: %+v %v", reopened, err)
	}
}

func TestConfirmRefusals(t *testing.T) {
	cases := []struct {
		name         string
		arrange      func(c confirmation)
		access       func(f fixture) domain.ProjectAccess
		taskID       func(c confirmation) int64
		confirmation domain.Confirmation
		author       string
		want         error
	}{
		{"an editor", func(c confirmation) {}, fixture.editor, func(c confirmation) int64 { return c.task.ID }, domain.ConfirmationClosed, "A", domain.ErrActionForbidden},
		{"an invalid confirmation", func(c confirmation) {}, fixture.reviewer, func(c confirmation) int64 { return c.task.ID }, domain.Confirmation("x"), "A", domain.ErrConfirmationInvalid},
		{"a blank name", func(c confirmation) {}, fixture.reviewer, func(c confirmation) int64 { return c.task.ID }, domain.ConfirmationClosed, " ", domain.ErrReviewerNameRequired},
		{"a missing task", func(c confirmation) {}, fixture.reviewer, func(c confirmation) int64 { return 999 }, domain.ConfirmationClosed, "A", domain.ErrTaskNotFound},
		{"a task of another project", func(c confirmation) {}, fixture.reviewer, func(c confirmation) int64 {
			other := c.f.world.Project("otro")
			return c.f.world.Task(other.ID, 1, "ajena", 0).ID
		}, domain.ConfirmationClosed, "A", domain.ErrTaskNotFound},
		{"a task without verification in this version", func(c confirmation) {}, fixture.reviewer, func(c confirmation) int64 {
			return c.f.world.Task(c.f.project.ID, c.second.ID, "de esta ronda", 0).ID
		}, domain.ConfirmationClosed, "A", domain.ErrVerificationNotFound},
		{"a closed round", func(c confirmation) {
			c.f.world.Decided(c.second, domain.DecisionChangesRequested, domain.TasksStatusReady)
		}, fixture.reviewer, func(c confirmation) int64 { return c.task.ID }, domain.ConfirmationClosed, "A", domain.ErrRoundClosed},
		{"an approved version", func(c confirmation) { c.f.world.Decided(c.second, domain.DecisionApproved, domain.TasksStatusNone) }, fixture.reviewer, func(c confirmation) int64 { return c.task.ID }, domain.ConfirmationClosed, "A", domain.ErrVersionApproved},
		{"an old version", func(c confirmation) { c.f.world.ReadyVersion(c.f.project.ID, 3) }, fixture.reviewer, func(c confirmation) int64 { return c.task.ID }, domain.ConfirmationClosed, "A", domain.ErrVersionNotLatest},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := newConfirmation()
			tc.arrange(c)
			_, err := c.f.useCase.Confirm(context.Background(), tc.access(c.f), 2, tc.taskID(c), tc.confirmation, tc.author)
			if !errors.Is(err, tc.want) {
				t.Fatalf("want %v, got %v", tc.want, err)
			}
		})
	}
}

func TestConfirmReportsStoreFailures(t *testing.T) {
	cases := []struct {
		name string
		fail func(w *testsupport.World)
	}{
		{"confirming", func(w *testsupport.World) { w.Verifications.Fail("Confirm", errBroken) }},
		{"touching", func(w *testsupport.World) { w.Projects.Fail("Touch", errBroken) }},
		{"finding the task", func(w *testsupport.World) { w.Tasks.Fail("Find", errBroken) }},
		{"finding the verification", func(w *testsupport.World) { w.Verifications.Fail("FindByTaskAndVersion", errBroken) }},
		{"locking the version", func(w *testsupport.World) { w.Versions.Fail("FindForUpdate", errBroken) }},
		{"reading the board", func(w *testsupport.World) { w.Tasks.Fail("ListByProject", errBroken) }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := newConfirmation()
			tc.fail(c.f.world)
			if _, err := c.f.useCase.Confirm(context.Background(), c.f.reviewer(), 2, c.task.ID, domain.ConfirmationClosed, "A"); !errors.Is(err, errBroken) {
				t.Fatalf("got %v", err)
			}
		})
	}
	c := newConfirmation()
	if _, err := c.f.useCase.Confirm(context.Background(), c.f.reviewer(), 9, c.task.ID, domain.ConfirmationClosed, "A"); !errors.Is(err, domain.ErrVersionNotFound) {
		t.Fatalf("missing version: %v", err)
	}
}

func TestRecoverRequeuesRoundsThatWereGenerating(t *testing.T) {
	f := newFixture()
	f.requestChanges(f.first)
	other := f.world.ReadyVersion(f.world.Project("otro").ID, 1)
	f.world.Decided(other, domain.DecisionChangesRequested, domain.TasksStatusReady)
	if err := f.useCase.Recover(context.Background()); err != nil {
		t.Fatal(err)
	}
	jobs := f.world.Queue.Jobs()
	if len(jobs) != 1 || jobs[0] != (domain.Job{Kind: domain.JobKindGenerateTasks, ID: f.first.ID}) {
		t.Fatalf("jobs: %+v", jobs)
	}
	f.world.Versions.Fail("ListByTasksStatus", errBroken)
	if err := f.useCase.Recover(context.Background()); !errors.Is(err, errBroken) {
		t.Fatalf("got %v", err)
	}
}
