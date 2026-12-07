package version_test

import (
	"context"
	"errors"
	"io"
	"strings"
	"testing"

	"framenotes/api/internal/application/version"
	"framenotes/api/internal/domain"
	"framenotes/api/internal/testsupport"
)

var errBroken = errors.New("broken")

type fixture struct {
	world   *testsupport.World
	useCase *version.UseCase
	project domain.Project
}

func newFixture() fixture {
	world := testsupport.NewWorld()
	useCase := version.NewUseCase(version.Dependencies{
		Transactor: world.Transactor, Projects: world.Projects, Versions: world.Versions, Comments: world.Comments,
		Tasks: world.Tasks, Verifications: world.Verifications, Transcripts: world.Transcripts, Media: world.Media,
		Processor: world.Processor, Transcriber: world.Transcriber, Queue: world.Queue,
	})
	return fixture{world: world, useCase: useCase, project: world.Project("spot")}
}

func (f fixture) editor() domain.ProjectAccess   { return testsupport.EditorAccess(f.project.ID) }
func (f fixture) reviewer() domain.ProjectAccess { return testsupport.ReviewerAccess(f.project.ID) }

func (f fixture) uploadedVersion(t *testing.T) domain.Version {
	t.Helper()
	uploaded, err := f.useCase.Upload(context.Background(), f.editor(), testsupport.Bytes("video bytes"))
	if err != nil {
		t.Fatalf("upload: %v", err)
	}
	f.world.Queue.Clear()
	return uploaded
}

func (f fixture) processed(t *testing.T, number int) domain.Version {
	t.Helper()
	uploaded := f.uploadedVersion(t)
	if err := f.useCase.Process(context.Background(), uploaded.ID); err != nil {
		t.Fatalf("process: %v", err)
	}
	f.world.Queue.Clear()
	found, err := f.world.Versions.Find(context.Background(), uploaded.ID)
	if err != nil {
		t.Fatal(err)
	}
	return found
}

func TestUploadCreatesTheFirstVersionAndQueuesIt(t *testing.T) {
	f := newFixture()
	before := f.world.Projects.Touches(f.project.ID)
	uploaded, err := f.useCase.Upload(context.Background(), f.editor(), testsupport.Bytes("video bytes"))
	if err != nil {
		t.Fatal(err)
	}
	if uploaded.Number != 1 || uploaded.Status != domain.VersionStatusProcessing {
		t.Fatalf("got %+v", uploaded)
	}
	if !f.world.Media.Has(f.world.Media.SourcePath(uploaded.ID)) {
		t.Fatal("the source is stored")
	}
	jobs := f.world.Queue.Jobs()
	if len(jobs) != 1 || jobs[0] != (domain.Job{Kind: domain.JobKindProcessVersion, ID: uploaded.ID}) {
		t.Fatalf("jobs: %+v", jobs)
	}
	if f.world.Projects.Touches(f.project.ID) != before+1 {
		t.Fatal("the project's activity is updated")
	}
}

func TestUploadGivesTheNextNumberAfterChangesWereRequested(t *testing.T) {
	f := newFixture()
	first := f.world.ReadyVersion(f.project.ID, 1)
	f.world.Decided(first, domain.DecisionChangesRequested, domain.TasksStatusReady)
	f.world.Versions.Add(domain.Version{ProjectID: f.project.ID, Number: 2, Status: domain.VersionStatusFailed})
	uploaded, err := f.useCase.Upload(context.Background(), f.editor(), testsupport.Bytes("v2"))
	if err != nil || uploaded.Number != 2 {
		t.Fatalf("a failed version does not consume its number: %+v %v", uploaded, err)
	}
}

func TestUploadIsRefusedWhenTheRulesSayNo(t *testing.T) {
	cases := []struct {
		name    string
		arrange func(f fixture)
		access  func(f fixture) domain.ProjectAccess
		want    error
	}{
		{"in review", func(f fixture) { f.world.ReadyVersion(f.project.ID, 1) }, fixture.editor, domain.ErrUploadInReview},
		{"processing", func(f fixture) {
			f.world.Versions.Add(domain.Version{ProjectID: f.project.ID, Number: 1, Status: domain.VersionStatusProcessing})
		}, fixture.editor, domain.ErrUploadProcessing},
		{"approved", func(f fixture) {
			f.world.Decided(f.world.ReadyVersion(f.project.ID, 1), domain.DecisionApproved, domain.TasksStatusNone)
		}, fixture.editor, domain.ErrProjectApproved},
		{"tasks generating", func(f fixture) {
			f.world.Decided(f.world.ReadyVersion(f.project.ID, 1), domain.DecisionChangesRequested, domain.TasksStatusGenerating)
		}, fixture.editor, domain.ErrUploadTasksNotReady},
		{"a reviewer", func(f fixture) {}, fixture.reviewer, domain.ErrActionForbidden},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := newFixture()
			c.arrange(f)
			_, err := f.useCase.Upload(context.Background(), c.access(f), testsupport.Bytes("x"))
			if !errors.Is(err, c.want) {
				t.Fatalf("want %v, got %v", c.want, err)
			}
			if len(f.world.Queue.Jobs()) != 0 {
				t.Fatal("nothing is queued")
			}
		})
	}
}

