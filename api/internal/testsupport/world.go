package testsupport

import (
	"context"
	"fmt"

	"framenotes/api/internal/domain"
)

type World struct {
	Transactor    *Transactor
	Editors       *Editors
	Sessions      *Sessions
	Hasher        *Hasher
	Projects      *Projects
	Versions      *Versions
	Comments      *Comments
	Tasks         *Tasks
	Verifications *Verifications
	Transcripts   *Transcripts
	Media         *Media
	Processor     *Processor
	Transcriber   *Transcriber
	Writer        *Writer
	Verifier      *Verifier
	Assistant     *Assistant
	Queue         *Queue
}

func NewWorld() *World {
	versions, tasks, media := NewVersions(), NewTasks(), NewMedia()
	return &World{
		Transactor:    &Transactor{},
		Editors:       NewEditors(),
		Sessions:      NewSessions(),
		Hasher:        &Hasher{},
		Projects:      NewProjects(),
		Versions:      versions,
		Comments:      NewComments(versions),
		Tasks:         tasks,
		Verifications: NewVerifications(tasks),
		Transcripts:   NewTranscripts(),
		Media:         media,
		Processor:     NewProcessor(media),
		Transcriber:   NewTranscriber(media),
		Writer:        NewWriter(),
		Verifier:      NewVerifier(),
		Assistant:     NewAssistant(),
		Queue:         NewQueue(),
	}
}

func EditorAccess(projectID int64) domain.ProjectAccess {
	return domain.ProjectAccess{ProjectID: projectID, Actor: domain.Actor{Kind: domain.ActorKindEditor, EditorID: 1}}
}

func ReviewerAccess(projectID int64) domain.ProjectAccess {
	return domain.ProjectAccess{ProjectID: projectID, Actor: domain.Actor{Kind: domain.ActorKindReviewer}}
}

func (w *World) Project(name string) domain.Project {
	return w.Projects.Add(domain.Project{Name: name, Client: "Andina Films", ReviewToken: fmt.Sprintf("token-%s", name), CreatedBy: 1})
}

func (w *World) ReadyVersion(projectID int64, number int) domain.Version {
	ready := Now()
	version := w.Versions.Add(domain.Version{
		ProjectID: projectID, Number: number, Status: domain.VersionStatusReady, ReadyAt: &ready,
		Media:    domain.VersionMedia{DurationMs: 10000, FrameRate: domain.FrameRate{Num: 30, Den: 1}, Width: 1920, Height: 1080, HasAudio: true},
		Waveform: domain.FlatWaveform(),
	})
	w.Media.Put(w.Media.VideoPath(version.ID), []byte("video"))
	w.Media.Put(w.Media.PosterPath(version.ID), []byte("poster"))
	return version
}

func (w *World) Decided(version domain.Version, decision domain.Decision, tasks domain.TasksStatus) domain.Version {
	ctx := context.Background()
	if err := w.Versions.Decide(ctx, version.ID, decision, "Lucía Rojas"); err != nil {
		panic(err)
	}
	if err := w.Versions.UpdateTasksStatus(ctx, version.ID, tasks); err != nil {
		panic(err)
	}
	decided, err := w.Versions.Find(ctx, version.ID)
	if err != nil {
		panic(err)
	}
	return decided
}

func (w *World) Comment(versionID int64, frame int, body string) domain.Comment {
	return w.Comments.Add(domain.Comment{VersionID: versionID, Frame: frame, Author: "Lucía Rojas", Body: body})
}

func (w *World) Task(projectID, versionID int64, title string, atMs int64, comments ...domain.Comment) domain.Task {
	ids := make([]int64, len(comments))
	for i, comment := range comments {
		ids[i] = comment.ID
	}
	return w.Tasks.Add(domain.Task{ProjectID: projectID, VersionID: versionID, Title: title, AtMs: atMs, CommentIDs: ids})
}
