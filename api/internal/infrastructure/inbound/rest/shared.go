package rest

import (
	"net/http"

	"framenotes/api/internal/domain"
	"framenotes/api/internal/infrastructure/wire"
	"framenotes/api/internal/platform/httpx"
)

type sharedDTO struct {
	Title     string       `json:"title"`
	Theme     wire.Theme   `json:"theme"`
	Slides    []wire.Slide `json:"slides"`
	UpdatedAt string       `json:"updated_at"`
}

func (a *API) getShared(w http.ResponseWriter, r *http.Request) error {
	view, err := a.Shared.Get(r.Context(), r.PathValue("token"))
	if err != nil {
		return err
	}
	slides := make([]wire.Slide, len(view.Slides))
	for index, slide := range view.Slides {
		slides[index] = wire.GuestSlide(slide)
	}
	p := view.Presentation
	return httpx.JSON(w, http.StatusOK, sharedDTO{Title: p.Title, Theme: wire.ThemeFrom(p.Theme), Slides: slides, UpdatedAt: stamp(p.UpdatedAt)})
}

func (a *API) getSharedImage(w http.ResponseWriter, r *http.Request) error {
	assetID, err := httpx.PathInt(r, "assetId", domain.ErrAssetNotFound)
	if err != nil {
		return err
	}
	file, err := a.Shared.Image(r.Context(), r.PathValue("token"), assetID)
	if err != nil {
		return err
	}
	return sendImage(w, file)
}