func TestUploadOfAMissingProjectOrABrokenStore(t *testing.T) {
	f := newFixture()
	if _, err := f.useCase.Upload(context.Background(), testsupport.EditorAccess(99), testsupport.Bytes("x")); !errors.Is(err, domain.ErrProjectNotFound) {
		t.Fatalf("missing: %v", err)
	}
	f.world.Versions.Fail("ListByProject", errBroken)
	if _, err := f.useCase.Upload(context.Background(), f.editor(), testsupport.Bytes("x")); !errors.Is(err, errBroken) {
		t.Fatalf("list: %v", err)
	}
	f.world.Versions.Heal("ListByProject")
	f.world.Versions.Fail("Create", errBroken)
	if _, err := f.useCase.Upload(context.Background(), f.editor(), testsupport.Bytes("x")); !errors.Is(err, errBroken) {
		t.Fatalf("create: %v", err)
	}
	f.world.Versions.Heal("Create")
	f.world.Projects.Fail("Touch", errBroken)
	if _, err := f.useCase.Upload(context.Background(), f.editor(), testsupport.Bytes("x")); !errors.Is(err, errBroken) {
		t.Fatalf("touch: %v", err)
	}
}

type zeroes struct{}

func (zeroes) Read(buffer []byte) (int, error) {
	clear(buffer)
	return len(buffer), nil
}

func TestUploadAcceptsExactlyOneGigabyteAndRejectsOneByteMore(t *testing.T) {
	f := newFixture()
	f.world.Media.DiscardUploads()
	atLimit, err := f.useCase.Upload(context.Background(), f.editor(), io.LimitReader(zeroes{}, domain.UploadMaxBytes))
	if err != nil || atLimit.Number != 1 {
		t.Fatalf("at the limit: %+v %v", atLimit, err)
	}
	f.world.Versions.MarkFailed(context.Background(), atLimit.ID, "x")
	f.world.Media.DeleteVersion(context.Background(), atLimit.ID)

	_, err = f.useCase.Upload(context.Background(), f.editor(), io.LimitReader(zeroes{}, domain.UploadMaxBytes+1))
	if !errors.Is(err, domain.ErrUploadTooLarge) {
		t.Fatalf("over the limit: %v", err)
	}
	failed, _ := f.world.Versions.FindByNumber(context.Background(), f.project.ID, 1)
	if failed.Status != domain.VersionStatusFailed || failed.Failure != domain.ErrUploadTooLarge.Message {
		t.Fatalf("the version is discarded with its reason: %+v", failed)
	}
	if len(f.world.Media.Paths()) != 0 {
		t.Fatalf("the files are removed: %v", f.world.Media.Paths())
	}
}

func TestAnEmptyUploadIsDiscarded(t *testing.T) {
	f := newFixture()
	_, err := f.useCase.Upload(context.Background(), f.editor(), strings.NewReader(""))
	if !errors.Is(err, domain.ErrUploadEmpty) {
		t.Fatalf("got %v", err)
	}
	versions, _ := f.world.Versions.ListByProject(context.Background(), f.project.ID)
	if len(versions) != 1 || versions[0].Status != domain.VersionStatusFailed || len(f.world.Queue.Jobs()) != 0 {
		t.Fatalf("got %+v", versions)
	}
	next, err := f.useCase.Upload(context.Background(), f.editor(), testsupport.Bytes("x"))
	if err != nil || next.Number != 1 {
		t.Fatalf("the number is free again: %+v %v", next, err)
	}
}

func TestAnUploadThatCannotBeSavedIsDiscarded(t *testing.T) {
	f := newFixture()
	f.world.Media.Fail("SaveSource", errBroken)
	_, err := f.useCase.Upload(context.Background(), f.editor(), testsupport.Bytes("x"))
	if !errors.Is(err, domain.ErrProcessingSave) {
		t.Fatalf("got %v", err)
	}
	failed, _ := f.world.Versions.FindByNumber(context.Background(), f.project.ID, 1)
	if failed.Status != domain.VersionStatusFailed || failed.Failure != domain.ErrProcessingSave.Message {
		t.Fatalf("got %+v", failed)
	}
}

