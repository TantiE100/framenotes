package preference

import (
	"context"

	"framenotes/api/internal/domain"
	"framenotes/api/internal/domain/ports"
)

type Service struct {
	preferences  ports.PreferenceRepository
	agent        ports.AgentRepository
	presentation ports.PresentationRepository
}

func New(preferences ports.PreferenceRepository, agent ports.AgentRepository, presentations ports.PresentationRepository) *Service {
	return &Service{preferences: preferences, agent: agent, presentation: presentations}
}

func (s *Service) List(ctx context.Context, accountID int64) ([]domain.Preference, error) {
	return s.preferences.List(ctx, accountID)
}

func (s *Service) add(ctx context.Context, accountID int64, category domain.PreferenceCategory, text string, origin domain.PreferenceOrigin, presentation *domain.PresentationRef) (domain.Preference, error) {
	category, text, err := domain.NormalizePreference(category, text)
	if err != nil {
		return domain.Preference{}, err
	}
	existing, err := s.preferences.List(ctx, accountID)
	if err != nil {
		return domain.Preference{}, err
	}
	if len(existing) >= domain.MaxPreferences {
		return domain.Preference{}, domain.ErrPreferenceLimit
	}
	if domain.IsDuplicatePreference(text, existing, 0) {
		return domain.Preference{}, domain.ErrPreferenceDuplicate
	}
	return s.preferences.Create(ctx, domain.Preference{AccountID: accountID, Category: category, Text: text, Origin: origin, Presentation: presentation})
}

func (s *Service) Create(ctx context.Context, accountID int64, category domain.PreferenceCategory, text string) (domain.Preference, error) {
	return s.add(ctx, accountID, category, text, domain.OriginManual, nil)
}

func (s *Service) Update(ctx context.Context, accountID, id int64, category domain.PreferenceCategory, text string) (domain.Preference, error) {
	current, err := s.preferences.Find(ctx, accountID, id)
	if err != nil {
		return domain.Preference{}, err
	}
	category, text, err = domain.NormalizePreference(category, text)
	if err != nil {
		return domain.Preference{}, err
	}
	existing, err := s.preferences.List(ctx, accountID)
	if err != nil {
		return domain.Preference{}, err
	}
	if domain.IsDuplicatePreference(text, existing, id) {
		return domain.Preference{}, domain.ErrPreferenceDuplicate
	}
	current.Category, current.Text = category, text
	if err := s.preferences.Update(ctx, current); err != nil {
		return domain.Preference{}, err
	}
	return s.preferences.Find(ctx, accountID, id)
}

func (s *Service) Delete(ctx context.Context, accountID, id int64) error {
	if _, err := s.preferences.Find(ctx, accountID, id); err != nil {
		return err
	}
	return s.preferences.Delete(ctx, id)
}

func (s *Service) Accept(ctx context.Context, presentation domain.Presentation, offerID int64) (domain.Preference, error) {
	offer, err := s.agent.FindOffer(ctx, presentation.ID, offerID)
	if err != nil {
		return domain.Preference{}, err
	}
	if offer.Status != domain.OfferPending {
		return domain.Preference{}, domain.ErrOfferDecided
	}
	created, err := s.add(ctx, presentation.AccountID, offer.Category, offer.Text, domain.OriginOffer, &domain.PresentationRef{ID: presentation.ID, Title: presentation.Title})
	if err != nil {
		return domain.Preference{}, err
	}
	if err := s.agent.UpdateOffer(ctx, offer, domain.OfferAccepted); err != nil {
		return domain.Preference{}, err
	}
	return created, nil
}

func (s *Service) Dismiss(ctx context.Context, presentation domain.Presentation, offerID int64) error {
	offer, err := s.agent.FindOffer(ctx, presentation.ID, offerID)
	if err != nil {
		return err
	}
	if offer.Status != domain.OfferPending {
		return domain.ErrOfferDecided
	}
	return s.agent.UpdateOffer(ctx, offer, domain.OfferDismissed)
}
