package domain

import (
	"slices"
	"sort"
	"strings"
	"time"
)

var (
	ErrTemplateNotFound = notFound("No encontramos esta plantilla.").WithCode("template_not_found")
	ErrTemplateLimit    = conflict("Puedes tener hasta 20 plantillas propias.").WithCode("template_limit")
	ErrBuiltinTemplate  = conflict("Las plantillas incluidas no se pueden cambiar ni borrar.").WithCode("builtin_template")
	ErrTemplateName     = invalid("El nombre de la plantilla debe tener de 1 a 120 caracteres.").WithField("name")
	ErrFamilyInvalid    = invalid("La familia de diseños no es válida.").WithField("family")
	ErrPPTXUnreadable   = invalid("No pudimos leer este PPTX.").WithCode("unreadable_file").WithField("upload_id")
)

type TemplateOrigin string

const (
	TemplateBuiltin      TemplateOrigin = "builtin"
	TemplatePPTX         TemplateOrigin = "pptx"
	TemplatePresentation TemplateOrigin = "presentation"
)

type ImportReport struct {
	ColorsFrom       string
	Fonts            []FontMatch
	LogoFound        bool
	ContrastAdjusted bool
	Notes            []string
}

type Template struct {
	ID           int64
	AccountID    *int64
	BuiltinKey   *Family
	Name         string
	Theme        Theme
	LogoAssetID  *int64
	Origin       TemplateOrigin
	ImportReport *ImportReport
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

func (t Template) Own() bool {
	return t.AccountID != nil
}

func NormalizeTemplateName(name string) (string, error) {
	cleaned := singleSpaced(name)
	if cleaned == "" || textLength(cleaned) > PresentationTitleMaxLength || hasControl(cleaned) {
		return "", ErrTemplateName
	}
	return cleaned, nil
}

type BuiltinTemplate struct {
	Key   Family
	Name  string
	Theme Theme
}

func builtinFonts(heading, headingOffice, body, bodyOffice string) ThemeFonts {
	return ThemeFonts{Heading: FontPair{Web: heading, Office: headingOffice}, Body: FontPair{Web: body, Office: bodyOffice}}
}

func BuiltinTemplates() []BuiltinTemplate {
	return []BuiltinTemplate{
		{FamilyAcademic, "Académica", Theme{
			Family: FamilyAcademic, Transition: TransitionFade,
			Colors:  ThemeColors{Background: "#FFFFFF", Surface: "#F3F0E8", Text: "#1D2433", Muted: "#5E6677", Primary: "#1F3A5F", OnPrimary: "#FFFFFF", Accent: "#B8862B", Grid: "#D9D5CA"},
			Palette: []string{"#1F3A5F", "#B8862B", "#4F7CAC", "#8C3B3B", "#5B8266", "#7A6A9B"},
			Fonts:   builtinFonts("Source Serif 4", "Source Serif 4", "Source Sans 3", "Source Sans 3"),
		}},
		{FamilyExecutive, "Ejecutiva", Theme{
			Family: FamilyExecutive, Transition: TransitionSlide,
			Colors:  ThemeColors{Background: "#FFFFFF", Surface: "#F4F5F7", Text: "#0F172A", Muted: "#64748B", Primary: "#0F172A", OnPrimary: "#FFFFFF", Accent: "#E8590C", Grid: "#E2E8F0"},
			Palette: []string{"#0F172A", "#E8590C", "#94A3B8", "#0E7490", "#CBD5E1", "#D97706"},
			Fonts:   builtinFonts("Inter", "Inter", "Inter", "Inter"),
		}},
		{FamilyProposal, "Propuesta", Theme{
			Family: FamilyProposal, Transition: TransitionSlide,
			Colors:  ThemeColors{Background: "#FFF7EA", Surface: "#FFFFFF", Text: "#141414", Muted: "#4B4B4B", Primary: "#D9381E", OnPrimary: "#FFFFFF", Accent: "#FFC21A", Grid: "#E6DAC4"},
			Palette: []string{"#D9381E", "#141414", "#FFC21A", "#0F766E", "#2563EB", "#EC4899"},
			Fonts:   builtinFonts("Montserrat", "Montserrat", "Open Sans", "Open Sans"),
		}},
		{FamilyData, "Informe de datos", Theme{
			Family: FamilyData, Transition: TransitionFade,
			Colors:  ThemeColors{Background: "#FFFFFF", Surface: "#F1F4F8", Text: "#0B1220", Muted: "#5B6778", Primary: "#0B3B66", OnPrimary: "#FFFFFF", Accent: "#F26B0F", Grid: "#D3DAE4"},
			Palette: []string{"#0B3B66", "#F26B0F", "#2E9CCA", "#7A8B99", "#3D8B5F", "#B5455C"},
			Fonts:   builtinFonts("Roboto", "Roboto", "Roboto", "Roboto"),
		}},
		{FamilyClass, "Clase", Theme{
			Family: FamilyClass, Transition: TransitionSlide,
			Colors:  ThemeColors{Background: "#FFF8EC", Surface: "#FFFFFF", Text: "#2B2118", Muted: "#6E5F50", Primary: "#D4572B", OnPrimary: "#FFFFFF", Accent: "#1F8A70", Grid: "#EADFCB"},
			Palette: []string{"#D4572B", "#1F8A70", "#F2B134", "#3E6FB0", "#8E5BA8", "#6F8F3A"},
			Fonts:   builtinFonts("Nunito", "Nunito", "Nunito", "Nunito"),
		}},
	}
}

var officeAccents = []string{"4472C4", "156082", "4F81BD", "5B9BD5"}

type PPTXImage struct {
	Hash   string
	Area   float64
	Master bool
	Spot   string
	Data   []byte
	Type   string
	Width  int
	Height int
}

type PPTXFacts struct {
	ThemeColors map[string]string
	MajorFont   string
	MinorFont   string
	Fills       map[string]float64
	Backgrounds map[string]float64
	TextColors  map[string]float64
	Fonts       map[string]float64
	Images      []PPTXImage
	Slides      int
}

func rankedKeys(counts map[string]float64) []string {
	keys := make([]string, 0, len(counts))
	for key := range counts {
		keys = append(keys, key)
	}
	sort.Slice(keys, func(i, j int) bool {
		if counts[keys[i]] != counts[keys[j]] {
			return counts[keys[i]] > counts[keys[j]]
		}
		return keys[i] < keys[j]
	})
	return keys
}

func (f PPTXFacts) defaultTheme() bool {
	return slices.Contains(officeAccents, strings.ToUpper(f.ThemeColors["accent1"]))
}

func (f PPTXFacts) FindLogo() *PPTXImage {
	best := -1
	for index, image := range f.Images {
		if image.Area >= 0.08 {
			continue
		}
		spots := 0
		for _, other := range f.Images {
			if other.Hash == image.Hash && other.Spot == image.Spot {
				spots++
			}
		}
		repeated := f.Slides > 0 && float64(spots) >= 0.5*float64(f.Slides)
		if image.Master || repeated {
			if best < 0 || f.Images[best].Area < image.Area {
				best = index
			}
		}
	}
	if best < 0 {
		return nil
	}
	return &f.Images[best]
}

func BuildImportedTheme(facts PPTXFacts, family Family) (Theme, ImportReport, error) {
	base := BuiltinTheme(family)
	if base.Family == "" {
		return Theme{}, ImportReport{}, ErrFamilyInvalid
	}
	report := ImportReport{ColorsFrom: "theme"}
	var palette []string
	if facts.defaultTheme() {
		report.ColorsFrom = "slides"
		for _, key := range rankedKeys(facts.Fills) {
			color := "#" + strings.ToUpper(key)
			if saturation(color) > 0.25 && luminance(color) > 0.02 && luminance(color) < 0.7 {
				palette = append(palette, color)
			}
		}
	} else {
		for _, key := range []string{"accent1", "accent2", "accent3", "accent4", "accent5", "accent6"} {
			if value := facts.ThemeColors[key]; value != "" {
				palette = append(palette, "#"+strings.ToUpper(value))
			}
		}
	}
	for _, color := range base.Palette {
		if len(palette) >= len(base.Palette) {
			break
		}
		if !slices.Contains(palette, color) {
			palette = append(palette, color)
		}
	}
	palette = palette[:len(base.Palette)]
	theme := base
	theme.Palette = palette
	theme.Colors.Primary = palette[0]
	theme.Colors.Accent = palette[1]
	background := base.Colors.Background
	if ranked := rankedKeys(facts.Backgrounds); len(ranked) > 0 {
		background = "#" + strings.ToUpper(ranked[0])
	} else if !facts.defaultTheme() && facts.ThemeColors["lt1"] != "" {
		background = "#" + strings.ToUpper(facts.ThemeColors["lt1"])
	}
	text := base.Colors.Text
	if ranked := rankedKeys(facts.TextColors); len(ranked) > 0 {
		text = "#" + strings.ToUpper(ranked[0])
	} else if !facts.defaultTheme() && facts.ThemeColors["dk1"] != "" {
		text = "#" + strings.ToUpper(facts.ThemeColors["dk1"])
	}
	adjusted := false
	if luminance(background) < 0.2 {
		background = base.Colors.Background
	}
	var changed bool
	text, changed = EnsureContrast(text, background)
	adjusted = adjusted || changed
	theme.Colors.Background = background
	theme.Colors.Text = text
	theme.Colors.OnPrimary = readableOn(theme.Colors.Primary)
	theme.Colors.Surface = Mix(background, text, 0.04)
	theme.Colors.Muted, changed = EnsureContrast(Mix(text, background, 0.35), background)
	adjusted = adjusted || changed
	theme.Colors.Grid = Mix(background, text, 0.14)
	if Contrast(text, theme.Colors.Surface) < minimumContrast {
		theme.Colors.Surface = background
	}
	heading, body := facts.MajorFont, facts.MinorFont
	if facts.defaultTheme() || heading == "" || body == "" {
		ranked := rankedKeys(facts.Fonts)
		if len(ranked) > 0 {
			body, heading = ranked[0], ranked[0]
		}
		if len(ranked) > 1 {
			heading = ranked[1]
		}
	}
	if heading == "" {
		heading = base.Fonts.Heading.Web
	}
	if body == "" {
		body = base.Fonts.Body.Web
	}
	headingMatch, bodyMatch := MatchFont(FontHeading, heading), MatchFont(FontBody, body)
	theme.Fonts = ThemeFonts{
		Heading: FontPair{Web: headingMatch.Web, Office: headingMatch.Office},
		Body:    FontPair{Web: bodyMatch.Web, Office: bodyMatch.Office},
	}
	report.Fonts = []FontMatch{headingMatch, bodyMatch}
	report.ContrastAdjusted = adjusted
	report.LogoFound = facts.FindLogo() != nil
	for _, match := range report.Fonts {
		if note := match.Note(); note != "" {
			report.Notes = append(report.Notes, note)
		}
	}
	if adjusted {
		report.Notes = append(report.Notes, "Oscurecimos o aclaramos un color de texto para que se lea con contraste AA.")
	}
	if !report.LogoFound {
		report.Notes = append(report.Notes, "No encontramos un logo en el PPTX.")
	}
	return theme, report, nil
}

func BuiltinTheme(family Family) Theme {
	for _, template := range BuiltinTemplates() {
		if template.Key == family {
			return template.Theme
		}
	}
	return Theme{}
}