func TestProcessMakesTheVersionReady(t *testing.T) {
	f := newFixture()
	normalized := testsupport.ValidInfo()
	normalized.FrameRate = domain.FrameRate{Num: 25, Den: 1}
	normalized.Width, normalized.Height, normalized.DurationMs = 1280, 720, 12000
	f.world.Processor.Normalized = &normalized
	uploaded := f.uploadedVersion(t)

	if err := f.useCase.Process(context.Background(), uploaded.ID); err != nil {
		t.Fatal(err)
	}
	ready, _ := f.world.Versions.Find(context.Background(), uploaded.ID)
	wantMedia := domain.VersionMedia{DurationMs: 12000, FrameRate: domain.FrameRate{Num: 25, Den: 1}, Width: 1280, Height: 720, HasAudio: true}
	if ready.Status != domain.VersionStatusReady || ready.Media != wantMedia || len(ready.Waveform) != domain.WaveformPeaks || ready.ReadyAt == nil {
		t.Fatalf("got %+v", ready)
	}
	poster, _ := f.world.Media.Read(context.Background(), f.world.Media.PosterPath(uploaded.ID))
	if string(poster) != "poster@1200" {
		t.Fatalf("the poster is taken at 10%% of the duration: %s", poster)
	}
	if !f.world.Media.Has(f.world.Media.VideoPath(uploaded.ID)) || f.world.Media.Has(f.world.Media.AudioPath(uploaded.ID)) {
		t.Fatal("the normalized video stays and the temporary audio goes")
	}
	segments, _ := f.world.Transcripts.ListByVersion(context.Background(), uploaded.ID)
	if len(segments) != 2 {
		t.Fatalf("transcript: %+v", segments)
	}
	if len(f.world.Queue.Jobs()) != 0 {
		t.Fatal("the first version has nothing to verify")
	}
}

func TestProcessCleansTheTranscriptAgainstTheDuration(t *testing.T) {
	f := newFixture()
	f.world.Transcriber.Segments = []domain.TranscriptSegment{
		{StartMs: 0, EndMs: 2000, Text: " hola "}, {StartMs: 3000, EndMs: 4000, Text: "   "}, {StartMs: 9000, EndMs: 15000, Text: "final"}, {StartMs: 11000, EndMs: 12000, Text: "fuera"},
	}
	ready := f.processed(t, 1)
	segments, _ := f.world.Transcripts.ListByVersion(context.Background(), ready.ID)
	if len(segments) != 2 || segments[0].Text != "hola" || segments[1].EndMs != 10000 {
		t.Fatalf("got %+v", segments)
	}
}

func TestAVideoWithoutAudioGetsAFlatWaveformAndNoTranscript(t *testing.T) {
	f := newFixture()
	f.world.Processor.Source.HasAudio = false
	silent := testsupport.ValidInfo()
	silent.HasAudio = false
	f.world.Processor.Normalized = &silent
	ready := f.processed(t, 1)
	if ready.Status != domain.VersionStatusReady || ready.Media.HasAudio {
		t.Fatalf("got %+v", ready)
	}
	for _, peak := range ready.Waveform {
		if peak != 0 {
			t.Fatal("the waveform is flat")
		}
	}
	if f.world.Transcriber.Calls() != 0 {
		t.Fatal("without audio there is nothing to transcribe")
	}
	if segments, _ := f.world.Transcripts.ListByVersion(context.Background(), ready.ID); len(segments) != 0 {
		t.Fatalf("got %+v", segments)
	}
}

