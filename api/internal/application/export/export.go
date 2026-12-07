package export

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"framenotes/api/internal/application/asset"
	"framenotes/api/internal/domain"
	"framenotes/api/internal/domain/ports"
)

type Service struct {
	Presentations ports.PresentationRepository
	Slides        ports.SlideRepository
	Accounts      ports.AccountRepository
	Exports       ports.ExportRepository
	Assets        *asset.Service
	Store         ports.FileStore
	Renderer      ports.Renderer
	Jobs          ports.JobQueue
	Now           func() time.Time
}

func (s *Service) Create(ctx context.Context, presentation domain.Presentation, format domain.ExportFormat) (domain.Export, error) {
	if !format.Valid() {
		return domain.Export{}, domain.ErrExportFormat
	}
	created, err := s.Exports.Create(ctx, domain.Export{PresentationID: presentation.ID, Revision: presentation.Revision, Format: format, Status: domain.ExportQueued, FileName: domain.ExportFileName(presentation.Title, format)})
	if err != nil {
		return domain.Export{}, err
	}
	s.Jobs.Enqueue(ctx, domain.Job{Kind: domain.JobKindExport, ID: created.ID})
	return created, nil
}

func (s *Service) Find(ctx context.Context, presentationID, id int64) (domain.Export, error) {
	return s.Exports.Find(ctx, presentationID, id)
}

func (s *Service) Render(ctx context.Context, id int64) error {
	export, err := s.Exports.FindByID(ctx, id)
	if err != nil {
		return err
	}
	if export.Status == domain.ExportReady || export.Status == domain.ExportFailed {
		return nil
	}
	export.Status = domain.ExportRendering
	if err := s.Exports.Update(ctx, export); err != nil {
		return err
	}
	data, err := s.render(ctx, export)
	now := s.Now()
	export.FinishedAt = &now
	if err != nil {
		slog.ErrorContext(ctx, "export failed", "export", export.ID, "error", err)
		message := "No pudimos generar el archivo. Intenta de nuevo."
		export.Status, export.Failure = domain.ExportFailed, &message
		return s.Exports.Update(ctx, export)
	}
	path, err := s.Store.Write(ctx, "exports", export.ID, string(export.Format), data)
	if err != nil {
		return err
	}
	size, expires := int64(len(data)), now.Add(domain.ExportLifetime)
	export.Status, export.Path, export.ByteSize, export.ExpiresAt = domain.ExportReady, path, &size, &expires
	return s.Exports.Update(ctx, export)
}

func (s *Service) render(ctx context.Context, export domain.Export) ([]byte, error) {
	presentation, err := s.Presentations.FindByID(ctx, export.PresentationID)
	if err != nil {
		return nil, err
	}
	account, err := s.Accounts.Find(ctx, presentation.AccountID)
	if err != nil {
		return nil, err
	}
	slides, err := s.Slides.List(ctx, presentation.ID)
	if err != nil {
		return nil, err
	}
	images := map[int64]ports.RenderImage{}
	ids := domain.ImageAssetIDs(slides, presentation.Theme)
	for _, id := range ids {
		found, err := s.Assets.Find(ctx, presentation.ID, id)
		if err != nil {
			return nil, err
		}
		data, err := s.Assets.Bytes(ctx, found)
		if err != nil {
			return nil, err
		}
		images[id] = ports.RenderImage{MediaType: found.MediaType, Data: data}
	}
	return s.Renderer.Render(ctx, ports.RenderDocument{Format: export.Format, Title: presentation.Title, Author: account.Name, Theme: presentation.Theme, Slides: slides, Images: images})
}

type File struct {
	Export domain.Export
	Data   []byte
}

func (s *Service) Download(ctx context.Context, presentationID, id int64) (File, error) {
	export, err := s.Exports.Find(ctx, presentationID, id)
	if err != nil {
		return File{}, err
	}
	switch {
	case export.Status != domain.ExportReady:
		return File{}, domain.ErrExportNotReady
	case export.ExpiresAt != nil && !export.ExpiresAt.After(s.Now()):
		return File{}, domain.ErrExportExpired
	}
	data, err := s.Store.Read(ctx, export.Path)
	if err != nil {
		return File{}, err
	}
	return File{Export: export, Data: data}, nil
}

func (s *Service) Pending(ctx context.Context) ([]int64, error) {
	return s.Exports.Pending(ctx)
}

func (s *Service) CleanExpired(ctx context.Context) error {
	expired, err := s.Exports.Expired(ctx, s.Now())
	if err != nil {
		return err
	}
	ids := make([]int64, 0, len(expired))
	var failures []error
	for _, export := range expired {
		if export.Path != "" {
			if err := s.Store.Remove(ctx, export.Path); err != nil {
				failures = append(failures, err)
				continue
			}
		}
		ids = append(ids, export.ID)
	}
	if err := s.Exports.DeleteExpired(ctx, ids); err != nil {
		failures = append(failures, err)
	}
	return errors.Join(failures...)
}
