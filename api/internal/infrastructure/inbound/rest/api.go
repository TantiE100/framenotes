package rest

import (
	"context"
	"net/http"
	"strconv"

	"framenotes/api/internal/application/account"
	"framenotes/api/internal/application/agent"
	"framenotes/api/internal/application/asset"
	"framenotes/api/internal/application/dataset"
	"framenotes/api/internal/application/example"
	"framenotes/api/internal/application/export"
	"framenotes/api/internal/application/preference"
	"framenotes/api/internal/application/presentation"
	"framenotes/api/internal/application/shared"
	"framenotes/api/internal/application/source"
	"framenotes/api/internal/application/template"
	"framenotes/api/internal/application/upload"
	"framenotes/api/internal/platform/events"
	"framenotes/api/internal/platform/httpx"
	"framenotes/api/internal/platform/session"
)

type Pinger interface {
	Ping(ctx context.Context) error
}

type API struct {
	RelaxedLimits bool
	Pinger        Pinger
	Sessions      *session.Manager
	Accounts      *account.Service
	Uploads       *upload.Service
	Presentations *presentation.Service
	Agent         *agent.Service
	Hub           *events.Hub
	Sources       *source.Service
	Datasets      *dataset.Service
	Assets        *asset.Service
	Templates     *template.Service
	Preferences   *preference.Service
	Exports       *export.Service
	Shared        *shared.Service
	Examples      *example.Service
	access        access
}

func accountID(r *http.Request) int64 {
	return session.AccountID(r.Context())
}

func location(parts ...string) string {
	path := "/api"
	for _, part := range parts {
		path += "/" + part
	}
	return path
}

func idPath(id int64) string {
	return strconv.FormatInt(id, 10)
}

func (a *API) Handler() http.Handler {
	a.access = newAccess(a.Sessions, a.RelaxedLimits)
	router := httpx.NewRouter()
	router.TranslateErrors(TranslateFailures)
	acc := a.access
	router.Get("/health", a.health, acc.probe)
	router.Get("/ready", a.ready, acc.probe)
	router.Post("/auth/signup", a.signup, acc.public)
	router.Post("/auth/login", a.login, acc.public)
	router.Post("/auth/logout", a.logout, acc.account)
	router.Get("/auth/me", a.me, acc.account)
	router.Get("/limits", a.limits, acc.account)
	router.Post("/uploads", a.createUpload, acc.upload)
	router.Delete("/uploads/{uploadId}", a.deleteUpload, acc.account)

	router.Get("/presentations", a.listPresentations, acc.account)
	router.Post("/presentations", a.createPresentation, acc.run)
	router.Get("/presentations/{id}", a.getPresentation, acc.account)
	router.Patch("/presentations/{id}", a.renamePresentation, acc.account)
	router.Delete("/presentations/{id}", a.deletePresentation, acc.account)
	router.Post("/presentations/{id}/duplicate", a.duplicatePresentation, acc.account)
	router.Put("/presentations/{id}/template", a.applyTemplate, acc.account)
	router.Post("/presentations/{id}/template-copy", a.saveAsTemplate, acc.account)
	router.Put("/presentations/{id}/share", a.setShare, acc.account)
	router.Post("/presentations/{id}/slides/{slideId}/edits", a.editSlide, acc.account)
	router.Post("/presentations/{id}/slides/{slideId}/duplicate", a.duplicateSlide, acc.account)
	router.Delete("/presentations/{id}/slides/{slideId}", a.deleteSlide, acc.account)
	router.Put("/presentations/{id}/slides/order", a.reorderSlides, acc.account)
	router.Get("/presentations/{id}/revisions", a.listRevisions, acc.account)
	router.Post("/presentations/{id}/undo", a.undo, acc.account)
	router.Post("/presentations/{id}/redo", a.redo, acc.account)
	router.Post("/presentations/{id}/revisions/{revisionId}/restore", a.restoreRevision, acc.account)
	router.Post("/presentations/{id}/revisions/{revisionId}/revert", a.revertRevision, acc.account)
	router.Get("/presentations/{id}/messages", a.listMessages, acc.account)
	router.Post("/presentations/{id}/runs", a.startRun, acc.run)
	router.Get("/presentations/{id}/runs/{runId}", a.getRun, acc.account)
	router.Get("/presentations/{id}/runs/{runId}/events", a.streamRun, acc.account)
	router.Post("/presentations/{id}/runs/{runId}/cancel", a.cancelRun, acc.account)
	router.Post("/presentations/{id}/runs/{runId}/retry", a.retryRun, acc.run)
	router.Post("/presentations/{id}/runs/{runId}/confirm", a.confirmRun, acc.run)
	router.Post("/presentations/{id}/offers/{offerId}/accept", a.acceptOffer, acc.account)
	router.Post("/presentations/{id}/offers/{offerId}/dismiss", a.dismissOffer, acc.account)
	router.Get("/presentations/{id}/sources", a.listSources, acc.account)
	router.Post("/presentations/{id}/sources", a.attachSource, acc.account)
	router.Delete("/presentations/{id}/sources/{sourceId}", a.removeSource, acc.account)
	router.Get("/presentations/{id}/datasets", a.listDatasets, acc.account)
	router.Post("/presentations/{id}/datasets", a.attachDataset, acc.account)
	router.Patch("/presentations/{id}/datasets/{datasetId}", a.updateDataset, acc.account)
	router.Delete("/presentations/{id}/datasets/{datasetId}", a.removeDataset, acc.account)
	router.Put("/presentations/{id}/datasets/{datasetId}/file", a.replaceDataset, acc.account)
	router.Post("/presentations/{id}/datasets/{datasetId}/findings/{findingId}/slide", a.findingToSlide, acc.account)
	router.Get("/presentations/{id}/images", a.listImages, acc.account)
	router.Post("/presentations/{id}/images", a.attachImage, acc.account)
	router.Get("/presentations/{id}/images/{assetId}", a.getImage, acc.account)
	router.Post("/presentations/{id}/exports", a.createExport, acc.export)
	router.Get("/presentations/{id}/exports/{exportId}", a.getExport, acc.account)
	router.Get("/presentations/{id}/exports/{exportId}/file", a.downloadExport, acc.account)

	router.Get("/templates", a.listTemplates, acc.account)
	router.Post("/templates", a.importTemplate, acc.account)
	router.Get("/templates/{templateId}", a.getTemplate, acc.account)
	router.Patch("/templates/{templateId}", a.renameTemplate, acc.account)
	router.Delete("/templates/{templateId}", a.deleteTemplate, acc.account)
	router.Get("/templates/{templateId}/logo", a.templateLogo, acc.account)
	router.Get("/preferences", a.listPreferences, acc.account)
	router.Post("/preferences", a.createPreference, acc.account)
	router.Put("/preferences/favorite-template", a.setFavorite, acc.account)
	router.Patch("/preferences/{preferenceId}", a.updatePreference, acc.account)
	router.Delete("/preferences/{preferenceId}", a.deletePreference, acc.account)
	router.Get("/examples", a.listExamples, acc.account)
	router.Get("/examples/{key}", a.getExample, acc.account)
	router.Post("/examples/{key}/copy", a.copyExample, acc.account)

	router.Get("/shared/{token}", a.getShared, acc.guest)
	router.Get("/shared/{token}/images/{assetId}", a.getSharedImage, acc.guest)
	return router.Handler()
}