func TestProcessingTheSecondVersionQueuesTheVerificationOfOpenTasks(t *testing.T) {
	f := newFixture()
	first := f.world.ReadyVersion(f.project.ID, 1)
	comment := f.world.Comment(first.ID, 30, "Sube el logo")
	open := f.world.Task(f.project.ID, first.ID, "Subir el logo", 1000, comment)
	closed := f.world.Task(f.project.ID, first.ID, "Cambiar el título", 2000, comment)
	earlier := f.world.Verifications.Add(domain.Verification{TaskID: closed.ID, VersionID: first.ID, Status: domain.VerificationStatusDone, Confirmation: domain.ConfirmationClosed})
	f.world.Decided(first, domain.DecisionChangesRequested, domain.TasksStatusReady)
	second := f.uploadedVersion(t)

	if err := f.useCase.Process(context.Background(), second.ID); err != nil {
		t.Fatal(err)
	}
	verification, err := f.world.Verifications.FindByTaskAndVersion(context.Background(), open.ID, second.ID)
	if err != nil || verification.Status != domain.VerificationStatusPending {
		t.Fatalf("the open task is scheduled: %+v %v", verification, err)
	}
	if _, err := f.world.Verifications.FindByTaskAndVersion(context.Background(), closed.ID, second.ID); !errors.Is(err, domain.ErrVerificationNotFound) {
		t.Fatalf("a closed task is not verified again: %v", err)
	}
	jobs := f.world.Queue.Jobs()
	if len(jobs) != 1 || jobs[0] != (domain.Job{Kind: domain.JobKindVerifyTask, ID: verification.ID}) {
		t.Fatalf("jobs: %+v", jobs)
	}
	_ = earlier
}

func TestProcessingAgainDoesNotDuplicateVerifications(t *testing.T) {
	f := newFixture()
	first := f.world.ReadyVersion(f.project.ID, 1)
	task := f.world.Task(f.project.ID, first.ID, "Subir el logo", 1000, f.world.Comment(first.ID, 30, "x"))
	f.world.Decided(first, domain.DecisionChangesRequested, domain.TasksStatusReady)
	second := f.uploadedVersion(t)
	existing, _ := f.world.Verifications.Create(context.Background(), task.ID, second.ID)

	if err := f.useCase.Process(context.Background(), second.ID); err != nil {
		t.Fatal(err)
	}
	jobs := f.world.Queue.Jobs()
	if len(jobs) != 1 || jobs[0].ID != existing.ID {
		t.Fatalf("the existing verification is queued, not recreated: %+v", jobs)
	}
	if err := f.useCase.Process(context.Background(), second.ID); err != nil || len(f.world.Queue.Jobs()) != 1 {
		t.Fatalf("a version that is ready is left alone: %v %+v", err, f.world.Queue.Jobs())
	}
}

func TestProcessFailuresDiscardTheVersionWithAReason(t *testing.T) {
	notMP4 := testsupport.ValidInfo()
	notMP4.Container = "matroska,webm"
	noVideo := testsupport.ValidInfo()
	noVideo.HasVideo = false
	tooLong := testsupport.ValidInfo()
	tooLong.DurationMs = domain.UploadMaxDurationMs + 1
	brokenPlayback := testsupport.ValidInfo()
	brokenPlayback.DurationMs = 0
	cases := []struct {
		name    string
		arrange func(f fixture)
		reason  string
	}{
		{"not an mp4 or mov", func(f fixture) { f.world.Processor.Source = notMP4 }, domain.ErrMediaFormat.Message},
		{"no video", func(f fixture) { f.world.Processor.Source = noVideo }, domain.ErrMediaNoVideo.Message},
		{"longer than ten minutes", func(f fixture) { f.world.Processor.Source = tooLong }, domain.ErrMediaTooLong.Message},
		{"unreadable", func(f fixture) { f.world.Processor.Fail("Probe", errBroken) }, domain.ErrProcessingUnreadable.Message},
		{"normalization", func(f fixture) { f.world.Processor.Fail("Normalize", errBroken) }, domain.ErrProcessingNormalize.Message},
		{"normalized video unreadable", func(f fixture) { f.world.Processor.Normalized = &brokenPlayback }, domain.ErrProcessingUnreadable.Message},
		{"poster", func(f fixture) { f.world.Processor.Fail("Poster", errBroken) }, domain.ErrProcessingPoster.Message},
		{"waveform", func(f fixture) { f.world.Processor.Fail("Waveform", errBroken) }, domain.ErrProcessingWaveform.Message},
		{"waveform of the wrong size", func(f fixture) { f.world.Processor.Peaks = []float64{0.5} }, domain.ErrProcessingWaveform.Message},
		{"audio", func(f fixture) { f.world.Processor.Fail("ExtractAudio", errBroken) }, domain.ErrProcessingAudio.Message},
		{"transcription", func(f fixture) { f.world.Transcriber.Fail("Transcribe", errBroken) }, domain.ErrProcessingTranscribe.Message},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := newFixture()
			uploaded := f.uploadedVersion(t)
			c.arrange(f)
			if err := f.useCase.Process(context.Background(), uploaded.ID); err != nil {
				t.Fatalf("a failed version is handled, not an error: %v", err)
			}
			failed, _ := f.world.Versions.Find(context.Background(), uploaded.ID)
			if failed.Status != domain.VersionStatusFailed || failed.Failure != c.reason {
				t.Fatalf("got %+v, want reason %q", failed, c.reason)
			}
			if len(f.world.Media.Paths()) != 0 {
				t.Fatalf("a failed version deletes its files: %v", f.world.Media.Paths())
			}
			next, err := f.useCase.Upload(context.Background(), f.editor(), testsupport.Bytes("again"))
			if err != nil || next.Number != 1 {
				t.Fatalf("the number is not consumed: %+v %v", next, err)
			}
		})
	}
}

