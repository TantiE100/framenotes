package rest

import (
	"net/http"

	"framenotes/api/internal/application/presentation"
	"framenotes/api/internal/domain"
	"framenotes/api/internal/platform/failure"
	"framenotes/api/internal/platform/httpx"
)

const multipartOverhead = 1 << 20

var errNoFile = failure.Invalid("Adjunta un archivo.").WithField("file")

type uploadRefInput struct {
	UploadID int64   `json:"upload_id"`
	Sheet    *string `json:"sheet"`
}

func refsOf(items []uploadRefInput) []presentation.UploadRef {
	refs := make([]presentation.UploadRef, len(items))
	for index, item := range items {
		refs[index] = presentation.UploadRef{UploadID: item.UploadID, Sheet: item.Sheet}
	}
	return refs
}

func (a *API) createUpload(w http.ResponseWriter, r *http.Request) error {
	r.Body = http.MaxBytesReader(w, r.Body, domain.MaxTemplateBytes+multipartOverhead)
	reader, err := r.MultipartReader()
	if err != nil {
		return errNoFile
	}
	for {
		part, err := reader.NextPart()
		if err != nil {
			return errNoFile
		}
		if part.FormName() != "file" || part.FileName() == "" {
			continue
		}
		created, err := a.Uploads.Create(r.Context(), accountID(r), part.FileName(), part)
		if err != nil {
			return err
		}
		return httpx.Created(w, location("uploads", idPath(created.ID)), uploadOf(created))
	}
}

func (a *API) deleteUpload(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.PathInt(r, "uploadId", domain.ErrUploadNotFound)
	if err != nil {
		return err
	}
	if err := a.Uploads.Delete(r.Context(), accountID(r), id); err != nil {
		return err
	}
	return httpx.NoContent(w)
}
