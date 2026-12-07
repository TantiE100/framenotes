package rest

import (
	"context"
	"net/http"

	"framenotes/api/internal/application/dataset"
	"framenotes/api/internal/application/source"
	"framenotes/api/internal/domain"
	"framenotes/api/internal/platform/httpx"
)

type attachInput struct {
	UploadID int64 `json:"upload_id"`
}

type datasetInput struct {
	UploadID int64   `json:"upload_id"`
	Sheet    *string `json:"sheet"`
}

type columnTypeInput struct {
	Key  string `json:"key"`
	Type string `json:"type"`
}

type datasetPatchInput struct {
	Sheet       *string           `json:"sheet"`
	ColumnTypes []columnTypeInput `json:"column_types"`
}

type findingSlideInput struct {
	Revision int64 `json:"revision"`
	Position *int  `json:"position"`
}

type reviewItem struct {
	SlideID        int64    `json:"slide_id"`
	ElementID      string   `json:"element_id"`
	MissingColumns []string `json:"missing_columns"`
}

type datasetChangeDTO struct {
	Dataset      datasetDTO   `json:"dataset"`
	Recalculated int          `json:"recalculated"`
	NeedsReview  []reviewItem `json:"needs_review"`
	Revision     int64        `json:"revision"`
}

func datasetChangeOf(change dataset.Change) datasetChangeDTO {
	dto := datasetChangeDTO{Dataset: datasetOf(change.View), Recalculated: change.Recalculated, NeedsReview: []reviewItem{}, Revision: change.Revision}
	for _, pending := range change.NeedsReview {
		missing := pending.MissingColumns
		if missing == nil {
			missing = []string{}
		}
		dto.NeedsReview = append(dto.NeedsReview, reviewItem{SlideID: pending.SlideID, ElementID: pending.ElementID, MissingColumns: missing})
	}
	return dto
}

func (a *API) listSources(w http.ResponseWriter, r *http.Request) error {
	id, err := a.presentationID(r)
	if err != nil {
		return err
	}
	if _, err := a.Presentations.Find(r.Context(), accountID(r), id); err != nil {
		return err
	}
	views, err := a.Sources.List(r.Context(), id)
	if err != nil {
		return err
	}
	items := make([]sourceDTO, len(views))
	for index, view := range views {
		items[index] = sourceOf(view)
	}
	return httpx.Items(w, items)
}

func (a *API) attachSource(w http.ResponseWriter, r *http.Request) error {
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
	created, err := a.Sources.Attach(r.Context(), found, file)
	if err != nil {
		return err
	}
	if err := a.Uploads.Consume(r.Context(), file); err != nil {
		return err
	}
	a.Sources.Enqueue(r.Context(), created.ID)
	view, err := a.Sources.View(r.Context(), created)
	if err != nil {
		return err
	}
	return httpx.Created(w, location("presentations", idPath(id), "sources", idPath(created.ID)), sourceOf(view))
}

func (a *API) removeSource(w http.ResponseWriter, r *http.Request) error {
	id, err := a.presentationID(r)
	if err != nil {
		return err
	}
	sourceID, err := httpx.PathInt(r, "sourceId", domain.ErrSourceNotFound)
	if err != nil {
		return err
	}
	found, err := a.Presentations.Find(r.Context(), accountID(r), id)
	if err != nil {
		return err
	}
	if _, err := a.Sources.Remove(r.Context(), found, sourceID); err != nil {
		return err
	}
	return httpx.NoContent(w)
}

var _ = source.View{}

func (a *API) listDatasets(w http.ResponseWriter, r *http.Request) error {
	id, err := a.presentationID(r)
	if err != nil {
		return err
	}
	if _, err := a.Presentations.Find(r.Context(), accountID(r), id); err != nil {
		return err
	}
	views, err := a.Datasets.List(r.Context(), id)
	if err != nil {
		return err
	}
	items := make([]datasetDTO, len(views))
	for index, view := range views {
		items[index] = datasetOf(view)
	}
	return httpx.Items(w, items)
}

func (a *API) attachDataset(w http.ResponseWriter, r *http.Request) error {
	id, err := a.presentationID(r)
	if err != nil {
		return err
	}
	var input datasetInput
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
	created, err := a.Datasets.Attach(r.Context(), found, file, input.Sheet)
	if err != nil {
		return err
	}
	if err := a.Uploads.Consume(r.Context(), file); err != nil {
		return err
	}
	a.Datasets.EnqueueFindings(r.Context(), created.ID)
	view, err := a.Datasets.View(r.Context(), created)
	if err != nil {
		return err
	}
	return httpx.Created(w, location("presentations", idPath(id), "datasets", idPath(created.ID)), datasetOf(view))
}

func (a *API) datasetID(r *http.Request) (int64, error) {
	return httpx.PathInt(r, "datasetId", domain.ErrDatasetNotFound)
}

func (a *API) updateDataset(w http.ResponseWriter, r *http.Request) error {
	id, err := a.presentationID(r)
	if err != nil {
		return err
	}
	datasetID, err := a.datasetID(r)
	if err != nil {
		return err
	}
	var input datasetPatchInput
	if err := httpx.DecodeJSON(r, &input); err != nil {
		return err
	}
	found, err := a.Presentations.Find(r.Context(), accountID(r), id)
	if err != nil {
		return err
	}
	patch := make([]domain.ColumnTypePatch, len(input.ColumnTypes))
	for index, item := range input.ColumnTypes {
		patch[index] = domain.ColumnTypePatch{Key: item.Key, Type: domain.ColumnType(item.Type)}
	}
	change, err := a.Datasets.Patch(r.Context(), found, datasetID, found.Revision, input.Sheet, patch)
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, datasetChangeOf(change))
}

func (a *API) removeDataset(w http.ResponseWriter, r *http.Request) error {
	id, err := a.presentationID(r)
	if err != nil {
		return err
	}
	datasetID, err := a.datasetID(r)
	if err != nil {
		return err
	}
	found, err := a.Presentations.Find(r.Context(), accountID(r), id)
	if err != nil {
		return err
	}
	if _, err := a.Datasets.Remove(r.Context(), found, datasetID); err != nil {
		return err
	}
	return httpx.NoContent(w)
}

func (a *API) replaceDataset(w http.ResponseWriter, r *http.Request) error {
	id, err := a.presentationID(r)
	if err != nil {
		return err
	}
	datasetID, err := a.datasetID(r)
	if err != nil {
		return err
	}
	var input datasetInput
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
	change, err := a.Datasets.Replace(r.Context(), found, datasetID, found.Revision, file, input.Sheet)
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, datasetChangeOf(change))
}

func (a *API) findingToSlide(w http.ResponseWriter, r *http.Request) error {
	id, err := a.presentationID(r)
	if err != nil {
		return err
	}
	datasetID, err := a.datasetID(r)
	if err != nil {
		return err
	}
	var input findingSlideInput
	if err := httpx.DecodeJSON(r, &input); err != nil {
		return err
	}
	var slide domain.Slide
	var revision int64
	view, err := a.Presentations.Mutate(r.Context(), accountID(r), id, input.Revision, func(ctx context.Context, found domain.Presentation) error {
		var created error
		slide, revision, created = a.Datasets.ToSlide(ctx, found, datasetID, r.PathValue("findingId"), input.Revision, input.Position)
		return created
	})
	if err != nil {
		return err
	}
	return httpx.Created(w, location("presentations", idPath(id)), slideChangeDTO{Slide: wireSlide(slide), Revision: revision, Can: canOf(view.Can), UndoLabel: view.UndoLabel, RedoLabel: view.RedoLabel})
}