func TestProcessLeavesTheVersionAloneWhenStopped(t *testing.T) {
	f := newFixture()
	uploaded := f.uploadedVersion(t)
	cancelled, cancel := context.WithCancel(context.Background())
	cancel()
	f.world.Processor.Fail("Probe", errBroken)
	if err := f.useCase.Process(cancelled, uploaded.ID); !errors.Is(err, context.Canceled) {
		t.Fatalf("a stop is returned: %v", err)
	}
	if found, _ := f.world.Versions.Find(context.Background(), uploaded.ID); found.Status != domain.VersionStatusProcessing {
		t.Fatalf("it stays processing to resume on the next start: %+v", found)
	}
}

func TestProcessReportsTechnicalFailuresWithoutDiscardingTheVersion(t *testing.T) {
	cases := []struct {
		name string
		fail func(w *testsupport.World)
	}{
		{"mark ready", func(w *testsupport.World) { w.Versions.Fail("MarkReady", errBroken) }},
		{"transcript", func(w *testsupport.World) { w.Transcripts.Fail("Replace", errBroken) }},
		{"touch", func(w *testsupport.World) { w.Projects.Fail("Touch", errBroken) }},
		{"find", func(w *testsupport.World) { w.Versions.Fail("Find", errBroken) }},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := newFixture()
			uploaded := f.uploadedVersion(t)
			c.fail(f.world)
			err := f.useCase.Process(context.Background(), uploaded.ID)
			if !errors.Is(err, errBroken) {
				t.Fatalf("a technical failure is an error: %v", err)
			}
			f.world.Versions.Heal("Find")
			if found, _ := f.world.Versions.Find(context.Background(), uploaded.ID); found.Status == domain.VersionStatusFailed {
				t.Fatalf("not discarded for a database failure: %+v", found)
			}
		})
	}
	f := newFixture()
	if err := f.useCase.Process(context.Background(), 999); !errors.Is(err, domain.ErrVersionNotFound) {
		t.Fatalf("missing: %v", err)
	}
}

func TestProcessLogsButIgnoresAFailureRemovingTheTemporaryAudio(t *testing.T) {
	f := newFixture()
	uploaded := f.uploadedVersion(t)
	f.world.Media.Fail("Remove", errBroken)
	if err := f.useCase.Process(context.Background(), uploaded.ID); err != nil {
		t.Fatalf("got %v", err)
	}
	if found, _ := f.world.Versions.Find(context.Background(), uploaded.ID); found.Status != domain.VersionStatusReady {
		t.Fatalf("got %+v", found)
	}
}

func TestProcessReportsFailuresOfTheTaskScheduling(t *testing.T) {
	cases := []struct {
		name string
		fail func(w *testsupport.World)
	}{
		{"listing tasks", func(w *testsupport.World) { w.Tasks.Fail("ListByProject", errBroken) }},
		{"listing verifications", func(w *testsupport.World) { w.Verifications.Fail("ListByProject", errBroken) }},
		{"creating a verification", func(w *testsupport.World) { w.Verifications.Fail("Create", errBroken) }},
		{"finding a verification", func(w *testsupport.World) { w.Verifications.Fail("FindByTaskAndVersion", errBroken) }},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := newFixture()
			first := f.world.ReadyVersion(f.project.ID, 1)
			f.world.Task(f.project.ID, first.ID, "x", 1000, f.world.Comment(first.ID, 30, "x"))
			f.world.Decided(first, domain.DecisionChangesRequested, domain.TasksStatusReady)
			second := f.uploadedVersion(t)
			c.fail(f.world)
			if err := f.useCase.Process(context.Background(), second.ID); !errors.Is(err, errBroken) {
				t.Fatalf("got %v", err)
			}
		})
	}
}

