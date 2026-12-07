package seed

import (
	"framenotes/api/internal/application/example"
	"framenotes/api/internal/domain"
)

func title(id, text string) domain.Element {
	return domain.Element{ID: id, Type: domain.ElementTitle, Slot: domain.SlotTitle, Text: text}
}

func text(id string, slot domain.Slot, value string) domain.Element {
	return domain.Element{ID: id, Type: domain.ElementText, Slot: slot, Text: value}
}

func bullets(id string, slot domain.Slot, heading string, items ...string) domain.Element {
	element := domain.Element{ID: id, Type: domain.ElementBullets, Slot: slot, Items: items}
	if heading != "" {
		element.Heading = &heading
	}
	return element
}

func fixed(layout domain.Layout, elements ...domain.Element) domain.Slide {
	return domain.NewSlide(layout, domain.Content{Elements: elements})
}

func Examples() []example.Deck {
	table := domain.Element{ID: "e2", Type: domain.ElementTable, Slot: domain.SlotTable, Header: []string{"Mes", "Ventas (Bs)"}, Rows: [][]string{{"Enero", "120 000"}, {"Febrero", "135 000"}, {"Marzo", "150 000"}}}
	return []example.Deck{
		{
			Key: "defensa-proyecto", Title: "Defensa de un proyecto de reciclaje", Description: "Cinco láminas para defender un proyecto universitario: problema, objetivos y presupuesto.", Audience: "student", Family: domain.FamilyAcademic,
			Slides: []domain.Slide{
				fixed(domain.LayoutCover, title("e1", "Defensa de un proyecto de reciclaje"), text("e2", domain.SlotSubtitle, "Proyecto de aula · Ingeniería")),
				fixed(domain.LayoutTitleText, title("e1", "El problema"), bullets("e2", domain.SlotBody, "", "Los residuos del campus no se separan", "Faltan contenedores diferenciados", "No hay seguimiento semanal")),
				fixed(domain.LayoutTwoColumns, title("e1", "Objetivos"), bullets("e2", domain.SlotLeft, "General", "Separar los residuos en origen"), bullets("e3", domain.SlotRight, "Específicos", "Instalar puntos de separación", "Capacitar al personal", "Medir cada semana")),
				fixed(domain.LayoutClosing, title("e1", "Gracias"), text("e2", domain.SlotSubtitle, "Preguntas del tribunal")),
			},
		},
		{
			Key: "informe-ventas", Title: "Informe trimestral de ventas", Description: "Un informe corto para el directorio con la tabla de ventas por mes y los próximos pasos.", Audience: "business", Family: domain.FamilyExecutive,
			Slides: []domain.Slide{
				fixed(domain.LayoutCover, title("e1", "Informe trimestral de ventas"), text("e2", domain.SlotSubtitle, "Gerencia comercial")),
				fixed(domain.LayoutTable, title("e1", "Ventas por mes"), table),
				fixed(domain.LayoutTitleText, title("e1", "Próximos pasos"), bullets("e2", domain.SlotBody, "", "Reforzar las rutas con mejor desempeño", "Revisar los descuentos del trimestre")),
				fixed(domain.LayoutQuote, domain.Element{ID: "e1", Type: domain.ElementQuote, Slot: domain.SlotQuote, Text: "Lo que no se mide no se mejora."}),
			},
		},
	}
}
