package ports

import (
	"context"
	"time"

	"framenotes/api/internal/domain"
)

type AccountRepository interface {
	Find(ctx context.Context, id int64) (domain.Account, error)
	FindCredentialsByEmail(ctx context.Context, email string) (domain.AccountCredentials, error)
	Create(ctx context.Context, profile domain.AccountProfile, passwordHash string) (domain.Account, error)
	SetFavoriteTemplate(ctx context.Context, accountID int64, templateID *int64) error
	DeleteByEmail(ctx context.Context, email string) ([]string, error)
}

type PresentationFilter struct {
	AccountID int64
	Words     []string
	Before    *PresentationCursor
	Limit     int
}

type PresentationCursor struct {
	UpdatedAt time.Time
	ID        int64
}

type PresentationSummary struct {
	Presentation domain.Presentation
	Cover        domain.Slide
	SlideCount   int
	Generating   bool
}

type PresentationRepository interface {
	Create(ctx context.Context, presentation domain.Presentation) (domain.Presentation, error)
	Find(ctx context.Context, accountID, id int64) (domain.Presentation, error)
	FindForUpdate(ctx context.Context, accountID, id int64) (domain.Presentation, error)
	FindByID(ctx context.Context, id int64) (domain.Presentation, error)
	FindByShareToken(ctx context.Context, token string) (domain.Presentation, error)
	List(ctx context.Context, filter PresentationFilter) ([]PresentationSummary, error)
	SetTitle(ctx context.Context, id int64, title string) error
	SetDesign(ctx context.Context, id int64, templateID *int64, theme domain.Theme) error
	SetShareToken(ctx context.Context, id int64, token *string) error
	SetTheme(ctx context.Context, id int64, theme domain.Theme) error
	Touch(ctx context.Context, id int64, searchText string) (int64, error)
	Delete(ctx context.Context, id int64) error
}

type SlideRepository interface {
	List(ctx context.Context, presentationID int64) ([]domain.Slide, error)
	Find(ctx context.Context, presentationID, id int64) (domain.Slide, error)
	Apply(ctx context.Context, presentationID int64, changes []domain.Change) ([]domain.Change, error)
	CreateInitial(ctx context.Context, presentationID int64, slides []domain.Slide) ([]domain.Slide, error)
	Compact(ctx context.Context, presentationID int64) error
}

type RevisionPage struct {
	Items []domain.Revision
	More  bool
}

type RevisionRepository interface {
	Create(ctx context.Context, revision domain.Revision) (domain.Revision, error)
	Find(ctx context.Context, presentationID, id int64) (domain.Revision, error)
	Head(ctx context.Context, presentationID int64) (*domain.Revision, error)
	NextToRedo(ctx context.Context, presentationID int64) (*domain.Revision, error)
	ListAll(ctx context.Context, presentationID int64) ([]domain.Revision, error)
	Page(ctx context.Context, presentationID int64, before int64, limit int) (RevisionPage, error)
	After(ctx context.Context, presentationID, number int64) ([]domain.Revision, error)
	Update(ctx context.Context, revision domain.Revision) error
	MarkUndone(ctx context.Context, id int64, at *time.Time) error
	DeleteUndone(ctx context.Context, presentationID int64) error
}

type SourceRepository interface {
	Create(ctx context.Context, source domain.Source) (domain.Source, error)
	List(ctx context.Context, presentationID int64) ([]domain.Source, error)
	Find(ctx context.Context, presentationID, id int64) (domain.Source, error)
	FindByID(ctx context.Context, id int64) (domain.Source, error)
	Count(ctx context.Context, presentationID int64) (int, error)
	Update(ctx context.Context, source domain.Source) error
	Delete(ctx context.Context, id int64) error
	ReplaceChunks(ctx context.Context, sourceID int64, chunks []domain.Chunk) error
	Chunks(ctx context.Context, sourceID int64) ([]domain.Chunk, error)
	Search(ctx context.Context, presentationID int64, words []string, limit int) ([]domain.Passage, error)
	Pending(ctx context.Context) ([]int64, error)
}

type ColumnProfile struct {
	Column  domain.Column
	Summary string
}