func TestDetailShowsCountsAndPermissionsForTheActor(t *testing.T) {
	f := newFixture()
	first := f.world.ReadyVersion(f.project.ID, 1)
	f.world.Comment(first.ID, 10, "uno")
	f.world.Comment(first.ID, 20, "dos")
	f.world.Task(f.project.ID, first.ID, "Tarea", 500)

	asReviewer, err := f.useCase.Detail(context.Background(), f.reviewer(), 1)
	if err != nil {
		t.Fatal(err)
	}
	if asReviewer.Detail.NewComments != 2 || asReviewer.Detail.OpenTasks != 1 || !asReviewer.Detail.IsLatest || !asReviewer.Detail.Permissions.RequestChanges || asReviewer.Upload {
		t.Fatalf("reviewer: %+v", asReviewer)
	}
	asEditor, err := f.useCase.Detail(context.Background(), f.editor(), 1)
	if err != nil || asEditor.Detail.Permissions.Comment || asEditor.Upload {
		t.Fatalf("editor: %+v %v", asEditor, err)
	}
	f.world.Decided(first, domain.DecisionChangesRequested, domain.TasksStatusReady)
	afterDecision, _ := f.useCase.Detail(context.Background(), f.editor(), 1)
	if !afterDecision.Upload {
		t.Fatalf("the editor can upload after the client asked for changes: %+v", afterDecision)
	}
}

func TestDetailOfOldMissingAndFailedVersions(t *testing.T) {
	f := newFixture()
	first := f.world.ReadyVersion(f.project.ID, 1)
	f.world.Decided(first, domain.DecisionChangesRequested, domain.TasksStatusReady)
	f.world.ReadyVersion(f.project.ID, 2)
	f.world.Versions.Add(domain.Version{ProjectID: f.project.ID, Number: 3, Status: domain.VersionStatusFailed, Failure: "dañado"})

	old, err := f.useCase.Detail(context.Background(), f.reviewer(), 1)
	if err != nil || old.Detail.IsLatest || old.Detail.Permissions.Comment {
		t.Fatalf("an old version is read only: %+v %v", old, err)
	}
	if _, err := f.useCase.Detail(context.Background(), f.reviewer(), 9); !errors.Is(err, domain.ErrVersionNotFound) {
		t.Fatalf("missing: %v", err)
	}
	if _, err := f.useCase.Detail(context.Background(), f.reviewer(), 3); !errors.Is(err, domain.ErrVersionNotFound) {
		t.Fatalf("a reviewer cannot see a failed version: %v", err)
	}
	failed, err := f.useCase.Detail(context.Background(), f.editor(), 3)
	if err != nil || failed.Detail.Version.Failure != "dañado" {
		t.Fatalf("the editor sees why it failed: %+v %v", failed, err)
	}
}

func TestDetailReportsStoreFailures(t *testing.T) {
	f := newFixture()
	f.world.ReadyVersion(f.project.ID, 1)
	for name, failing := range map[string]interface{ Fail(string, error) }{
		"comments": f.world.Comments, "tasks": f.world.Tasks, "verifications": f.world.Verifications,
	} {
		method := "ListByVersion"
		if name != "comments" {
			method = "ListByProject"
		}
		failing.Fail(method, errBroken)
		if _, err := f.useCase.Detail(context.Background(), f.reviewer(), 1); !errors.Is(err, errBroken) {
			t.Fatalf("%s: %v", name, err)
		}
		failing.(interface{ Heal(string) }).Heal(method)
	}
	f.world.Versions.Fail("ListByProject", errBroken)
	if _, err := f.useCase.Detail(context.Background(), f.reviewer(), 1); !errors.Is(err, errBroken) {
		t.Fatalf("versions: %v", err)
	}
}

