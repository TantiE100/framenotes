package upload

import (
	"bytes"
	"context"
	"errors"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"path"
	"strings"
	"time"

	"framenotes/api/internal/domain"
	"framenotes/api/internal/domain/ports"
)

const headBytes = 4096

type Service struct {
	uploads ports.UploadRepository
	store   ports.FileStore
	pdf     ports.PDFReader
	docx    ports.DOCXReader
	sheets  ports.SpreadsheetReader
	pptx    ports.PresentationReader
	now     func() time.Time
}

func New(uploads ports.UploadRepository, store ports.FileStore, pdf ports.PDFReader, docx ports.DOCXReader, sheets ports.SpreadsheetReader, pptx ports.PresentationReader, now func() time.Time) *Service {
	return &Service{uploads: uploads, store: store, pdf: pdf, docx: docx, sheets: sheets, pptx: pptx, now: now}
}

func cleanName(name string) string {
	base := strings.TrimSpace(path.Base(strings.ReplaceAll(name, "\\", "/")))
	if base == "." || base == "/" {
		return ""
	}
	runes := []rune(base)
	if len(runes) > 200 {
		extension := path.Ext(base)
		keep := 200 - len([]rune(extension))
		base = string(runes[:keep]) + extension
	}
	return base
}

func (s *Service) Create(ctx context.Context, accountID int64, fileName string, content io.Reader) (domain.Upload, error) {
	name := cleanName(fileName)
	if name == "" {
		return domain.Upload{}, domain.ErrFileRequired
	}
	kind, supported := domain.UploadKindOf(name)
	if !supported {
		return domain.Upload{}, domain.ErrFileUnsupported
	}
	saved, size, err := s.store.SaveUpload(ctx, content, domain.MaxBytesOf(kind))
	if err != nil {
		return domain.Upload{}, err
	}
	upload := domain.Upload{AccountID: accountID, Kind: kind, Name: name, MediaType: domain.MediaTypeOf(name), ByteSize: size, Path: saved, ExpiresAt: s.now().Add(domain.UploadLifetime)}
	if size == 0 {
		return s.discard(ctx, saved, domain.ErrFileUnreadable)
	}
	head, err := s.store.Head(ctx, saved, headBytes)
	if err != nil {
		return s.discard(ctx, saved, err)
	}
	if !domain.ContentMatches(name, head) {
		return s.discard(ctx, saved, domain.ErrFileUnreadable)
	}
	if err := s.inspect(ctx, &upload); err != nil {
		return s.discard(ctx, saved, err)
	}
	created, err := s.uploads.Create(ctx, upload)
	if err != nil {
		return s.discard(ctx, saved, err)
	}
	return created, nil
}

func (s *Service) discard(ctx context.Context, path string, cause error) (domain.Upload, error) {
	if err := s.store.Remove(ctx, path); err != nil {
		return domain.Upload{}, errors.Join(cause, err)
	}
	return domain.Upload{}, cause
}

func (s *Service) inspect(ctx context.Context, upload *domain.Upload) error {
	switch upload.Kind {
	case domain.UploadSource:
		return s.inspectSource(ctx, upload)
	case domain.UploadDataset:
		return s.inspectDataset(ctx, upload)
	case domain.UploadImage:
		return s.inspectImage(ctx, upload)
	}
	if _, err := s.pptx.Facts(ctx, upload.Path); err != nil {
		if domain.KindOf(err) != 0 {
			return err
		}
		return domain.ErrFileUnreadable
	}
	return nil
}

func (s *Service) inspectSource(ctx context.Context, upload *domain.Upload) error {
	switch domain.Extension(upload.Name) {
	case "pdf":
		document, err := s.pdf.PDF(ctx, upload.Path)
		if err != nil {
			return domain.ErrFileUnreadable
		}
		upload.Pages = document.PageCountPtr()
	case "docx":
		document, err := s.docx.DOCX(ctx, upload.Path)
		if err != nil {
			return domain.ErrFileUnreadable
		}
		upload.Pages = document.PageCountPtr()
	}
	return nil
}

func (s *Service) inspectDataset(ctx context.Context, upload *domain.Upload) error {
	raw, err := s.sheets.Sheets(ctx, upload.Path, domain.Extension(upload.Name))
	if err != nil || len(raw) == 0 {
		return domain.ErrFileUnreadable
	}
	infos := make([]domain.SheetInfo, 0, len(raw))
	for _, sheet := range raw {
		info := domain.InspectSheet(sheet)
		if info.Name == "" {
			info.Name = strings.TrimSuffix(upload.Name, path.Ext(upload.Name))
		}
		if info.Rows > domain.MaxDatasetRows {
			return domain.ErrTableTooManyRows
		}
		infos = append(infos, info)
	}
	upload.Sheets, upload.Suggested = infos, domain.SuggestedSheet(infos)
	return nil
}

func (s *Service) inspectImage(ctx context.Context, upload *domain.Upload) error {
	data, err := s.store.Read(ctx, upload.Path)
	if err != nil {
		return err
	}
	width, height, ok := imageSize(data)
	if !ok || width < 1 || height < 1 {
		return domain.ErrImageUnreadable
	}
	upload.Width, upload.Height = &width, &height
	return nil
}

func imageSize(data []byte) (int, int, bool) {
	if config, _, err := image.DecodeConfig(bytes.NewReader(data)); err == nil {
		return config.Width, config.Height, true
	}
	return domain.WebPSize(data)
}

func (s *Service) Find(ctx context.Context, accountID, id int64) (domain.Upload, error) {
	return s.uploads.Find(ctx, accountID, id)
}

func (s *Service) Delete(ctx context.Context, accountID, id int64) error {
	upload, err := s.uploads.Find(ctx, accountID, id)
	if err != nil {
		return err
	}
	if err := s.uploads.Delete(ctx, upload.ID); err != nil {
		return err
	}
	return s.store.Remove(ctx, upload.Path)
}

func (s *Service) Consume(ctx context.Context, upload domain.Upload) error {
	return s.uploads.Delete(ctx, upload.ID)
}

func (s *Service) CleanExpired(ctx context.Context) error {
	expired, err := s.uploads.Expired(ctx, s.now())
	if err != nil {
		return err
	}
	var failures []error
	for _, upload := range expired {
		if err := s.store.Remove(ctx, upload.Path); err != nil {
			failures = append(failures, err)
			continue
		}
		if err := s.uploads.Delete(ctx, upload.ID); err != nil {
			failures = append(failures, err)
		}
	}
	return errors.Join(failures...)
}
