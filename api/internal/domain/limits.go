package domain

import "time"

const (
	MaxSourcesPerPresentation   = 10
	MaxSourceBytes              = 20 << 20
	MaxDatasetsPerPresentation  = 5
	MaxDatasetBytes             = 10 << 20
	MaxDatasetRows              = 50000
	MaxImagesPerPresentation    = 30
	MaxImageBytes               = 5 << 20
	MaxTemplates                = 20
	MaxTemplateBytes            = 50 << 20
	MinSlides                   = 1
	MaxSlides                   = 40
	DefaultMinSlides            = 6
	DefaultMaxSlides            = 12
	MinFindings                 = 3
	MaxFindings                 = 5
	MaxUnconfirmedSlideChanges  = 3
	MessageMaxLength            = 4000
	PresentationTitleMaxLength  = 120
	MaxUploadsPerRequest        = 20
	MaxUploadsPerMessage        = 10
	UploadLifetime              = 24 * time.Hour
	ExportLifetime              = 24 * time.Hour
	EditMergeWindow             = 60 * time.Second
	PageSizePresentations       = 30
	PageSizeRevisions           = 50
	PageSizeMessages            = 100
	MaxQueryRowsForAgent        = 50
	ShrinkLimitPercent          = 75
	MaxSlideElements            = 12
	MaxSlideCitations           = 20
	MaxNotesLength              = 2000
	MinAgentNotesLength         = 40
	MaxAgentNotesLength         = 1200
	MaxEditsPerRequest          = 20
	MaxRunTurns                 = 40
	MaxConversationMessages     = 20
	SearchPassages              = 8
	MaxPendingCharacters        = 200
	MinReadableLetters          = 200
	InlineSourceTokens          = 40000
	MaxFormulaOperands          = 12
	MaxFilters                  = 6
	MaxFilterValues             = 50
	MaxGroupBy                  = 2
	MaxMeasures                 = 3
	MaxOrderBy                  = 3
	MaxQueryLimit               = 50
	MaxChartCategories          = 24
	MaxChartSeries              = 6
	MaxPieSlices                = 8
	MaxTableRows                = 12
	MaxTableColumns             = 6
	MaxTableCellLength          = 60
	MaxSheetNameLength          = 100
	MaxSummaryLength            = 140
	MaxFindingTextLength        = 200
	SuggestionMaxCount          = 3
	SuggestionMaxLength         = 200
	ChunkWords                  = 180
	HeaderScanRows              = 20
	HeaderFilledRatio           = 0.8
	TypeDetectionRatio          = 0.95
	PreviewRows                 = 10
	SourceTokenCharacters       = 4
	SummaryInputTokens          = 8000
	RunRetentionMessages        = 100
	MaxPresentationSearchLength = 100
)

var (
	SourceExtensions   = []string{"pdf", "docx", "md", "txt"}
	DatasetExtensions  = []string{"csv", "tsv", "xlsx"}
	ImageExtensions    = []string{"png", "jpg", "jpeg", "webp"}
	TemplateExtensions = []string{"pptx"}
)