func TestVideoPosterAndTranscript(t *testing.T) {
	f := newFixture()
	ready := f.world.ReadyVersion(f.project.ID, 1)
	f.world.Transcripts.Replace(context.Background(), ready.ID, []domain.TranscriptSegment{{StartMs: 0, EndMs: 1000, Text: "hola"}})

	video, err := f.useCase.Video(context.Background(), f.reviewer(), 1)
	if err != nil || video != f.world.Media.VideoPath(ready.ID) {
		t.Fatalf("video: %q %v", video, err)
	}
	poster, err := f.useCase.Poster(context.Background(), f.reviewer(), 1)
	if err != nil || poster != f.world.Media.PosterPath(ready.ID) {
		t.Fatalf("poster: %q %v", poster, err)
	}
	segments, err := f.useCase.Transcript(context.Background(), f.reviewer(), 1)
	if err != nil || len(segments) != 1 {
		t.Fatalf("transcript: %+v %v", segments, err)
	}

	f.world.Media.Remove(context.Background(), poster)
	if _, err := f.useCase.Poster(context.Background(), f.reviewer(), 1); !errors.Is(err, domain.ErrMediaMissing) {
		t.Fatalf("a missing file: %v", err)
	}
	processing := f.world.Versions.Add(domain.Version{ProjectID: f.project.ID, Number: 2, Status: domain.VersionStatusProcessing})
	if _, err := f.useCase.Video(context.Background(), f.reviewer(), processing.Number); !errors.Is(err, domain.ErrMediaMissing) {
		t.Fatalf("a processing version has no video yet: %v", err)
	}
	if _, err := f.useCase.Video(context.Background(), f.reviewer(), 9); !errors.Is(err, domain.ErrVersionNotFound) {
		t.Fatalf("missing: %v", err)
	}
	if _, err := f.useCase.Transcript(context.Background(), f.reviewer(), 9); !errors.Is(err, domain.ErrVersionNotFound) {
		t.Fatalf("missing: %v", err)
	}
	f.world.Media.Fail("Exists", errBroken)
	if _, err := f.useCase.Video(context.Background(), f.reviewer(), 1); !errors.Is(err, errBroken) {
		t.Fatalf("exists: %v", err)
	}
}

func TestDecideRequestingChangesStartsTheTasks(t *testing.T) {
	f := newFixture()
	first := f.world.ReadyVersion(f.project.ID, 1)
	f.world.Comment(first.ID, 10, "Cambia la música")
	before := f.world.Projects.Touches(f.project.ID)

	if err := f.useCase.Decide(context.Background(), f.reviewer(), 1, "  Lucía Rojas ", domain.DecisionChangesRequested); err != nil {
		t.Fatal(err)
	}
	decided, _ := f.world.Versions.Find(context.Background(), first.ID)
	if decided.Decision != domain.DecisionChangesRequested || decided.DecidedBy != "Lucía Rojas" || decided.TasksStatus != domain.TasksStatusGenerating {
		t.Fatalf("got %+v", decided)
	}
	jobs := f.world.Queue.Jobs()
	if len(jobs) != 1 || jobs[0] != (domain.Job{Kind: domain.JobKindGenerateTasks, ID: first.ID}) {
		t.Fatalf("jobs: %+v", jobs)
	}
	if f.world.Projects.Touches(f.project.ID) != before+1 {
		t.Fatal("activity is updated")
	}
}

func TestDecideApprovingQueuesNothing(t *testing.T) {
	f := newFixture()
	first := f.world.ReadyVersion(f.project.ID, 1)
	if err := f.useCase.Decide(context.Background(), f.reviewer(), 1, "Lucía Rojas", domain.DecisionApproved); err != nil {
		t.Fatal(err)
	}
	decided, _ := f.world.Versions.Find(context.Background(), first.ID)
	if decided.Decision != domain.DecisionApproved || decided.TasksStatus != domain.TasksStatusNone || len(f.world.Queue.Jobs()) != 0 {
		t.Fatalf("got %+v %+v", decided, f.world.Queue.Jobs())
	}
}

func TestDecideRequestingChangesNeedsCommentsOrOpenTasks(t *testing.T) {
	f := newFixture()
	first := f.world.ReadyVersion(f.project.ID, 1)
	if err := f.useCase.Decide(context.Background(), f.reviewer(), 1, "Lucía Rojas", domain.DecisionChangesRequested); !errors.Is(err, domain.ErrDecisionNoChanges) {
		t.Fatalf("nothing to send: %v", err)
	}
	f.world.Task(f.project.ID, first.ID, "Pendiente", 0)
	if err := f.useCase.Decide(context.Background(), f.reviewer(), 1, "Lucía Rojas", domain.DecisionChangesRequested); err != nil {
		t.Fatalf("an open task is enough: %v", err)
	}
}