type DatasetRepository interface {
	Create(ctx context.Context, dataset domain.Dataset, rows [][]any) (domain.Dataset, error)
	Copy(ctx context.Context, datasetID, presentationID int64, path string) (domain.Dataset, error)
	List(ctx context.Context, presentationID int64) ([]domain.Dataset, error)
	Find(ctx context.Context, presentationID, id int64) (domain.Dataset, error)
	FindByID(ctx context.Context, id int64) (domain.Dataset, error)
	Count(ctx context.Context, presentationID int64) (int, error)
	Replace(ctx context.Context, dataset domain.Dataset, rows [][]any) error
	SetFindings(ctx context.Context, id int64, findings []domain.Finding, status domain.FindingsStatus) error
	Delete(ctx context.Context, id int64) error
	PendingFindings(ctx context.Context) ([]int64, error)
	Preview(ctx context.Context, datasetID int64, columns []domain.Column) ([][]any, error)
	Profile(ctx context.Context, dataset domain.Dataset) ([]ColumnProfile, error)
	TextValues(ctx context.Context, datasetID int64, columns []domain.Column) ([]string, error)
}

type DataQuerier interface {
	Run(ctx context.Context, query domain.DataQuery, columns []domain.Column) (domain.QueryResult, error)
}

type AgentRepository interface {
	CreateRun(ctx context.Context, run domain.Run) (domain.Run, error)
	FindRun(ctx context.Context, presentationID, id int64) (domain.Run, error)
	FindRunByID(ctx context.Context, id int64) (domain.Run, error)
	ActiveRun(ctx context.Context, presentationID int64) (*domain.Run, error)
	LastRun(ctx context.Context, presentationID int64) (*domain.Run, error)
	RunPage(ctx context.Context, presentationID int64, before int64, limit int) ([]domain.Run, bool, error)
	RecentRuns(ctx context.Context, presentationID, beforeID int64, limit int) ([]domain.Run, error)
	UpdateRun(ctx context.Context, run domain.Run) error
	CloseAwaiting(ctx context.Context, presentationID int64) error
	FailInterrupted(ctx context.Context, failure domain.Failure) (int, error)
	CreateStep(ctx context.Context, step domain.Step) (domain.Step, error)
	UpdateStep(ctx context.Context, step domain.Step) error
	CreateOffer(ctx context.Context, offer domain.Offer) (domain.Offer, error)
	FindOffer(ctx context.Context, presentationID, id int64) (domain.Offer, error)
	UpdateOffer(ctx context.Context, offer domain.Offer, status domain.OfferStatus) error
}

type TemplateRepository interface {
	Create(ctx context.Context, template domain.Template) (domain.Template, error)
	Find(ctx context.Context, accountID, id int64) (domain.Template, error)
	FindBuiltin(ctx context.Context, key domain.Family) (domain.Template, error)
	List(ctx context.Context, accountID int64) ([]domain.Template, error)
	CountOwn(ctx context.Context, accountID int64) (int, error)
	Rename(ctx context.Context, id int64, name string) error
	Delete(ctx context.Context, id int64) error
	SyncBuiltin(ctx context.Context, builtin domain.BuiltinTemplate) error
}

type PreferenceRepository interface {
	Create(ctx context.Context, preference domain.Preference) (domain.Preference, error)
	Find(ctx context.Context, accountID, id int64) (domain.Preference, error)
	List(ctx context.Context, accountID int64) ([]domain.Preference, error)
	Update(ctx context.Context, preference domain.Preference) error
	Delete(ctx context.Context, id int64) error
}

type AssetRepository interface {
	Create(ctx context.Context, asset domain.Asset) (domain.Asset, error)
	Find(ctx context.Context, presentationID, id int64) (domain.Asset, error)
	FindByID(ctx context.Context, id int64) (domain.Asset, error)
	List(ctx context.Context, presentationID int64) ([]domain.Asset, error)
	Count(ctx context.Context, presentationID int64) (int, error)
	FindLogo(ctx context.Context, templateID int64) (domain.Asset, error)
	UpdatePath(ctx context.Context, id int64, path string) error
	PathsOfPresentation(ctx context.Context, presentationID int64) ([]string, error)
}

type UploadRepository interface {
	Create(ctx context.Context, upload domain.Upload) (domain.Upload, error)
	Find(ctx context.Context, accountID, id int64) (domain.Upload, error)
	Delete(ctx context.Context, id int64) error
	Expired(ctx context.Context, now time.Time) ([]domain.Upload, error)
}

type ExportRepository interface {
	Create(ctx context.Context, export domain.Export) (domain.Export, error)
	Find(ctx context.Context, presentationID, id int64) (domain.Export, error)
	FindByID(ctx context.Context, id int64) (domain.Export, error)
	Update(ctx context.Context, export domain.Export) error
	Expired(ctx context.Context, now time.Time) ([]domain.Export, error)
	DeleteExpired(ctx context.Context, ids []int64) error
	Pending(ctx context.Context) ([]int64, error)
	PathsOfPresentation(ctx context.Context, presentationID int64) ([]string, error)
}
