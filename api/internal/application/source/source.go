package source

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"framenotes/api/internal/application/editing"
	"framenotes/api/internal/domain"
	"framenotes/api/internal/domain/ports"
)

const (
	readLimitCharacters   = 6000
	searchLimitPassages   = 6
	summaryInputCharacter = domain.SummaryInputTokens * domain.SourceTokenCharacters
)

type Service struct {
	sources    ports.SourceRepository
	slides     ports.SlideRepository
	store      ports.FileStore
	pdf        ports.PDFReader
	docx       ports.DOCXReader
	summarizer ports.Summarizer
	jobs       ports.JobQueue
	editing    *editing.Service
}

func New(sources ports.SourceRepository, slides ports.SlideRepository, store ports.FileStore, pdf ports.PDFReader, docx ports.DOCXReader, summarizer ports.Summarizer, jobs ports.JobQueue, editor *editing.Service) *Service {
	return &Service{sources: sources, slides: slides, store: store, pdf: pdf, docx: docx, summarizer: summarizer, jobs: jobs, editing: editor}
}

func kindOf(name string) domain.SourceKind {
	switch domain.Extension(name) {
	case "pdf":
		return domain.SourcePDF
	case "docx":
		return domain.SourceDOCX
	case "md":
		return domain.SourceMarkdown
	}
	return domain.SourceText
}

func (s *Service) read(ctx context.Context, upload domain.Upload) (domain.RawDocument, error) {
	switch kindOf(upload.Name) {
	case domain.SourcePDF:
		return s.pdf.PDF(ctx, upload.Path)
	case domain.SourceDOCX:
		return s.docx.DOCX(ctx, upload.Path)
	}
	data, err := s.store.Read(ctx, upload.Path)
	if err != nil {
		return domain.RawDocument{}, err
	}
	return domain.ParseMarkdown(string(data)), nil
}

func (s *Service) Attach(ctx context.Context, presentation domain.Presentation, upload domain.Upload) (domain.Source, error) {
	if upload.Kind != domain.UploadSource {
		return domain.Source{}, domain.ErrUploadKind
	}
	count, err := s.sources.Count(ctx, presentation.ID)
	if err != nil {
		return domain.Source{}, err
	}
	if count >= domain.MaxSourcesPerPresentation {
		return domain.Source{}, domain.ErrSourceLimit
	}
	document, err := s.read(ctx, upload)
	if err != nil {
		return domain.Source{}, domain.ErrFileUnreadable
	}
	if !document.Readable() {
		return domain.Source{}, domain.ErrSourceUnreadable
	}
	chunks := domain.ChunkDocument(document)
	created, err := s.sources.Create(ctx, domain.Source{
		PresentationID: presentation.ID, Name: upload.Name, Kind: kindOf(upload.Name), ByteSize: upload.ByteSize, PageCount: document.PageCountPtr(),
		TokenCount: domain.EstimateTokens(chunks), Outline: domain.HeadingOutline(document), Status: domain.SourceProcessing,
	})
	if err != nil {
		return domain.Source{}, err
	}
	if err := s.sources.ReplaceChunks(ctx, created.ID, chunks); err != nil {
		return domain.Source{}, err
	}
	return created, nil
}

func (s *Service) Enqueue(ctx context.Context, sourceID int64) {
	s.jobs.Enqueue(ctx, domain.Job{Kind: domain.JobKindSummary, ID: sourceID})
}

