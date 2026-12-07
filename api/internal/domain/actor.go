package domain

type ActorKind string

const (
	ActorKindEditor   ActorKind = "editor"
	ActorKindReviewer ActorKind = "reviewer"
)

const ReviewerNameMaxLength = 80

var (
	ErrReviewerNameRequired = invalid("Escribe tu nombre para continuar.").WithField("author")
	ErrReviewerNameTooLong  = invalid("El nombre puede tener hasta 80 caracteres.").WithField("author")
	ErrActionForbidden      = forbidden("No tienes permiso para hacer esto.").WithCode("forbidden")
)

type Actor struct {
	Kind     ActorKind
	EditorID int64
}

type ProjectAccess struct {
	ProjectID int64
	Actor     Actor
}

func (a Actor) IsEditor() bool {
	return a.Kind == ActorKindEditor
}

func (a Actor) IsReviewer() bool {
	return a.Kind == ActorKindReviewer
}

func NormalizeReviewerName(name string) (string, error) {
	cleaned := cleanText(name)
	switch {
	case cleaned == "" || hasControl(cleaned):
		return "", ErrReviewerNameRequired
	case textLength(cleaned) > ReviewerNameMaxLength:
		return "", ErrReviewerNameTooLong
	}
	return cleaned, nil
}
