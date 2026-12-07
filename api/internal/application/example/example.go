package example

import (
	"context"

	"framenotes/api/internal/domain"
	"framenotes/api/internal/domain/ports"
)

var ErrNotFound = domain.ErrExampleNotFound

type Deck struct {
	Key         string
	Title       string
	Description string
	Audience    string
	Family      domain.Family
	Slides      []domain.Slide
}

type Service struct {
	decks         []Deck
	presentations ports.PresentationRepository
	slides        ports.SlideRepository
	templates     ports.TemplateRepository
	tx            ports.Transactor
}

func New(decks []Deck, presentations ports.PresentationRepository, slides ports.SlideRepository, templates ports.TemplateRepository, tx ports.Transactor) *Service {
	for _, deck := range decks {
		for index := range deck.Slides {
			deck.Slides[index].Position = index + 1
		}
	}
	return &Service{decks: decks, presentations: presentations, slides: slides, templates: templates, tx: tx}
}

func (s *Service) List() []Deck {
	return s.decks
}

func (s *Service) Theme(deck Deck) domain.Theme {
	return domain.BuiltinTheme(deck.Family)
}

func (s *Service) Get(key string) (Deck, error) {
	for _, deck := range s.decks {
		if deck.Key == key {
			return deck, nil
		}
	}
	return Deck{}, ErrNotFound
}

func (s *Service) Copy(ctx context.Context, accountID int64, key string) (int64, error) {
	deck, err := s.Get(key)
	if err != nil {
		return 0, err
	}
	var created domain.Presentation
	err = s.tx.InTx(ctx, func(ctx context.Context) error {
		template, err := s.templates.FindBuiltin(ctx, deck.Family)
		if err != nil {
			return err
		}
		created, err = s.presentations.Create(ctx, domain.Presentation{AccountID: accountID, Title: deck.Title, TemplateID: &template.ID, Theme: template.Theme, Prompt: deck.Description, SearchText: deck.Title})
		if err != nil {
			return err
		}
		slides := make([]domain.Slide, len(deck.Slides))
		for index, slide := range deck.Slides {
			slides[index] = slide.Clone()
			slides[index].ID, slides[index].Position = 0, index+1
		}
		_, err = s.slides.CreateInitial(ctx, created.ID, slides)
		return err
	})
	return created.ID, err
}
