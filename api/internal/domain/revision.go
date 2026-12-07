package domain

import (
	"reflect"
	"slices"
	"time"
)

var (
	ErrRevisionNotFound = notFound("No encontramos esta versión.").WithCode("revision_not_found")
	ErrNothingToUndo    = conflict("No hay nada que deshacer.").WithCode("nothing_to_undo")
	ErrNothingToRedo    = conflict("No hay nada que rehacer.").WithCode("nothing_to_redo")
)

type Author string

const (
	AuthorUser   Author = "user"
	AuthorAgent  Author = "agent"
	AuthorSystem Author = "system"
)

type ChangeKind string

const (
	ChangeSlideCreated        ChangeKind = "slide_created"
	ChangeSlideUpdated        ChangeKind = "slide_updated"
	ChangeSlideDeleted        ChangeKind = "slide_deleted"
	ChangePresentationUpdated ChangeKind = "presentation_updated"
)

type PresentationState struct {
	Title      string
	TemplateID *int64
	Theme      Theme
}

type Change struct {
	Kind        ChangeKind
	SlideID     int64
	Before      *Slide
	After       *Slide
	BeforeState *PresentationState
	AfterState  *PresentationState
}

type Revision struct {
	ID             int64
	PresentationID int64
	Number         int64
	Author         Author
	RunID          *int64
	Summary        string
	UndoneAt       *time.Time
	CreatedAt      time.Time
	UpdatedAt      time.Time
	Changes        []Change
	CanRestore     bool
	CanRevert      bool
}

func (r Revision) SlideIDs() []int64 {
	var ids []int64
	for _, change := range r.Changes {
		if change.SlideID > 0 && !slices.Contains(ids, change.SlideID) {
			ids = append(ids, change.SlideID)
		}
	}
	return ids
}

func (c Change) contentLevel() bool {
	switch c.Kind {
	case ChangePresentationUpdated:
		return true
	case ChangeSlideUpdated:
		return c.Before.Layout != c.After.Layout || !reflect.DeepEqual(c.Before.Content, c.After.Content)
	}
	return true
}

func Diff(before, after []Slide) []Change {
	previous := map[int64]Slide{}
	for _, slide := range before {
		previous[slide.ID] = slide
	}
	current := map[int64]bool{}
	var changes []Change
	for _, slide := range after {
		slide := slide
		current[slide.ID] = true
		old, found := previous[slide.ID]
		switch {
		case slide.ID == 0 || !found:
			changes = append(changes, Change{Kind: ChangeSlideCreated, SlideID: slide.ID, After: &slide})
		case old.Position != slide.Position || old.Layout != slide.Layout || !reflect.DeepEqual(old.Content, slide.Content):
			old := old
			changes = append(changes, Change{Kind: ChangeSlideUpdated, SlideID: slide.ID, Before: &old, After: &slide})
		}
	}
	for _, slide := range before {
		if !current[slide.ID] {
			slide := slide
			changes = append(changes, Change{Kind: ChangeSlideDeleted, SlideID: slide.ID, Before: &slide})
		}
	}
	return changes
}

func (c Change) Inverse() Change {
	inverse := Change{SlideID: c.SlideID, Before: c.After, After: c.Before, BeforeState: c.AfterState, AfterState: c.BeforeState}
	switch c.Kind {
	case ChangeSlideCreated:
		inverse.Kind = ChangeSlideDeleted
	case ChangeSlideDeleted:
		inverse.Kind = ChangeSlideCreated
	default:
		inverse.Kind = c.Kind
	}
	return inverse
}

func InvertChanges(changes []Change) []Change {
	inverted := make([]Change, 0, len(changes))
	for index := len(changes) - 1; index >= 0; index-- {
		inverted = append(inverted, changes[index].Inverse())
	}
	return inverted
}

func ApplyChanges(slides []Slide, changes []Change) []Slide {
	byID := map[int64]Slide{}
	for _, slide := range slides {
		byID[slide.ID] = slide
	}
	for _, change := range changes {
		switch change.Kind {
		case ChangeSlideDeleted:
			delete(byID, change.SlideID)
		case ChangeSlideCreated, ChangeSlideUpdated:
			byID[change.SlideID] = *change.After
		}
	}
	result := make([]Slide, 0, len(byID))
	for _, slide := range byID {
		result = append(result, slide)
	}
	slices.SortFunc(result, func(a, b Slide) int { return a.Position - b.Position })
	return result
}

