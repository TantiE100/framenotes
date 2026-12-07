package domain

import (
	"path"
	"strconv"
	"strings"
	"time"
	"unicode"
)

var (
	ErrSourceNotFound   = notFound("No encontramos esta fuente.").WithCode("source_not_found")
	ErrSourceLimit      = conflict("Una presentación admite hasta 10 fuentes.").WithCode("source_limit")
	ErrSourceUnreadable = invalid("Este documento no tiene texto legible; puede ser un escaneo.").WithCode("unreadable_file").WithField("file")
	ErrSourceEmptyText  = invalid("El texto pegado está vacío.").WithField("file")
)

type SourceKind string

const (
	SourcePDF      SourceKind = "pdf"
	SourceDOCX     SourceKind = "docx"
	SourceMarkdown SourceKind = "markdown"
	SourceText     SourceKind = "text"
)

type SourceStatus string

const (
	SourceProcessing SourceStatus = "processing"
	SourceReady      SourceStatus = "ready"
	SourceFailed     SourceStatus = "failed"
)

func SourceKindOf(extension string) (SourceKind, bool) {
	switch strings.ToLower(extension) {
	case "pdf":
		return SourcePDF, true
	case "docx":
		return SourceDOCX, true
	case "md":
		return SourceMarkdown, true
	case "txt":
		return SourceText, true
	}
	return "", false
}

type OutlineEntry struct {
	Title string
	Page  *int
}

type Source struct {
	ID             int64
	PresentationID int64
	Name           string
	Kind           SourceKind
	ByteSize       int64
	PageCount      *int
	TokenCount     int
	Summary        *string
	Outline        []OutlineEntry
	Status         SourceStatus
	Failure        *string
	SlideIDs       []int64
	CreatedAt      time.Time
}

type Chunk struct {
	Position int
	Page     *int
	Section  string
	Text     string
}

type Passage struct {
	SourceID   int64
	SourceName string
	Page       *int
	Section    string
	Text       string
}

type RawPage struct {
	Number int
	Text   string
}

type RawParagraph struct {
	Page    int
	Heading bool
	Text    string
}

type RawDocument struct {
	Pages      []RawPage
	Paragraphs []RawParagraph
	PageMarks  bool
	PageCount  int
}

func countWords(text string) int {
	return len(strings.FieldsFunc(text, unicode.IsSpace))
}

func (d RawDocument) Letters() int {
	count := 0
	countIn := func(text string) {
		for _, r := range text {
			if unicode.IsLetter(r) {
				count++
			}
		}
	}
	for _, page := range d.Pages {
		countIn(page.Text)
	}
	for _, paragraph := range d.Paragraphs {
		countIn(paragraph.Text)
	}
	return count
}

func (d RawDocument) Readable() bool {
	return d.Letters() >= MinReadableLetters
}

func ParseMarkdown(text string) RawDocument {
	var document RawDocument
	var current []string
	flush := func() {
		joined := strings.TrimSpace(strings.Join(current, " "))
		if joined != "" {
			document.Paragraphs = append(document.Paragraphs, RawParagraph{Page: 1, Text: joined})
		}
		current = nil
	}
	for _, line := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		trimmed := strings.TrimSpace(line)
		switch {
		case trimmed == "":
			flush()
		case strings.HasPrefix(trimmed, "#"):
			flush()
			title := strings.TrimSpace(strings.TrimLeft(trimmed, "#"))
			if title != "" {
				document.Paragraphs = append(document.Paragraphs, RawParagraph{Page: 1, Heading: true, Text: title})
			}
		default:
			current = append(current, trimmed)
		}
	}
	flush()
	return document
}

func ChunkDocument(document RawDocument) []Chunk {
	var chunks []Chunk
	add := func(page *int, section, text string) {
		chunks = append(chunks, Chunk{Position: len(chunks) + 1, Page: page, Section: section, Text: text})
	}
	for _, page := range document.Pages {
		var current []string
		count := 0
		number := page.Number
		for _, paragraph := range strings.Split(strings.ReplaceAll(page.Text, "\r", ""), "\n\n") {
			paragraph = strings.Join(strings.Fields(paragraph), " ")
			if paragraph == "" {
				continue
			}
			current = append(current, paragraph)
			count += countWords(paragraph)
			if count >= ChunkWords {
				add(&number, "", strings.Join(current, "\n"))
				current, count = nil, 0
			}
		}
		if len(current) > 0 {
			add(&number, "", strings.Join(current, "\n"))
		}
	}
	var current []string
	count, startPage := 0, 1
	section := ""
	flush := func() {
		if len(current) > 0 {
			var page *int
			if document.PageMarks {
				number := startPage
				page = &number
			}
			add(page, section, strings.Join(current, "\n"))
		}
		current, count = nil, 0
	}
	for _, paragraph := range document.Paragraphs {
		if paragraph.Heading {
			flush()
			section = paragraph.Text
		}
		if len(current) == 0 {
			startPage = paragraph.Page
		}
		if document.PageMarks && paragraph.Page != startPage {
			flush()
			startPage = paragraph.Page
		}
		current = append(current, paragraph.Text)
		count += countWords(paragraph.Text)
		if count >= ChunkWords {
			flush()
		}
	}
	flush()
	return chunks
}

func EstimateTokens(chunks []Chunk) int {
	characters := 0
	for _, chunk := range chunks {
		characters += textLength(chunk.Text) + textLength(chunk.Section)
	}
	return characters / SourceTokenCharacters
}

func (d RawDocument) PageCountPtr() *int {
	if d.PageCount > 0 {
		count := d.PageCount
		return &count
	}
	return nil
}

func HeadingOutline(document RawDocument) []OutlineEntry {
	var outline []OutlineEntry
	for _, paragraph := range document.Paragraphs {
		if !paragraph.Heading || len(outline) >= 30 {
			continue
		}
		entry := OutlineEntry{Title: truncateRunes(paragraph.Text, 120)}
		if document.PageMarks {
			page := paragraph.Page
			entry.Page = &page
		}
		outline = append(outline, entry)
	}
	return outline
}

func SourceTitleFromName(name string) string {
	return strings.TrimSuffix(name, path.Ext(name))
}

func NormalizeSummary(summary string) string {
	return truncateRunes(singleSpaced(summary), MaxSummaryLength)
}

func (c Chunk) Label(name string) string {
	switch {
	case c.Page != nil:
		return "[" + name + " · p. " + itoa(*c.Page) + "]"
	case c.Section != "":
		return "[" + name + " · " + c.Section + "]"
	}
	return "[" + name + "]"
}

func itoa(number int) string {
	return strconv.Itoa(number)
}

var ErrSourceSelection = invalid("Esa página o sección no existe en la fuente; usa search_sources o el esquema de la fuente.")
