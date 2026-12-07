package asset

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"image"
	_ "image/jpeg"
	_ "image/png"

	"framenotes/api/internal/domain"
	"framenotes/api/internal/domain/ports"
)

type Service struct {
	assets ports.AssetRepository
	store  ports.FileStore
}

func New(assets ports.AssetRepository, store ports.FileStore) *Service {
	return &Service{assets: assets, store: store}
}

func (s *Service) Attach(ctx context.Context, presentation domain.Presentation, upload domain.Upload) (domain.Asset, error) {
	if upload.Kind != domain.UploadImage {
		return domain.Asset{}, domain.ErrUploadKind
	}
	count, err := s.assets.Count(ctx, presentation.ID)
	if err != nil {
		return domain.Asset{}, err
	}
	if count >= domain.MaxImagesPerPresentation {
		return domain.Asset{}, domain.ErrImageLimit
	}
	data, err := s.store.Read(ctx, upload.Path)
	if err != nil {
		return domain.Asset{}, err
	}
	width, height, ok := Size(data)
	if !ok {
		return domain.Asset{}, domain.ErrImageUnreadable
	}
	sum := sha256.Sum256(data)
	path, err := s.store.Adopt(ctx, upload.Path, "assets", upload.ID, domain.Extension(upload.Name))
	if err != nil {
		return domain.Asset{}, err
	}
	presentationID := presentation.ID
	return s.assets.Create(ctx, domain.Asset{
		AccountID: presentation.AccountID, PresentationID: &presentationID, Kind: domain.AssetImage, Name: upload.Name, MediaType: upload.MediaType,
		Width: width, Height: height, ByteSize: int64(len(data)), SHA256: hex.EncodeToString(sum[:]), Path: path,
	})
}

func Size(data []byte) (int, int, bool) {
	if config, _, err := image.DecodeConfig(bytes.NewReader(data)); err == nil {
		return config.Width, config.Height, true
	}
	return domain.WebPSize(data)
}

type File struct {
	Asset domain.Asset
	Data  []byte
}

func (s *Service) Open(ctx context.Context, presentationID, id int64) (File, error) {
	asset, err := s.assets.Find(ctx, presentationID, id)
	if err != nil {
		return File{}, err
	}
	data, err := s.store.Read(ctx, asset.Path)
	if err != nil {
		return File{}, err
	}
	return File{Asset: asset, Data: data}, nil
}

func (s *Service) List(ctx context.Context, presentationID int64) ([]domain.Asset, error) {
	return s.assets.List(ctx, presentationID)
}

func (s *Service) Find(ctx context.Context, presentationID, id int64) (domain.Asset, error) {
	return s.assets.Find(ctx, presentationID, id)
}

func (s *Service) Bytes(ctx context.Context, asset domain.Asset) ([]byte, error) {
	return s.store.Read(ctx, asset.Path)
}
