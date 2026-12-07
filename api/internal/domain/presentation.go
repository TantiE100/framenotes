package domain

import (
	"strings"
	"time"
)

var (
	ErrPresentationNotFound     = notFound("No encontramos esta presentación.").WithCode("presentation_not_found")
	ErrSlideNotFound            = notFound("No encontramos esta diapositiva.").WithCode("slide_not_found")
	ErrElementNotFound          = notFound("No encontramos este elemento en la diapositiva.").WithCode("element_not_found")
	ErrRevisionConflict         = conflict("La presentación cambió en otra pestaña. Recarga para ver la versión actual.").WithCode("revision_conflict")
	ErrPresentationAgentRunning = conflict("El agente está trabajando en esta presentación. Espera a que termine o detenlo.").WithCode("agent_running")
	ErrLastSlide                = conflict("La presentación necesita al menos una diapositiva.").WithCode("last_slide")
	ErrSlideLimit               = conflict("Una presentación admite hasta 40 diapositivas.").WithCode("slide_limit")
	ErrTitleRequired            = invalid("Escribe un título.").WithField("title")
	ErrTitleTooLong             = invalid("El título puede tener hasta 120 caracteres.").WithField("title")
	ErrPromptRequired           = invalid("Escribe lo que necesitas.").WithField("prompt")
	ErrMessageRequired          = invalid("Escribe tu mensaje.").WithField("message")
	ErrMessageTooLong           = invalid("El mensaje puede tener hasta 4000 caracteres.").WithField("message")
	ErrSearchTooLong            = invalid("La búsqueda puede tener hasta 100 caracteres.").WithField("q")
	ErrCursorInvalid            = invalid("La página que pediste no es válida.").WithField("before")
	ErrSlideOrderInvalid        = invalid("El orden debe incluir cada diapositiva una sola vez.").WithField("slide_ids")
)

type Presentation struct {
	ID           int64
	AccountID    int64
	Title        string
	TemplateID   *int64
	Theme        Theme
	Revision     int64
	Prompt       string
	TemplateName *string
	ShareToken   *string
	SearchText   string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type Can struct {
	Edit     bool
	Undo     bool
	Redo     bool
	StartRun bool
	Export   bool
}

func ComputeCan(active *Run, undoable, redoable bool) Can {
	running := active != nil && active.Status == RunRunning
	return Can{Edit: !running, Undo: !running && undoable, Redo: !running && redoable, StartRun: !running, Export: true}
}

func NormalizeTitle(title string) (string, error) {
	cleaned := singleSpaced(title)
	switch {
	case cleaned == "" || hasControl(cleaned):
		return "", ErrTitleRequired
	case textLength(cleaned) > PresentationTitleMaxLength:
		return "", ErrTitleTooLong
	}
	return cleaned, nil
}

func NormalizePrompt(prompt string) (string, error) {
	cleaned := strings.TrimSpace(prompt)
	switch {
	case cleaned == "":
		return "", ErrPromptRequired
	case textLength(cleaned) > MessageMaxLength:
		return "", ErrMessageTooLong.WithField("prompt")
	}
	return cleaned, nil
}

func NormalizeMessage(message string) (string, error) {
	cleaned := strings.TrimSpace(message)
	switch {
	case cleaned == "":
		return "", ErrMessageRequired
	case textLength(cleaned) > MessageMaxLength:
		return "", ErrMessageTooLong
	}
	return cleaned, nil
}

func NormalizeSearch(query string) (string, error) {
	cleaned := singleSpaced(query)
	if textLength(cleaned) > MaxPresentationSearchLength {
		return "", ErrSearchTooLong
	}
	return cleaned, nil
}

func SearchTextOf(slides []Slide) string {
	parts := make([]string, 0, len(slides))
	for _, slide := range slides {
		parts = append(parts, slide.Content.PlainText())
	}
	return truncateRunes(strings.Join(parts, " "), 20000)
}

func CopyTitle(title string) string {
	return truncateRunes("Copia de "+title, PresentationTitleMaxLength)
}

func TitleFromPrompt(prompt string) string {
	first := singleSpaced(strings.SplitN(strings.TrimSpace(prompt), "\n", 2)[0])
	return truncateRunes(first, 60)
}

func ShareState(token *string) (bool, *string) {
	return token != nil, token
}

func SlideTitleForLabel(slide Slide) string {
	title := slide.Content.Title()
	if title == "" {
		return "sin título"
	}
	return truncateRunes(title, 40)
}

var ErrEditCount = invalid("Envía de 1 a 20 ediciones.").WithField("edits")

func ImageAssetIDs(slides []Slide, theme Theme) []int64 {
	var ids []int64
	seen := map[int64]bool{}
	add := func(id int64) {
		if !seen[id] {
			seen[id] = true
			ids = append(ids, id)
		}
	}
	for _, slide := range slides {
		for _, element := range slide.Content.Elements {
			if element.Type == ElementImage {
				add(element.AssetID)
			}
		}
	}
	if theme.LogoAssetID != nil {
		add(*theme.LogoAssetID)
	}
	return ids
}

var ErrExampleNotFound = notFound("No encontramos este ejemplo.").WithCode("example_not_found")
