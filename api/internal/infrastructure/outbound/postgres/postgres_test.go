package postgres_test

import (
	"context"
	"testing"

	"framenotes/api/internal/domain"
	"framenotes/api/internal/infrastructure/outbound/postgres"
	"framenotes/api/internal/platform/database"
	"framenotes/api/internal/platform/database/databasetest"
	"framenotes/api/internal/testsupport"
)

type store struct {
	db            *database.DB
	editors       *postgres.EditorRepository
	sessions      *postgres.SessionRepository
	projects      *postgres.ProjectRepository
	versions      *postgres.VersionRepository
	comments      *postgres.CommentRepository
	tasks         *postgres.TaskRepository
	verifications *postgres.VerificationRepository
	transcripts   *postgres.TranscriptRepository
	editorID      int64
}

func newStore(t *testing.T) *store {
	t.Helper()
	db := databasetest.NewDB(t)
	return &store{
		db:            db,
		editors:       postgres.NewEditorRepository(db),
		sessions:      postgres.NewSessionRepository(db),
		projects:      postgres.NewProjectRepository(db),
		versions:      postgres.NewVersionRepository(db),
		comments:      postgres.NewCommentRepository(db),
		tasks:         postgres.NewTaskRepository(db),
		verifications: postgres.NewVerificationRepository(db),
		transcripts:   postgres.NewTranscriptRepository(db),
		editorID:      testsupport.CreateEditor(t, db, "owner@framenotes.local"),
	}
}

var token int

func (s *store) project(t *testing.T) domain.Project {
	t.Helper()
	token++
	project, err := s.projects.Create(context.Background(), domain.ProjectDraft{Name: "Spot", Client: "Andina Films"}, "token-"+string(rune('a'+token)), s.editorID)
	if err != nil {
		t.Fatalf("create project: %v", err)
	}
	return project
}

func (s *store) readyVersion(t *testing.T, projectID int64, number int) domain.Version {
	t.Helper()
	ctx := context.Background()
	version, err := s.versions.Create(ctx, projectID, number)
	if err != nil {
		t.Fatalf("create version: %v", err)
	}
	media := domain.VersionMedia{DurationMs: 10000, FrameRate: domain.FrameRate{Num: 30, Den: 1}, Width: 1920, Height: 1080, HasAudio: true}
	if err := s.versions.MarkReady(ctx, version.ID, media, domain.FlatWaveform()); err != nil {
		t.Fatalf("mark ready: %v", err)
	}
	version, err = s.versions.Find(ctx, version.ID)
	if err != nil {
		t.Fatal(err)
	}
	return version
}

func (s *store) comment(t *testing.T, versionID int64, frame int) domain.Comment {
	t.Helper()
	comment, err := s.comments.Create(context.Background(), versionID, domain.CommentDraft{Frame: frame, Author: "Lucía Rojas", Body: "Cambia esto"})
	if err != nil {
		t.Fatalf("create comment: %v", err)
	}
	return comment
}
