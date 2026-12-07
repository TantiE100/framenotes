package postgres_test

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"framenotes/api/internal/domain"
)

func TestANewVersionIsProcessingWithoutMedia(t *testing.T) {
	s := newStore(t)
	project := s.project(t)
	version, err := s.versions.Create(context.Background(), project.ID, 1)
	if err != nil {
		t.Fatal(err)
	}
	if version.Status != domain.VersionStatusProcessing || version.Number != 1 || version.Media != (domain.VersionMedia{}) ||
		version.Waveform != nil || version.Decision != domain.DecisionNone || version.TasksStatus != domain.TasksStatusNone ||
		version.ReadyAt != nil || version.DecidedAt != nil || version.Failure != "" {
		t.Fatalf("unexpected new version: %+v", version)
	}
}

func TestMarkReadyStoresTheMediaAndTheWaveform(t *testing.T) {
	s := newStore(t)
	ctx := context.Background()
	project := s.project(t)
	version, _ := s.versions.Create(ctx, project.ID, 1)
	media := domain.VersionMedia{DurationMs: 61234, FrameRate: domain.FrameRate{Num: 30000, Den: 1001}, Width: 1080, Height: 1920, HasAudio: true}
	waveform := domain.FlatWaveform()
	waveform[3], waveform[999] = 0.25, 1
	if err := s.versions.MarkReady(ctx, version.ID, media, waveform); err != nil {
		t.Fatal(err)
	}
	ready, err := s.versions.Find(ctx, version.ID)
	if err != nil {
		t.Fatal(err)
	}
	if ready.Status != domain.VersionStatusReady || ready.Media != media || ready.ReadyAt == nil || !reflect.DeepEqual(ready.Waveform, waveform) {
		t.Fatalf("unexpected ready version: %+v", ready)
	}
}

func TestMarkFailedKeepsTheReason(t *testing.T) {
	s := newStore(t)
	ctx := context.Background()
	version, _ := s.versions.Create(ctx, s.project(t).ID, 1)
	if err := s.versions.MarkFailed(ctx, version.ID, "El video dura más de 10 minutos."); err != nil {
		t.Fatal(err)
	}
	failed, _ := s.versions.Find(ctx, version.ID)
	if failed.Status != domain.VersionStatusFailed || failed.Failure != "El video dura más de 10 minutos." {
		t.Fatalf("got %+v", failed)
	}
}

func TestAFailedVersionDoesNotConsumeItsNumber(t *testing.T) {
	s := newStore(t)
	ctx := context.Background()
	project := s.project(t)
	failed, _ := s.versions.Create(ctx, project.ID, 1)
	if err := s.versions.MarkFailed(ctx, failed.ID, "dañado"); err != nil {
		t.Fatal(err)
	}
	replacement, err := s.versions.Create(ctx, project.ID, 1)
	if err != nil {
		t.Fatalf("the number is free again: %v", err)
	}
	if _, err := s.versions.Create(ctx, project.ID, 1); err == nil {
		t.Fatal("two versions that did not fail cannot share a number")
	}
	byNumber, err := s.versions.FindByNumber(ctx, project.ID, 1)
	if err != nil || byNumber.ID != replacement.ID {
		t.Fatalf("the version that did not fail wins: %+v %v", byNumber, err)
	}
	if err := s.versions.MarkFailed(ctx, replacement.ID, "otra vez"); err != nil {
		t.Fatal(err)
	}
	byNumber, err = s.versions.FindByNumber(ctx, project.ID, 1)
	if err != nil || byNumber.ID != replacement.ID {
		t.Fatalf("among failed ones the newest is returned: %+v %v", byNumber, err)
	}
}

