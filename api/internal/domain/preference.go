package domain

import "time"

const (
	MaxPreferences          = 50
	PreferenceMinLength     = 3
	PreferenceMaxLength     = 200
	maxAppliedPreferenceIDs = 50
)

var (
	ErrPreferenceNotFound  = notFound("No encontramos esta preferencia.").WithCode("preference_not_found")
	ErrPreferenceLimit     = conflict("Puedes guardar hasta 50 preferencias.").WithCode("preference_limit")
	ErrPreferenceDuplicate = conflict("Ya tienes una preferencia con ese texto.").WithCode("preference_duplicate").WithField("text")
	ErrPreferenceText      = invalid("La preferencia debe tener de 3 a 200 caracteres.").WithField("text")
	ErrPreferenceCategory  = invalid("La categoría no es válida.").WithField("category")
	ErrOfferNotFound       = notFound("No encontramos esta oferta.").WithCode("offer_not_found")
	ErrOfferDecided        = conflict("Esta oferta ya la decidiste.").WithCode("offer_decided")
)

type PreferenceCategory string

const (
	PreferenceLanguageTone PreferenceCategory = "language_tone"
	PreferenceContent      PreferenceCategory = "content"
	PreferenceDesign       PreferenceCategory = "design"
	PreferenceCharts       PreferenceCategory = "charts"
)

var PreferenceCategories = []PreferenceCategory{PreferenceLanguageTone, PreferenceContent, PreferenceDesign, PreferenceCharts}

func (c PreferenceCategory) Valid() bool {
	for _, known := range PreferenceCategories {
		if known == c {
			return true
		}
	}
	return false
}

type PreferenceOrigin string

const (
	OriginOffer  PreferenceOrigin = "offer"
	OriginManual PreferenceOrigin = "manual"
)

type PresentationRef struct {
	ID    int64
	Title string
}

type Preference struct {
	ID           int64
	AccountID    int64
	Category     PreferenceCategory
	Text         string
	Origin       PreferenceOrigin
	Presentation *PresentationRef
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type OfferStatus string

const (
	OfferPending   OfferStatus = "pending"
	OfferAccepted  OfferStatus = "accepted"
	OfferDismissed OfferStatus = "dismissed"
)

type Offer struct {
	ID             int64
	RunID          int64
	AccountID      int64
	PresentationID int64
	Category       PreferenceCategory
	Text           string
	Status         OfferStatus
}

func NormalizePreference(category PreferenceCategory, text string) (PreferenceCategory, string, error) {
	if !category.Valid() {
		return "", "", ErrPreferenceCategory
	}
	cleaned := singleSpaced(text)
	if textLength(cleaned) < PreferenceMinLength || textLength(cleaned) > PreferenceMaxLength || hasControl(cleaned) {
		return "", "", ErrPreferenceText
	}
	return category, cleaned, nil
}

func IsDuplicatePreference(text string, existing []Preference, ignoreID int64) bool {
	folded := Fold(text)
	for _, preference := range existing {
		if preference.ID != ignoreID && Fold(preference.Text) == folded {
			return true
		}
	}
	return false
}
