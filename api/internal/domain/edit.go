package domain

import (
	"fmt"
	"slices"
)

type EditOp string

const (
	EditSetText   EditOp = "set_text"
	EditSetItems  EditOp = "set_items"
	EditSetQuote  EditOp = "set_quote"
	EditSetNotes  EditOp = "set_notes"
	EditSetLayout EditOp = "set_layout"
	EditSetChart  EditOp = "set_chart"
	EditSetTable  EditOp = "set_table"
	EditSetImage  EditOp = "set_image"
	EditRemove    EditOp = "remove_element"
)

type SlideEdit struct {
	Op        EditOp
	ElementID string
	Text      string
	Heading   *string
	Items     []string
	Author    *string
	Notes     string
	Layout    Layout
	ChartType ChartType
	Query     *DataQuery
	Category  string
	Series    *string
	Unit      *string
	Header    []string
	Rows      [][]string
	Slot      Slot
	AssetID   int64
	Alt       string
}

var (
	ErrEditOp         = invalid("La edición no existe.").WithField("edits")
	ErrTitleRemove    = invalid("Un título no se puede quitar.").WithField("edits")
	ErrEditElement    = invalid("Esa edición no corresponde al tipo del elemento.").WithField("edits")
	ErrEditTableQuery = invalid("Esta tabla se llena desde una consulta; cambia los datos, no las celdas.").WithField("edits")
)

func (e EditOp) Valid() bool {
	return slices.Contains([]EditOp{EditSetText, EditSetItems, EditSetQuote, EditSetNotes, EditSetLayout, EditSetChart, EditSetTable, EditSetImage, EditRemove}, e)
}

func (s Slide) ApplyEdit(edit SlideEdit) (Slide, error) {
	next := s.Clone()
	if edit.Op == EditSetNotes {
		next.Content.Notes = edit.Notes
		return next, nil
	}
	if edit.Op == EditSetLayout {
		if !edit.Layout.Valid() {
			return Slide{}, invalid("El diseño «" + string(edit.Layout) + "» no existe. Los diseños son: " + layoutNames() + ".").WithField("edits")
		}
		return next.WithLayout(edit.Layout), nil
	}
	if edit.Op == EditSetImage {
		return next.setImage(edit)
	}
	index, found := next.Content.Element(edit.ElementID)
	if !found {
		return Slide{}, ErrElementNotFound
	}
	element := &next.Content.Elements[index]
	switch edit.Op {
	case EditSetText:
		if element.Type != ElementTitle && element.Type != ElementText {
			return Slide{}, ErrEditElement
		}
		element.Text = edit.Text
	case EditSetItems:
		if element.Type != ElementBullets {
			return Slide{}, ErrEditElement
		}
		element.Heading, element.Items = edit.Heading, edit.Items
	case EditSetQuote:
		if element.Type != ElementQuote {
			return Slide{}, ErrEditElement
		}
		element.Text, element.Author = edit.Text, edit.Author
	case EditSetChart:
		if element.Type != ElementChart {
			return Slide{}, ErrEditElement
		}
		element.ChartType, element.Query, element.Category, element.Series, element.Unit = edit.ChartType, edit.Query, edit.Category, edit.Series, edit.Unit
	case EditSetTable:
		if element.Type != ElementTable {
			return Slide{}, ErrEditElement
		}
		if element.Query != nil {
			return Slide{}, ErrEditTableQuery
		}
		element.Header, element.Rows = edit.Header, edit.Rows
	case EditRemove:
		if element.Type == ElementTitle {
			return Slide{}, ErrTitleRemove
		}
		next.Content.Elements = slices.Delete(next.Content.Elements, index, index+1)
	default:
		return Slide{}, ErrEditOp
	}
	if edit.Op != EditRemove {
		if err := element.Validate(); err != nil {
			return Slide{}, err
		}
	}
	next.Content.PruneFigures()
	return next, nil
}

func (s Slide) setImage(edit SlideEdit) (Slide, error) {
	if !slices.Contains(LayoutSlots(s.Layout), edit.Slot) || !SlotAccepts(edit.Slot, ElementImage) {
		return Slide{}, invalid(fmt.Sprintf("El diseño %s no tiene una ranura de imagen «%s».", s.Layout, edit.Slot)).WithField("edits")
	}
	image := Element{Type: ElementImage, Slot: edit.Slot, AssetID: edit.AssetID, Alt: edit.Alt}
	if err := image.Validate(); err != nil {
		return Slide{}, err
	}
	next := s.Clone()
	replaced := false
	for index := range next.Content.Elements {
		if next.Content.Elements[index].Slot == edit.Slot {
			image.ID = next.Content.Elements[index].ID
			next.Content.Elements[index] = image
			replaced = true
		}
	}
	if !replaced {
		image.ID = next.Content.NextElementID()
		next.Content.Elements = append(next.Content.Elements, image)
	}
	next.Content.PruneFigures()
	return next, nil
}

func (c *Content) PruneFigures() {
	used := map[string]bool{}
	for _, element := range c.Elements {
		if element.Type == ElementStat {
			used[element.Figure] = true
		}
		for _, text := range element.Texts() {
			for _, mark := range markPattern.FindAllString(text, -1) {
				used[mark[2:len(mark)-2]] = true
			}
		}
	}
	for key := range c.Figures {
		if !used[key] {
			delete(c.Figures, key)
		}
	}
}

func EditSummary(edits []SlideEdit, slide Slide, position int) string {
	if len(edits) != 1 {
		return fmt.Sprintf("Editó la diapositiva %d", position)
	}
	edit := edits[0]
	element := Element{}
	if index, found := slide.Content.Element(edit.ElementID); found {
		element = slide.Content.Elements[index]
	}
	switch edit.Op {
	case EditSetText:
		if element.Type == ElementTitle {
			return fmt.Sprintf("Editó el título de la diapositiva %d", position)
		}
		return fmt.Sprintf("Editó el texto de la diapositiva %d", position)
	case EditSetItems:
		return fmt.Sprintf("Editó las viñetas de la diapositiva %d", position)
	case EditSetQuote:
		return fmt.Sprintf("Editó la cita de la diapositiva %d", position)
	case EditSetNotes:
		return fmt.Sprintf("Editó las notas de la diapositiva %d", position)
	case EditSetLayout:
		return fmt.Sprintf("Cambió el diseño de la diapositiva %d", position)
	case EditSetChart:
		return fmt.Sprintf("Editó el gráfico de la diapositiva %d", position)
	case EditSetTable:
		return fmt.Sprintf("Editó la tabla de la diapositiva %d", position)
	case EditSetImage:
		return fmt.Sprintf("Cambió la imagen de la diapositiva %d", position)
	}
	return fmt.Sprintf("Quitó un elemento de la diapositiva %d", position)
}
