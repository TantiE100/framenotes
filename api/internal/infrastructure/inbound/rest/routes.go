package rest

import (
	"net/http"

	"framenotes/api/internal/platform/httpx"
)

func NewRouter(dependencies Dependencies) http.Handler {
	api := &API{Dependencies: dependencies, access: newAccess(dependencies.Sessions)}
	router := httpx.NewRouter()
	router.TranslateErrors(TranslateFailures)
	api.register(router)
	return router.Handler()
}

func (a *API) register(router *httpx.Router) {
	probe, public, account, guest := a.access.probe, a.access.public, a.access.account, a.access.guest
	health := NewHealthHandler()
	ready := NewReadyHandler(a.Database)
	router.Get("/health", health.Get, probe)
	router.Get("/ready", ready.Get, probe)

	router.Post("/auth/signup", a.signup, public)
	router.Post("/auth/login", a.login, public)
	router.Post("/auth/logout", a.logout, public)
	router.Get("/auth/me", a.me, account)
	router.Get("/limits", a.limits, account)

	own := a.owned
	router.Get("/meetings", a.listMeetings, account)
	router.Post("/meetings", a.upload, a.access.upload)
	router.Get("/meetings/{id}", a.getMeeting, account)
	router.Patch("/meetings/{id}", a.renameMeeting, account)
	router.Delete("/meetings/{id}", a.deleteMeeting, account)
	router.Post("/meetings/{id}/retry", a.retryMeeting, account)
	router.Get("/meetings/{id}/media", a.media(own), account)
	router.Get("/meetings/{id}/poster", a.poster(own), account)
	router.Get("/meetings/{id}/subtitles", a.subtitles(own), account)
	router.Get("/meetings/{id}/transcript", a.transcript(own), account)
	router.Patch("/meetings/{id}/segments/{segmentId}", a.updateSegment, account)
	router.Get("/meetings/{id}/speakers", a.speakers(own, false), account)
	router.Post("/meetings/{id}/speakers", a.createSpeaker, account)
	router.Patch("/meetings/{id}/speakers/{speakerId}", a.renameSpeaker, account)
	router.Post("/meetings/{id}/speakers/{speakerId}/suggestions/{suggestionId}/accept", a.acceptSuggestion, account)
	router.Delete("/meetings/{id}/speakers/{speakerId}/suggestions/{suggestionId}", a.dismissSuggestion, account)
	router.Get("/meetings/{id}/scenes", a.scenes(own), account)
	router.Get("/meetings/{id}/scenes/{sceneId}/image", a.sceneImage(own, false), account)
	router.Get("/meetings/{id}/scenes/{sceneId}/thumbnail", a.sceneImage(own, true), account)
	router.Get("/meetings/{id}/notes", a.notes(own, false), account)
	router.Post("/meetings/{id}/notes/regenerate", a.regenerateNotes, account)
	router.Put("/meetings/{id}/share", a.shareMeeting, account)
	router.Post("/meetings/{id}/ask", a.askMeeting, a.access.ask)
	router.Get("/meetings/{id}/clips", a.listClips, account)
	router.Post("/meetings/{id}/clips", a.createClip, a.access.clip)
	router.Get("/meetings/{id}/clips/{clipId}", a.getClip, account)
	router.Delete("/meetings/{id}/clips/{clipId}", a.deleteClip, account)
	router.Get("/meetings/{id}/clips/{clipId}/video", a.clipVideo, account)
	router.Put("/meetings/{id}/clips/{clipId}/share", a.shareClip, account)

	router.Get("/tasks", a.listTasks, account)
	router.Get("/tasks/filters", a.taskFilters, account)
	router.Patch("/tasks/{taskId}", a.updateTask, account)
	router.Get("/search", a.searchLibrary, account)
	router.Post("/ask", a.askLibrary, a.access.ask)
	router.Get("/ask/suggestions", a.askSuggestions, account)

	shared := a.guestMeeting
	router.Get("/shared/meetings/{token}", a.sharedMeeting, guest)
	router.Get("/shared/meetings/{token}/media", a.media(shared), guest)
	router.Get("/shared/meetings/{token}/poster", a.poster(shared), guest)
	router.Get("/shared/meetings/{token}/subtitles", a.subtitles(shared), guest)
	router.Get("/shared/meetings/{token}/transcript", a.transcript(shared), guest)
	router.Get("/shared/meetings/{token}/speakers", a.speakers(shared, true), guest)
	router.Get("/shared/meetings/{token}/scenes", a.scenes(shared), guest)
	router.Get("/shared/meetings/{token}/scenes/{sceneId}/image", a.sceneImage(shared, false), guest)
	router.Get("/shared/meetings/{token}/scenes/{sceneId}/thumbnail", a.sceneImage(shared, true), guest)
	router.Get("/shared/meetings/{token}/notes", a.notes(shared, true), guest)
	router.Get("/shared/clips/{token}", a.sharedClip, guest)
	router.Get("/shared/clips/{token}/video", a.sharedClipVideo, guest)
}
