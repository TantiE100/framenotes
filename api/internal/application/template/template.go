package template

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"

	"framenotes/api/internal/application/asset"
	"framenotes/api/internal/application/editing"
	"framenotes/api/internal/domain"
	"framenotes/api/internal/domain/ports"
)

type Service struct {
	templates        ports.TemplateRepository
	assets           ports.AssetRepository
	accounts         ports.AccountRepository
	store            ports.FileStore
	pptx             ports.PresentationReader
	editing          *editing.Service
	presentationRepo ports.PresentationRepository
}

func New(templates ports.TemplateRepository, assets ports.AssetRepository, accounts ports.AccountRepository, store ports.FileStore, pptx ports.PresentationReader, presentations ports.PresentationRepository, editor *editing.Service) *Service {
	return &Service{templates: templates, assets: assets, accounts: accounts, store: store, pptx: pptx, presentationRepo: presentations, editing: editor}
}

func (s *Service) SyncBuiltin(ctx context.Context) error {
	for _, builtin := range domain.BuiltinTemplates() {
		if err := s.templates.SyncBuiltin(ctx, builtin); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) List(ctx context.Context, accountID int64) ([]domain.Template, error) {
	return s.templates.List(ctx, accountID)
}

func (s *Service) Get(ctx context.Context, accountID, id int64) (domain.Template, error) {
	return s.templates.Find(ctx, accountID, id)
}

func (s *Service) own(ctx context.Context, accountID, id int64) (domain.Template, error) {
	template, err := s.templates.Find(ctx, accountID, id)
	if err != nil {
		return domain.Template{}, err
	}
	if !template.Own() {
		return domain.Template{}, domain.ErrBuiltinTemplate
	}
	return template, nil
}

func (s *Service) Rename(ctx context.Context, accountID, id int64, name string) (domain.Template, error) {
	name, err := domain.NormalizeTemplateName(name)
	if err != nil {
		return domain.Template{}, err
	}
	if _, err := s.own(ctx, accountID, id); err != nil {
		return domain.Template{}, err
	}
	if err := s.templates.Rename(ctx, id, name); err != nil {
		return domain.Template{}, err
	}
	return s.templates.Find(ctx, accountID, id)
}

func (s *Service) Delete(ctx context.Context, accountID, id int64) error {
	template, err := s.own(ctx, accountID, id)
	if err != nil {
		return err
	}
	var logo *domain.Asset
	if template.LogoAssetID != nil {
		found, err := s.assets.FindByID(ctx, *template.LogoAssetID)
		if err == nil {
			logo = &found
		}
	}
	if err := s.templates.Delete(ctx, id); err != nil {
		return err
	}
	if logo != nil {
		return s.store.Remove(ctx, logo.Path)
	}
	return nil
}

func (s *Service) checkLimit(ctx context.Context, accountID int64) error {
	count, err := s.templates.CountOwn(ctx, accountID)
	if err != nil {
		return err
	}
	if count >= domain.MaxTemplates {
		return domain.ErrTemplateLimit
	}
	return nil
}

func (s *Service) storeLogo(ctx context.Context, accountID int64, name string, image domain.PPTXImage) (*domain.Asset, error) {
	width, height, ok := asset.Size(image.Data)
	if !ok {
		return nil, nil
	}
	sum := sha256.Sum256(image.Data)
	extension := map[string]string{"image/png": "png", "image/jpeg": "jpg", "image/webp": "webp"}[image.Type]
	created, err := s.assets.Create(ctx, domain.Asset{AccountID: accountID, Kind: domain.AssetLogo, Name: name, MediaType: image.Type, Width: width, Height: height, ByteSize: int64(len(image.Data)), SHA256: hex.EncodeToString(sum[:]), Path: "pending"})
	if err != nil {
		return nil, err
	}
	path, err := s.store.Write(ctx, "assets", created.ID, extension, image.Data)
	if err != nil {
		return nil, err
	}
	created.Path = path
	if err := s.assets.UpdatePath(ctx, created.ID, path); err != nil {
		return nil, err
	}
	return &created, nil
}

func (s *Service) Import(ctx context.Context, accountID int64, upload domain.Upload, name string, family domain.Family) (domain.Template, error) {
	if upload.Kind != domain.UploadTemplate {
		return domain.Template{}, domain.ErrUploadKind
	}
	name, err := domain.NormalizeTemplateName(name)
	if err != nil {
		return domain.Template{}, err
	}
	if !family.Valid() {
		return domain.Template{}, domain.ErrFamilyInvalid
	}
	if err := s.checkLimit(ctx, accountID); err != nil {
		return domain.Template{}, err
	}
	facts, err := s.pptx.Facts(ctx, upload.Path)
	if err != nil {
		if domain.KindOf(err) != 0 {
			return domain.Template{}, err
		}
		return domain.Template{}, domain.ErrPPTXUnreadable
	}
	theme, report, err := domain.BuildImportedTheme(facts, family)
	if err != nil {
		return domain.Template{}, err
	}
	var logoID *int64
	if image := facts.FindLogo(); image != nil {
		logo, err := s.storeLogo(ctx, accountID, name, *image)
		if err != nil {
			return domain.Template{}, err
		}
		if logo != nil {
			logoID = &logo.ID
			theme.LogoAssetID = logoID
		}
	}
	created, err := s.templates.Create(ctx, domain.Template{AccountID: &accountID, Name: name, Theme: theme, LogoAssetID: logoID, Origin: domain.TemplatePPTX, ImportReport: &report})
	if err != nil {
		return domain.Template{}, err
	}
	return created, errors.Join(s.store.Remove(ctx, upload.Path))
}

type Logo struct {
	Asset domain.Asset
	Data  []byte
}

func (s *Service) Logo(ctx context.Context, accountID, id int64) (Logo, error) {
	template, err := s.templates.Find(ctx, accountID, id)
	if err != nil {
		return Logo{}, err
	}
	if template.LogoAssetID == nil {
		return Logo{}, domain.ErrAssetNotFound
	}
	found, err := s.assets.FindByID(ctx, *template.LogoAssetID)
	if err != nil {
		return Logo{}, err
	}
	data, err := s.store.Read(ctx, found.Path)
	return Logo{Asset: found, Data: data}, err
}

func (s *Service) copyAsset(ctx context.Context, source domain.Asset, accountID int64, presentationID *int64) (domain.Asset, error) {
	extension := map[string]string{"image/png": "png", "image/jpeg": "jpg", "image/webp": "webp"}[source.MediaType]
	copied := source
	copied.ID, copied.AccountID, copied.PresentationID, copied.Kind, copied.Path = 0, accountID, presentationID, domain.AssetLogo, "pending"
	created, err := s.assets.Create(ctx, copied)
	if err != nil {
		return domain.Asset{}, err
	}
	path, err := s.store.Copy(ctx, source.Path, "assets", created.ID, extension)
	if err != nil {
		return domain.Asset{}, err
	}
	if err := s.assets.UpdatePath(ctx, created.ID, path); err != nil {
		return domain.Asset{}, err
	}
	created.Path = path
	return created, nil
}

func (s *Service) Apply(ctx context.Context, presentation domain.Presentation, templateID, revision int64) error {
	if err := s.editing.Check(presentation, revision); err != nil {
		return err
	}
	template, err := s.templates.Find(ctx, presentation.AccountID, templateID)
	if err != nil {
		return err
	}
	theme, err := s.ThemeFor(ctx, presentation, template)
	if err != nil {
		return err
	}
	before := domain.PresentationState{Title: presentation.Title, TemplateID: presentation.TemplateID, Theme: presentation.Theme}
	after := domain.PresentationState{Title: presentation.Title, TemplateID: &template.ID, Theme: theme}
	if _, err := s.editing.Commit(ctx, editing.Commit{
		Presentation: presentation, Author: domain.AuthorUser, Summary: "Cambió la plantilla a " + template.Name,
		Changes: []domain.Change{{Kind: domain.ChangePresentationUpdated, BeforeState: &before, AfterState: &after}},
	}); err != nil {
		return err
	}
	return nil
}

func (s *Service) SaveAs(ctx context.Context, presentation domain.Presentation, name string) (domain.Template, error) {
	name, err := domain.NormalizeTemplateName(name)
	if err != nil {
		return domain.Template{}, err
	}
	if err := s.checkLimit(ctx, presentation.AccountID); err != nil {
		return domain.Template{}, err
	}
	theme := presentation.Theme
	var logoID *int64
	if theme.LogoAssetID != nil {
		source, err := s.assets.FindByID(ctx, *theme.LogoAssetID)
		if err != nil {
			return domain.Template{}, err
		}
		copied, err := s.copyAsset(ctx, source, presentation.AccountID, nil)
		if err != nil {
			return domain.Template{}, err
		}
		logoID = &copied.ID
		theme.LogoAssetID = logoID
	}
	accountID := presentation.AccountID
	return s.templates.Create(ctx, domain.Template{AccountID: &accountID, Name: name, Theme: theme, LogoAssetID: logoID, Origin: domain.TemplatePresentation})
}

func (s *Service) SetFavorite(ctx context.Context, accountID int64, templateID *int64) (domain.Account, error) {
	if templateID != nil {
		if _, err := s.templates.Find(ctx, accountID, *templateID); err != nil {
			return domain.Account{}, err
		}
	}
	if err := s.accounts.SetFavoriteTemplate(ctx, accountID, templateID); err != nil {
		return domain.Account{}, err
	}
	return s.accounts.Find(ctx, accountID)
}

func (s *Service) SeatLogo(ctx context.Context, presentation domain.Presentation, template domain.Template) error {
	if template.LogoAssetID == nil {
		return nil
	}
	source, err := s.assets.FindByID(ctx, *template.LogoAssetID)
	if err != nil {
		return err
	}
	presentationID := presentation.ID
	copied, err := s.copyAsset(ctx, source, presentation.AccountID, &presentationID)
	if err != nil {
		return err
	}
	theme := presentation.Theme
	theme.LogoAssetID = &copied.ID
	return s.presentationRepo.SetTheme(ctx, presentation.ID, theme)
}

func (s *Service) ThemeFor(ctx context.Context, presentation domain.Presentation, template domain.Template) (domain.Theme, error) {
	theme := template.Theme
	theme.LogoAssetID = nil
	if template.LogoAssetID == nil {
		return theme, nil
	}
	source, err := s.assets.FindByID(ctx, *template.LogoAssetID)
	if err != nil {
		return domain.Theme{}, err
	}
	presentationID := presentation.ID
	copied, err := s.copyAsset(ctx, source, presentation.AccountID, &presentationID)
	if err != nil {
		return domain.Theme{}, err
	}
	theme.LogoAssetID = &copied.ID
	return theme, nil
}
