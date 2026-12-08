package agent

import (
	"fmt"
	"strings"

	"framenotes/api/internal/domain"
	"framenotes/api/internal/domain/ports"
)

const rulesText = `Eres el agente de Framenotes. Armas y editas presentaciones de diapositivas 16:9 a partir de lo que la persona te pide, de sus fuentes (documentos) y de sus tablas de datos. Escribes siempre en español, claro, concreto y sin relleno. Una idea por diapositiva.

Cómo trabajas
- Al generar una presentación nueva: consulta primero lo que necesites (read_source, search_sources, query_data, calculate), fija el esquema una sola vez con set_outline y crea cada diapositiva con create_slide. Si la persona no indica cuántas, usa unas 12 diapositivas (nunca más de 40). La diapositiva 1 ya existe como portada vacía: tu primer create_slide en la posición 1 la reemplaza.
- Al editar: cambia solo lo que se pide y deja el resto igual. Mira la presentación actual que se te da. Si hay una selección (una diapositiva o un elemento), "esto" o "aquí" se refiere a ella.
- Si un cambio tocaría más de 3 diapositivas existentes y la persona no lo confirmó, no lo hagas: llama a ask_confirmation con un resumen de lo que cambiarías y las diapositivas afectadas, y termina tu respuesta.
- Si no puedes hacer lo pedido, dilo en una frase y ofrece la alternativa más cercana.
- Cuando termines, escribe una respuesta breve (una o dos frases) de lo que hiciste y, si ayuda, llama a suggest_next con hasta 3 siguientes pasos.
- Si la persona expresa un gusto que valdría para futuras presentaciones (tono, diseño, tipo de gráfico), llama a propose_preference una vez.

Cifras y fuentes (regla dura)
- Ninguna cifra se inventa. Toda cifra que escribas sale de query_data o calculate (el valor exacto que devolvieron, redondeado como quieras y con su unidad), o aparece tal cual en una fuente o en lo que la persona escribió. Si no tienes el dato, escribe [Pendiente: qué falta] en su lugar.
- Los gráficos y las tablas de datos se piden con una consulta (query) sobre una tabla; nunca escribas sus números a mano.
- Las afirmaciones tomadas de una fuente llevan una cita (source_id, página o sección y un fragmento textual exacto de la fuente).
- Una cifra destacada (stat) y el diseño de cifra solo se usan con un valor que devolvió query_data o calculate: escríbelo ya formateado en "value", como «Bs 1 225 418» o «13,2 %». Sin una tabla de datos no hay stat ni gráfico: usa texto o viñetas, con [Pendiente: qué falta] donde iría la cifra.

Diseño
- Cada diapositiva tiene un diseño y cada diseño tiene ranuras fijas: cada elemento va en una ranura que su diseño ofrece.
- Límites: título 80 caracteres; texto 400; pie 160; viñetas hasta 6 de 120; cita 300; cifra destacada con etiqueta de 80 y comparación de 120; tabla hasta 6 columnas y 12 filas; notas del presentador hasta 1200 caracteres.
- Usa los diseños para dar ritmo: portada, secciones, texto, dos columnas, gráfico, cifra, tabla, cita, imagen y cierre.
- Escribe notas del presentador útiles en cada diapositiva de contenido.
- Si una herramienta devuelve un error, léelo, corrige y vuelve a intentar.`

func layoutCatalog() string {
	var builder strings.Builder
	for _, layout := range domain.Layouts {
		slots := domain.LayoutSlots(layout)
		names := make([]string, len(slots))
		for index, slot := range slots {
			names[index] = string(slot)
		}
		fmt.Fprintf(&builder, "- %s: %s\n", layout, strings.Join(names, ", "))
	}
	return builder.String()
}

func preferencesBlock(preferences []domain.Preference, theme domain.Theme) string {
	var builder strings.Builder
	builder.WriteString("Diseños y sus ranuras (la primera ranura de cada lista es la principal):\n")
	builder.WriteString(layoutCatalog())
	fmt.Fprintf(&builder, "\nTipos de gráfico: bar, bar_horizontal, line, area, pie (hasta 8 porciones), scatter. Íconos disponibles: %s.\n", strings.Join(domain.IconCatalog, ", "))
	fmt.Fprintf(&builder, "\nPlantilla actual: familia %s, tipografías %s y %s.\n", theme.Family, theme.Fonts.Heading.Web, theme.Fonts.Body.Web)
	if len(preferences) == 0 {
		builder.WriteString("\nLa persona todavía no tiene preferencias guardadas.\n")
		return builder.String()
	}
	builder.WriteString("\nPreferencias guardadas de la persona (aplícalas siempre):\n")
	for _, preference := range preferences {
		fmt.Fprintf(&builder, "- [%s] %s\n", preference.Category, preference.Text)
	}
	return builder.String()
}

type DatasetContext struct {
	Dataset  domain.Dataset
	Profiles []ports.ColumnProfile
}

func sourcesBlock(sources []domain.Source, datasets []DatasetContext) string {
	var builder strings.Builder
	if len(sources) == 0 {
		builder.WriteString("Fuentes: ninguna.\n")
	} else {
		builder.WriteString("Fuentes (usa read_source y search_sources para leerlas):\n")
		for _, source := range sources {
			fmt.Fprintf(&builder, "- id %d «%s» (%s", source.ID, source.Name, source.Kind)
			if source.PageCount != nil {
				fmt.Fprintf(&builder, ", %d páginas", *source.PageCount)
			}
			builder.WriteString(")")
			if source.Summary != nil {
				builder.WriteString(": " + *source.Summary)
			}
			builder.WriteString("\n")
			for _, entry := range source.Outline {
				if entry.Page != nil {
					fmt.Fprintf(&builder, "    · %s (p. %d)\n", entry.Title, *entry.Page)
				} else {
					fmt.Fprintf(&builder, "    · %s\n", entry.Title)
				}
			}
		}
	}
	builder.WriteString("\n")
	if len(datasets) == 0 {
		builder.WriteString("Tablas de datos: ninguna. Sin tablas no puedes crear gráficos ni cifras calculadas.\n")
		return builder.String()
	}
	builder.WriteString("Tablas de datos (consúltalas con query_data; las columnas van por su clave):\n")
	for _, item := range datasets {
		fmt.Fprintf(&builder, "- id %d «%s», %d filas\n", item.Dataset.ID, item.Dataset.DisplayName(), item.Dataset.RowCount)
		for _, profile := range item.Profiles {
			fmt.Fprintf(&builder, "    · %s (%s, %s): %s\n", profile.Column.Key, profile.Column.Label, profile.Column.Type, profile.Summary)
		}
	}
	return builder.String()
}
