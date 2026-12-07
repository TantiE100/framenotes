package rest

import (
	"net/http"
	"strconv"

	"framenotes/api/internal/application/asset"
	"framenotes/api/internal/domain"
	"framenotes/api/internal/platform/httpx"
)

func (a *API) listImages(w http.ResponseWriter, r *http.Request) error {
	id, err := a.presentationID(r)
	if err != nil {
		return err
	}
	if _, err := a.Presentations.Find(r.Context(), accountID(r), id); err != nil {
		return err
	}
	assets, err := a.Assets.List(r.Context(), id)
	if err != nil {
		return err
	}
	items := make([]assetDTO, len(assets))
	for index, item := range assets {
		items[index] = assetOf(item)
	}
	return httpx.Items(w, items)
}

func (a *API) attachImage(w http.ResponseWriter, r *http.Request) error {
	id, err := a.presentationID(r)
	if err != nil {
		return err
	}
	var input attachInput
	if err := httpx.DecodeJSON(r, &input); err != nil {
		return err
	}
	found, err := a.Presentations.Find(r.Context(), accountID(r), id)
	if err != nil {
		return err
	}
	file, err := a.Uploads.Find(r.Context(), accountID(r), input.UploadID)
	if err != nil {
		return err
	}
	created, err := a.Assets.Attach(r.Context(), found, file)
	if err != nil {
		return err
	}
	if err := a.Uploads.Consume(r.Context(), file); err != nil {
		return err
	}
	return httpx.Created(w, location("presentations", idPath(id), "images", idPath(created.ID)), assetOf(created))
}

func sendImage(w http.ResponseWriter, file asset.File) error {
	w.Header().Set("Content-Type", file.Asset.MediaType)
	w.Header().Set("Content-Length", strconv.Itoa(len(file.Data)))
	w.Header().Set("Cache-Control", "private, max-age=3600")
	_, err := w.Write(file.Data)
	return err
}

func (a *API) getImage(w http.ResponseWriter, r *http.Request) error {
	id, err := a.presentationID(r)
	if err != nil {
		return err
	}
	assetID, err := httpx.PathInt(r, "assetId", domain.ErrAssetNotFound)
	if err != nil {
		return err
	}
	if _, err := a.Presentations.Find(r.Context(), accountID(r), id); err != nil {
		return err
	}
	file, err := a.Assets.Open(r.Context(), id, assetID)
	if err != nil {
		return err
	}
	return sendImage(w, file)
}

type exportInput struct {
	Format string `json:"format"`
}

func (a *API) createExport(w http.ResponseWriter, r *http.Request) error {
	id, err := a.presentationID(r)
	if err != nil {
		return err
	}
	var input exportInput
	if err := httpx.DecodeJSON(r, &input); err != nil {
		return err
	}
	found, err := a.Presentations.Find(r.Context(), accountID(r), id)
	if err != nil {
		return err
	}
	created, err := a.Exports.Create(r.Context(), found, domain.ExportFormat(input.Format))
	if err != nil {
		return err
	}
	w.Header().Set("Location", location("presentations", idPath(id), "exports", idPath(created.ID)))
	return httpx.JSON(w, http.StatusAccepted, exportOf(created))
}

func (a *API) exportID(r *http.Request) (int64, error) {
	return httpx.PathInt(r, "exportId", domain.ErrExportNotFound)
}

func (a *API) getExport(w http.ResponseWriter, r *http.Request) error {
	id, err := a.presentationID(r)
	if err != nil {
		return err
	}
	exportID, err := a.exportID(r)
	if err != nil {
		return err
	}
	if _, err := a.Presentations.Find(r.Context(), accountID(r), id); err != nil {
		return err
	}
	found, err := a.Exports.Find(r.Context(), id, exportID)
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, exportOf(found))
}

func (a *API) downloadExport(w http.ResponseWriter, r *http.Request) error {
	id, err := a.presentationID(r)
	if err != nil {
		return err
	}
	exportID, err := a.exportID(r)
	if err != nil {
		return err
	}
	if _, err := a.Presentations.Find(r.Context(), accountID(r), id); err != nil {
		return err
	}
	file, err := a.Exports.Download(r.Context(), id, exportID)
	if err != nil {
		return err
	}
	w.Header().Set("Content-Type", file.Export.Format.MediaType())
	w.Header().Set("Content-Disposition", contentDisposition(file.Export.FileName))
	w.Header().Set("Content-Length", strconv.Itoa(len(file.Data)))
	_, err = w.Write(file.Data)
	return err
}

func contentDisposition(name string) string {
	return "attachment; filename*=UTF-8''" + urlEscape(name)
}