func TestDecideRefusals(t *testing.T) {
	cases := []struct {
		name     string
		arrange  func(f fixture) int
		access   func(f fixture) domain.ProjectAccess
		author   string
		decision domain.Decision
		want     error
	}{
		{"an editor", func(f fixture) int { f.world.ReadyVersion(f.project.ID, 1); return 1 }, fixture.editor, "A", domain.DecisionApproved, domain.ErrActionForbidden},
		{"blank name", func(f fixture) int { f.world.ReadyVersion(f.project.ID, 1); return 1 }, fixture.reviewer, " ", domain.DecisionApproved, domain.ErrReviewerNameRequired},
		{"unknown decision", func(f fixture) int { f.world.ReadyVersion(f.project.ID, 1); return 1 }, fixture.reviewer, "A", domain.Decision("maybe"), domain.ErrDecisionInvalid},
		{"missing version", func(f fixture) int { return 4 }, fixture.reviewer, "A", domain.DecisionApproved, domain.ErrVersionNotFound},
		{"processing", func(f fixture) int {
			f.world.Versions.Add(domain.Version{ProjectID: f.project.ID, Number: 1, Status: domain.VersionStatusProcessing})
			return 1
		}, fixture.reviewer, "A", domain.DecisionApproved, domain.ErrVersionNotReady},
		{"an old version", func(f fixture) int {
			f.world.Decided(f.world.ReadyVersion(f.project.ID, 1), domain.DecisionChangesRequested, domain.TasksStatusReady)
			f.world.ReadyVersion(f.project.ID, 2)
			return 1
		}, fixture.reviewer, "A", domain.DecisionApproved, domain.ErrVersionNotLatest},
		{"already approved", func(f fixture) int {
			f.world.Decided(f.world.ReadyVersion(f.project.ID, 1), domain.DecisionApproved, domain.TasksStatusNone)
			return 1
		}, fixture.reviewer, "A", domain.DecisionChangesRequested, domain.ErrVersionApproved},
		{"round already closed", func(f fixture) int {
			f.world.Decided(f.world.ReadyVersion(f.project.ID, 1), domain.DecisionChangesRequested, domain.TasksStatusReady)
			return 1
		}, fixture.reviewer, "A", domain.DecisionApproved, domain.ErrRoundClosed},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := newFixture()
			number := c.arrange(f)
			err := f.useCase.Decide(context.Background(), c.access(f), number, c.author, c.decision)
			if !errors.Is(err, c.want) {
				t.Fatalf("want %v, got %v", c.want, err)
			}
			if len(f.world.Queue.Jobs()) != 0 {
				t.Fatal("nothing is queued")
			}
		})
	}
}

func TestDecideReportsStoreFailures(t *testing.T) {
	for _, method := range []string{"Decide", "UpdateTasksStatus", "FindForUpdate"} {
		t.Run(method, func(t *testing.T) {
			f := newFixture()
			first := f.world.ReadyVersion(f.project.ID, 1)
			f.world.Comment(first.ID, 1, "x")
			f.world.Versions.Fail(method, errBroken)
			if err := f.useCase.Decide(context.Background(), f.reviewer(), 1, "A", domain.DecisionChangesRequested); !errors.Is(err, errBroken) {
				t.Fatalf("got %v", err)
			}
			if len(f.world.Queue.Jobs()) != 0 {
				t.Fatal("nothing is queued")
			}
		})
	}
	f := newFixture()
	first := f.world.ReadyVersion(f.project.ID, 1)
	f.world.Comment(first.ID, 1, "x")
	for name, failing := range map[string]interface{ Fail(string, error) }{"comments": f.world.Comments, "tasks": f.world.Tasks} {
		method := "ListByProject"
		if name == "comments" {
			method = "ListByVersion"
		}
		failing.Fail(method, errBroken)
		if err := f.useCase.Decide(context.Background(), f.reviewer(), 1, "A", domain.DecisionChangesRequested); !errors.Is(err, errBroken) {
			t.Fatalf("%s: %v", name, err)
		}
		failing.(interface{ Heal(string) }).Heal(method)
	}
	f.world.Projects.Fail("Touch", errBroken)
	if err := f.useCase.Decide(context.Background(), f.reviewer(), 1, "A", domain.DecisionChangesRequested); !errors.Is(err, errBroken) {
		t.Fatalf("touch: %v", err)
	}
}

func TestRecoverRequeuesWhatWasProcessing(t *testing.T) {
	f := newFixture()
	stuck := f.world.Versions.Add(domain.Version{ProjectID: f.project.ID, Number: 1, Status: domain.VersionStatusProcessing})
	f.world.ReadyVersion(f.world.Project("otro").ID, 1)
	if err := f.useCase.Recover(context.Background()); err != nil {
		t.Fatal(err)
	}
	jobs := f.world.Queue.Jobs()
	if len(jobs) != 1 || jobs[0] != (domain.Job{Kind: domain.JobKindProcessVersion, ID: stuck.ID}) {
		t.Fatalf("jobs: %+v", jobs)
	}
	f.world.Versions.Fail("ListByStatus", errBroken)
	if err := f.useCase.Recover(context.Background()); !errors.Is(err, errBroken) {
		t.Fatalf("got %v", err)
	}
}