func TestVersionLookupsAndListings(t *testing.T) {
	s := newStore(t)
	ctx := context.Background()
	first, second := s.project(t), s.project(t)
	v1 := s.readyVersion(t, first.ID, 1)
	v2 := s.readyVersion(t, first.ID, 2)
	other, _ := s.versions.Create(ctx, second.ID, 1)

	listed, err := s.versions.ListByProject(ctx, first.ID)
	if err != nil || len(listed) != 2 || listed[0].ID != v1.ID || listed[1].ID != v2.ID {
		t.Fatalf("by project: %+v %v", listed, err)
	}
	many, err := s.versions.ListByProjects(ctx, []int64{second.ID, first.ID})
	if err != nil || len(many) != 3 || many[0].ID != v1.ID || many[2].ID != other.ID {
		t.Fatalf("by projects: %+v %v", many, err)
	}
	if none, err := s.versions.ListByProjects(ctx, nil); err != nil || len(none) != 0 {
		t.Fatalf("no projects: %+v %v", none, err)
	}
	processing, err := s.versions.ListByStatus(ctx, domain.VersionStatusProcessing)
	if err != nil || len(processing) != 1 || processing[0].ID != other.ID {
		t.Fatalf("by status: %+v %v", processing, err)
	}
	locked, err := s.versions.FindForUpdate(ctx, v1.ID)
	if err != nil || locked.ID != v1.ID {
		t.Fatalf("for update: %+v %v", locked, err)
	}
	if _, err := s.versions.FindByNumber(ctx, first.ID, 9); !errors.Is(err, domain.ErrVersionNotFound) {
		t.Fatalf("by number: %v", err)
	}
	if _, err := s.versions.Find(ctx, 9999); !errors.Is(err, domain.ErrVersionNotFound) {
		t.Fatalf("find: %v", err)
	}
	if _, err := s.versions.FindForUpdate(ctx, 9999); !errors.Is(err, domain.ErrVersionNotFound) {
		t.Fatalf("for update: %v", err)
	}
}

func TestDecisionAndTasksStatus(t *testing.T) {
	s := newStore(t)
	ctx := context.Background()
	version := s.readyVersion(t, s.project(t).ID, 1)
	if err := s.versions.Decide(ctx, version.ID, domain.DecisionChangesRequested, "Lucía Rojas"); err != nil {
		t.Fatal(err)
	}
	if err := s.versions.UpdateTasksStatus(ctx, version.ID, domain.TasksStatusGenerating); err != nil {
		t.Fatal(err)
	}
	decided, _ := s.versions.Find(ctx, version.ID)
	if decided.Decision != domain.DecisionChangesRequested || decided.DecidedBy != "Lucía Rojas" || decided.DecidedAt == nil || decided.TasksStatus != domain.TasksStatusGenerating {
		t.Fatalf("got %+v", decided)
	}
	generating, err := s.versions.ListByTasksStatus(ctx, domain.TasksStatusGenerating)
	if err != nil || len(generating) != 1 || generating[0].ID != version.ID {
		t.Fatalf("by tasks status: %+v %v", generating, err)
	}
	if err := s.versions.UpdateTasksStatus(ctx, version.ID, domain.TasksStatusNone); err != nil {
		t.Fatal(err)
	}
	cleared, _ := s.versions.Find(ctx, version.ID)
	if cleared.TasksStatus != domain.TasksStatusNone {
		t.Fatalf("none clears the status: %+v", cleared)
	}
}

func TestChangingAMissingVersionIsNotFound(t *testing.T) {
	s := newStore(t)
	ctx := context.Background()
	media := domain.VersionMedia{}
	for name, err := range map[string]error{
		"ready":  s.versions.MarkReady(ctx, 9999, media, domain.FlatWaveform()),
		"failed": s.versions.MarkFailed(ctx, 9999, "x"),
		"decide": s.versions.Decide(ctx, 9999, domain.DecisionApproved, "x"),
		"tasks":  s.versions.UpdateTasksStatus(ctx, 9999, domain.TasksStatusReady),
	} {
		if !errors.Is(err, domain.ErrVersionNotFound) {
			t.Fatalf("%s: %v", name, err)
		}
	}
}

func TestVersionOperationsReportDatabaseFailures(t *testing.T) {
	s := newStore(t)
	cancelled, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := s.versions.ListByProject(cancelled, 1); err == nil {
		t.Fatal("list")
	}
	if _, err := s.versions.Find(cancelled, 1); err == nil || errors.Is(err, domain.ErrVersionNotFound) {
		t.Fatalf("find: %v", err)
	}
	if err := s.versions.MarkFailed(cancelled, 1, "x"); err == nil || errors.Is(err, domain.ErrVersionNotFound) {
		t.Fatalf("mark failed: %v", err)
	}
	if _, err := s.versions.Create(context.Background(), 9999, 1); err == nil {
		t.Fatal("a version needs a project")
	}
	if err := s.versions.MarkReady(cancelled, 1, domain.VersionMedia{}, []float64{0}); err == nil {
		t.Fatal("ready")
	}
}