func MergeChanges(existing, next []Change) []Change {
	merged := slices.Clone(existing)
	for _, change := range next {
		position := -1
		for index, candidate := range merged {
			if candidate.Kind != ChangePresentationUpdated && change.Kind != ChangePresentationUpdated && candidate.SlideID == change.SlideID && change.SlideID != 0 {
				position = index
			}
			if candidate.Kind == ChangePresentationUpdated && change.Kind == ChangePresentationUpdated {
				position = index
			}
		}
		if position < 0 {
			merged = append(merged, change)
			continue
		}
		first := merged[position]
		combined := Change{Kind: change.Kind, SlideID: change.SlideID, Before: first.Before, After: change.After, BeforeState: first.BeforeState, AfterState: change.AfterState}
		switch {
		case first.Kind == ChangeSlideCreated && change.Kind == ChangeSlideDeleted:
			merged = slices.Delete(merged, position, position+1)
			continue
		case first.Kind == ChangeSlideCreated:
			combined.Kind = ChangeSlideCreated
		case change.Kind == ChangeSlideDeleted:
			combined.Kind = ChangeSlideDeleted
			combined.After = nil
		default:
			combined.Kind = first.Kind
		}
		if combined.Kind == ChangeSlideUpdated && reflect.DeepEqual(combined.Before, combined.After) {
			merged = slices.Delete(merged, position, position+1)
			continue
		}
		merged[position] = combined
	}
	return merged
}

func ContentTouched(changes []Change) map[int64]bool {
	touched := map[int64]bool{}
	for _, change := range changes {
		if change.contentLevel() {
			touched[change.SlideID] = true
		}
	}
	return touched
}

func ConflictsWith(changes []Change, later [][]Change) bool {
	mine := ContentTouched(changes)
	for _, others := range later {
		for id := range ContentTouched(others) {
			if mine[id] {
				return true
			}
		}
	}
	return false
}

func SlidePositionsLabel(slides []Slide, ids []int64) []int {
	var positions []int
	for _, slide := range slides {
		if slices.Contains(ids, slide.ID) {
			positions = append(positions, slide.Position)
		}
	}
	return positions
}

func (r Revision) MergeableWith(author Author, summary string, slideID int64, now time.Time) bool {
	if r.Author != AuthorUser || author != AuthorUser || r.UndoneAt != nil || r.Summary != summary {
		return false
	}
	if now.Sub(r.UpdatedAt) > EditMergeWindow {
		return false
	}
	return len(r.Changes) == 1 && r.Changes[0].Kind == ChangeSlideUpdated && r.Changes[0].SlideID == slideID
}

func Renumber(slides []Slide) []Slide {
	for index := range slides {
		slides[index].Position = index + 1
	}
	return slides
}

func InsertSlide(slides []Slide, position int, slide Slide) ([]Slide, error) {
	if len(slides) >= MaxSlides {
		return nil, ErrSlideLimit
	}
	if position < 1 || position > len(slides)+1 {
		position = len(slides) + 1
	}
	result := slices.Insert(slices.Clone(slides), position-1, slide)
	return Renumber(result), nil
}

func MoveSlide(slides []Slide, id int64, position int) ([]Slide, error) {
	from := slices.IndexFunc(slides, func(s Slide) bool { return s.ID == id })
	if from < 0 {
		return nil, ErrSlideNotFound
	}
	position = min(max(position, 1), len(slides))
	moving := slides[from]
	rest := slices.Delete(slices.Clone(slides), from, from+1)
	return Renumber(slices.Insert(rest, position-1, moving)), nil
}

func DeleteSlides(slides []Slide, ids []int64) ([]Slide, error) {
	kept := make([]Slide, 0, len(slides))
	for _, slide := range slides {
		if !slices.Contains(ids, slide.ID) {
			kept = append(kept, slide)
		}
	}
	if len(kept) == len(slides) {
		return nil, ErrSlideNotFound
	}
	if len(kept) < MinSlides {
		return nil, ErrLastSlide
	}
	return Renumber(kept), nil
}

func ReorderSlides(slides []Slide, ids []int64) ([]Slide, error) {
	if len(ids) != len(slides) {
		return nil, ErrSlideOrderInvalid
	}
	byID := map[int64]Slide{}
	for _, slide := range slides {
		byID[slide.ID] = slide
	}
	result := make([]Slide, 0, len(ids))
	for _, id := range ids {
		slide, found := byID[id]
		if !found {
			return nil, ErrSlideOrderInvalid
		}
		delete(byID, id)
		result = append(result, slide)
	}
	return Renumber(result), nil
}

var ErrRevisionConflictHistory = conflict("Esta versión tiene cambios posteriores sobre las mismas diapositivas; restaura la versión en su lugar.").WithCode("revision_conflict")
