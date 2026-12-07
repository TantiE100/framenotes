package rest

import "framenotes/api/internal/platform/httpx"

type Handlers struct {
	Health    *HealthHandler
	Ready     *ReadyHandler
	Auth      *AuthHandler
	Project   *ProjectHandler
	Version   *VersionHandler
	Comment   *CommentHandler
	Task      *TaskHandler
	Assistant *AssistantHandler
}

func RegisterRoutes(router *httpx.Router, access Access, h Handlers) {
	router.Get("/health", h.Health.Get, access.probe)
	router.Get("/ready", h.Ready.Get, access.probe)

	router.Route("/auth", func(auth *httpx.Router) {
		auth.Post("/login", h.Auth.Login, access.public)
		auth.Post("/logout", h.Auth.Logout, access.public)
		auth.Get("/me", h.Auth.Me, access.editor)
	})

	router.Get("/projects", h.Project.List, access.editor)
	router.Post("/projects", h.Project.Create, access.editor)

	router.Route("/projects/{id}", func(project *httpx.Router) {
		registerShared(project, h, access.editorProject, access.assistant)
		project.Post("/versions", h.Version.Upload, access.editorProject)
		project.Post("/versions/{number}/tasks/retry", h.Task.Retry, access.editorProject)
	})

	router.Route("/reviews/{token}", func(review *httpx.Router) {
		registerShared(review, h, access.review, access.assistant)
		review.Post("/versions/{number}/comments", h.Comment.Create, access.review)
		review.Put("/versions/{number}/comments/{commentId}", h.Comment.Update, access.review)
		review.Delete("/versions/{number}/comments/{commentId}", h.Comment.Delete, access.review)
		review.Post("/versions/{number}/decision", h.Version.Decide, access.review)
		review.Put("/versions/{number}/tasks/{taskId}/confirmation", h.Task.Confirm, access.review)
	})
}

func registerShared(base *httpx.Router, h Handlers, access httpx.Access, assistant httpx.Middleware) {
	base.Get("/", h.Project.Detail, access)
	base.Get("/versions/{number}", h.Version.Detail, access)
	base.Get("/versions/{number}/video", h.Version.Video, access)
	base.Get("/versions/{number}/poster", h.Version.Poster, access)
	base.Get("/versions/{number}/subtitles", h.Version.Subtitles, access)
	base.Get("/versions/{number}/transcript", h.Version.Transcript, access)
	base.Get("/versions/{number}/comments", h.Comment.List, access)
	base.Get("/versions/{number}/tasks", h.Task.Board, access)
	base.Post("/versions/{number}/tasks/{taskId}/verification/retry", h.Task.RetryVerification, access)
	base.Get("/versions/{number}/tasks/{taskId}/frames/{side}", h.Task.Frame, access)
	base.Post("/assistant", h.Assistant.Ask, append(access[:len(access):len(access)], assistant))
}
