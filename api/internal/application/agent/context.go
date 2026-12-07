package agent

import (
	"fmt"
	"sort"
	"strings"

	"framenotes/api/internal/domain"
)

func sortedDatasets(catalog map[int64]domain.Dataset) []domain.Dataset {
	datasets := make([]domain.Dataset, 0, len(catalog))
	for _, dataset := range catalog {
		datasets = append(datasets, dataset)
	}
	sort.Slice(datasets, func(i, j int) bool { return datasets[i].ID < datasets[j].ID })
	return datasets
}

func describeElement(slide domain.Slide, element domain.Element) string {
	resolve := slide.Content.ResolveMarks
	switch element.Type {
	case domain.ElementTitle, domain.ElementText:
		return fmt.Sprintf("%s %s (%s): %q", element.ID, element.Type, element.Slot, resolve(element.Text))
	case domain.ElementBullets:
		items := make([]string, len(element.Items))
		for index, item := range element.Items {
			items[index] = resolve(item)
		}
		heading := ""
		if element.Heading != nil {
			heading = *element.Heading + ": "
		}
		return fmt.Sprintf("%s bullets (%s): %s%s", element.ID, element.Slot, heading, strings.Join(items, " | "))
	case domain.ElementChart:
		return fmt.Sprintf("%s chart %s (%s): categoría %s, %d categorías, datos de la tabla %d", element.ID, element.ChartType, element.Slot, element.Category, len(element.Data.Categories), element.Query.DatasetID)
	case domain.ElementStat:
		figure := slide.Content.Figures[element.Figure]
		comparison := ""
		if element.Comparison != nil {
			comparison = " · " + resolve(*element.Comparison)
		}
		return fmt.Sprintf("%s stat (%s): %s, %s%s", element.ID, element.Slot, figure.Text, element.Label, comparison)
	case domain.ElementTable:
		kind := "manual"
		if element.Query != nil {
			kind = fmt.Sprintf("de la tabla %d", element.Query.DatasetID)
		}
		return fmt.Sprintf("%s table (%s, %s): %s; %d filas", element.ID, element.Slot, kind, strings.Join(element.Header, " | "), len(element.Rows))
	case domain.ElementQuote:
		return fmt.Sprintf("%s quote (%s): %q", element.ID, element.Slot, resolve(element.Text))
	case domain.ElementImage:
		return fmt.Sprintf("%s image (%s): imagen %d, %s", element.ID, element.Slot, element.AssetID, element.Alt)
	}
	return fmt.Sprintf("%s icon (%s): %s", element.ID, element.Slot, element.Name)
}

func describeDeck(slides []domain.Slide) string {
	var builder strings.Builder
	for _, slide := range slides {
		fmt.Fprintf(&builder, "Diapositiva %d (id %d, diseño %s)\n", slide.Position, slide.ID, slide.Layout)
		for _, element := range slide.Content.Elements {
			builder.WriteString("  " + describeElement(slide, element) + "\n")
		}
		if slide.Content.Notes != "" {
			fmt.Fprintf(&builder, "  notas: %s\n", slide.Content.Notes)
		}
	}
	return builder.String()
}

func userTurn(e *execution, slides []domain.Slide) string {
	var builder strings.Builder
	fmt.Fprintf(&builder, "# Presentación actual: «%s»\n%s\n", e.presentation.Title, describeDeck(slides))
	if e.run.Selection != nil {
		for _, slide := range slides {
			if slide.ID == e.run.Selection.SlideID {
				fmt.Fprintf(&builder, "# Selección\nLa persona seleccionó %s.\n\n", e.run.Selection.Describe(&slide))
			}
		}
	}
	builder.WriteString("# Pedido\n" + e.run.Request + "\n")
	if e.run.Kind == domain.RunGenerate {
		builder.WriteString("\nConsulta lo que necesites, fija el esquema con set_outline y crea cada diapositiva con create_slide.\n")
	} else if e.run.Confirmed {
		builder.WriteString("\nLa persona confirmó los cambios que propusiste: hazlos ahora.\n")
	}
	return builder.String()
}
