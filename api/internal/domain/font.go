package domain

import "strings"

type FontMatchKind string

const (
	FontSame        FontMatchKind = "same"
	FontMetricClone FontMatchKind = "metric_clone"
	FontSubstitute  FontMatchKind = "substitute"
)

type FontRole string

const (
	FontHeading FontRole = "heading"
	FontBody    FontRole = "body"
)

type FontMatch struct {
	Role     FontRole
	Original string
	Web      string
	Office   string
	Match    FontMatchKind
}

var bundledFonts = []string{"Montserrat", "Open Sans", "Roboto", "Lato", "Inter", "Poppins", "Source Sans 3", "Source Serif 4", "Merriweather", "Nunito"}

var metricClones = map[string]string{
	"calibri": "Carlito", "calibri light": "Carlito", "cambria": "Caladea", "arial": "Arimo", "helvetica": "Arimo",
	"times new roman": "Tinos", "courier new": "Cousine", "georgia": "Gelasio",
}

var serifHints = []string{"times", "georgia", "garamond", "palatino", "book", "century", "cambria", "serif", "minion", "didot", "baskerville"}
var monoHints = []string{"courier", "mono", "consolas", "code", "menlo"}

const (
	fallbackSans  = "Inter"
	fallbackSerif = "Source Serif 4"
	fallbackMono  = "Cousine"
)

func MatchFont(role FontRole, original string) FontMatch {
	name := strings.TrimSpace(original)
	lower := strings.ToLower(name)
	for _, bundled := range bundledFonts {
		if strings.ToLower(bundled) == lower {
			return FontMatch{Role: role, Original: name, Web: bundled, Office: bundled, Match: FontSame}
		}
	}
	if clone, found := metricClones[lower]; found {
		return FontMatch{Role: role, Original: name, Web: clone, Office: name, Match: FontMetricClone}
	}
	fallback := fallbackSans
	switch {
	case containsAny(lower, monoHints):
		fallback = fallbackMono
	case containsAny(lower, serifHints) && !strings.Contains(lower, "sans"):
		fallback = fallbackSerif
	}
	return FontMatch{Role: role, Original: name, Web: fallback, Office: fallback, Match: FontSubstitute}
}

func containsAny(text string, hints []string) bool {
	for _, hint := range hints {
		if strings.Contains(text, hint) {
			return true
		}
	}
	return false
}

func (m FontMatch) Note() string {
	switch m.Match {
	case FontMetricClone:
		return m.Original + " se muestra con " + m.Web + ", que tiene las mismas medidas."
	case FontSubstitute:
		return m.Original + " no está disponible; usamos " + m.Web + "."
	}
	return ""
}