func (s *Service) Summarize(ctx context.Context, sourceID int64) error {
	source, err := s.sources.FindByID(ctx, sourceID)
	if errors.Is(err, domain.ErrSourceNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	chunks, err := s.sources.Chunks(ctx, sourceID)
	if err != nil {
		return err
	}
	var text strings.Builder
	for _, chunk := range chunks {
		if text.Len() >= summaryInputCharacter {
			break
		}
		if chunk.Section != "" {
			text.WriteString("## " + chunk.Section + "\n")
		}
		text.WriteString(chunk.Text + "\n\n")
	}
	summary, summarizeErr := s.summarizer.Summarize(ctx, source.Name, text.String())
	if summarizeErr != nil {
		message := "No pudimos escribir el resumen de esta fuente, pero el agente puede usarla."
		source.Status, source.Failure = domain.SourceFailed, &message
		if err := s.sources.Update(ctx, source); err != nil {
			return err
		}
		return summarizeErr
	}
	line := truncate(summary.Line, domain.MaxSummaryLength)
	source.Summary, source.Status, source.Failure = &line, domain.SourceReady, nil
	if len(source.Outline) == 0 {
		source.Outline = summary.Outline
	}
	return s.sources.Update(ctx, source)
}

func truncate(text string, limit int) string {
	runes := []rune(strings.Join(strings.Fields(text), " "))
	if len(runes) <= limit {
		return string(runes)
	}
	return strings.TrimSpace(string(runes[:limit-1])) + "…"
}

func (s *Service) Pending(ctx context.Context) ([]int64, error) {
	return s.sources.Pending(ctx)
}

type View struct {
	Source   domain.Source
	SlideIDs []int64
}

func citedBy(slides []domain.Slide) map[int64][]int64 {
	cited := map[int64][]int64{}
	for _, slide := range slides {
		for _, citation := range slide.Content.Citations {
			if citation.SourceID != nil && !slices.Contains(cited[*citation.SourceID], slide.ID) {
				cited[*citation.SourceID] = append(cited[*citation.SourceID], slide.ID)
			}
		}
	}
	return cited
}

func (s *Service) List(ctx context.Context, presentationID int64) ([]View, error) {
	sources, err := s.sources.List(ctx, presentationID)
	if err != nil {
		return nil, err
	}
	slides, err := s.slides.List(ctx, presentationID)
	if err != nil {
		return nil, err
	}
	cited := citedBy(slides)
	views := make([]View, 0, len(sources))
	for _, source := range sources {
		ids := cited[source.ID]
		if ids == nil {
			ids = []int64{}
		}
		views = append(views, View{Source: source, SlideIDs: ids})
	}
	return views, nil
}

func (s *Service) View(ctx context.Context, source domain.Source) (View, error) {
	slides, err := s.slides.List(ctx, source.PresentationID)
	if err != nil {
		return View{}, err
	}
	ids := citedBy(slides)[source.ID]
	if ids == nil {
		ids = []int64{}
	}
	return View{Source: source, SlideIDs: ids}, nil
}

func (s *Service) Remove(ctx context.Context, presentation domain.Presentation, sourceID int64) (int64, error) {
	source, err := s.sources.Find(ctx, presentation.ID, sourceID)
	if err != nil {
		return 0, err
	}
	slides, err := s.slides.List(ctx, presentation.ID)
	if err != nil {
		return 0, err
	}
	var changes []domain.Change
	for _, slide := range slides {
		cites := false
		next := slide.Clone()
		for index := range next.Content.Citations {
			if citation := &next.Content.Citations[index]; citation.SourceID != nil && *citation.SourceID == sourceID {
				citation.SourceID = nil
				cites = true
			}
		}
		if !cites {
			continue
		}
		next.Content.Review = append(next.Content.Review, domain.Review{Code: domain.ReviewSourceRemoved, Message: fmt.Sprintf("Se eliminó la fuente «%s» que respaldaba esta diapositiva.", source.Name)})
		changes = append(changes, domain.Change{Kind: domain.ChangeSlideUpdated, SlideID: slide.ID, Before: &slide, After: &next})
	}
	if err := s.sources.Delete(ctx, sourceID); err != nil {
		return 0, err
	}
	outcome, err := s.editing.Commit(ctx, editing.Commit{Presentation: presentation, Author: domain.AuthorUser, Summary: "Eliminó la fuente " + source.Name, Changes: changes})
	if err != nil {
		return 0, err
	}
	return outcome.Number, nil
}

func (s *Service) Read(ctx context.Context, presentationID, sourceID int64, page *int, section string) (string, error) {
	source, err := s.sources.Find(ctx, presentationID, sourceID)
	if err != nil {
		return "", err
	}
	chunks, err := s.sources.Chunks(ctx, sourceID)
	if err != nil {
		return "", err
	}
	var selected []domain.Chunk
	for _, chunk := range chunks {
		switch {
		case page != nil && chunk.Page != nil && *chunk.Page == *page:
			selected = append(selected, chunk)
		case section != "" && strings.Contains(domain.Fold(chunk.Section), domain.Fold(section)):
			selected = append(selected, chunk)
		case page == nil && section == "":
			selected = append(selected, chunk)
		}
	}
	if len(selected) == 0 {
		return "", domain.ErrSourceSelection
	}
	var text strings.Builder
	fmt.Fprintf(&text, "Fuente %d «%s»\n", source.ID, source.Name)
	for _, chunk := range selected {
		text.WriteString(chunk.Label(source.Name) + "\n")
		text.WriteString(chunk.Text + "\n\n")
		if text.Len() >= readLimitCharacters {
			text.WriteString("(texto recortado; pide una página o sección concreta para seguir)")
			break
		}
	}
	return text.String(), nil
}

func (s *Service) Search(ctx context.Context, presentationID int64, query string) ([]domain.Passage, error) {
	return s.sources.Search(ctx, presentationID, domain.SearchWords(query), searchLimitPassages)
}

func (s *Service) Chunks(ctx context.Context, sourceID int64) ([]domain.Chunk, error) {
	return s.sources.Chunks(ctx, sourceID)
}
