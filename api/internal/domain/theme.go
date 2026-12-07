package domain

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

type Family string

const (
	FamilyAcademic  Family = "academic"
	FamilyExecutive Family = "executive"
	FamilyProposal  Family = "proposal"
	FamilyData      Family = "data"
	FamilyClass     Family = "class"
)

var Families = []Family{FamilyAcademic, FamilyExecutive, FamilyProposal, FamilyData, FamilyClass}

func (f Family) Valid() bool {
	for _, known := range Families {
		if known == f {
			return true
		}
	}
	return false
}

type Transition string

const (
	TransitionFade  Transition = "fade"
	TransitionSlide Transition = "slide"
	TransitionNone  Transition = "none"
)

type ThemeColors struct {
	Background string
	Surface    string
	Text       string
	Muted      string
	Primary    string
	OnPrimary  string
	Accent     string
	Grid       string
}

type FontPair struct {
	Web    string
	Office string
}

type ThemeFonts struct {
	Heading FontPair
	Body    FontPair
}

type Theme struct {
	Family      Family
	Colors      ThemeColors
	Palette     []string
	Fonts       ThemeFonts
	LogoAssetID *int64
	Transition  Transition
}

const minimumContrast = 4.5

func parseHex(color string) (float64, float64, float64) {
	value, _ := strconv.ParseUint(strings.TrimPrefix(color, "#"), 16, 32)
	return float64(value >> 16 & 255), float64(value >> 8 & 255), float64(value & 255)
}

func toHex(r, g, b float64) string {
	clamp := func(v float64) int { return int(math.Round(math.Min(255, math.Max(0, v)))) }
	return fmt.Sprintf("#%02X%02X%02X", clamp(r), clamp(g), clamp(b))
}

func luminance(color string) float64 {
	r, g, b := parseHex(color)
	linear := func(v float64) float64 {
		v /= 255
		if v <= 0.03928 {
			return v / 12.92
		}
		return math.Pow((v+0.055)/1.055, 2.4)
	}
	return 0.2126*linear(r) + 0.7152*linear(g) + 0.0722*linear(b)
}

func Contrast(a, b string) float64 {
	high, low := luminance(a), luminance(b)
	if low > high {
		high, low = low, high
	}
	return (high + 0.05) / (low + 0.05)
}

func Mix(from, to string, amount float64) string {
	r1, g1, b1 := parseHex(from)
	r2, g2, b2 := parseHex(to)
	return toHex(r1+(r2-r1)*amount, g1+(g2-g1)*amount, b1+(b2-b1)*amount)
}

func saturation(color string) float64 {
	r, g, b := parseHex(color)
	high, low := math.Max(r, math.Max(g, b)), math.Min(r, math.Min(g, b))
	if high == 0 {
		return 0
	}
	return (high - low) / high
}

func readableOn(background string) string {
	if Contrast("#FFFFFF", background) >= Contrast("#111111", background) {
		return "#FFFFFF"
	}
	return "#111111"
}

func EnsureContrast(color, background string) (string, bool) {
	if Contrast(color, background) >= minimumContrast {
		return color, false
	}
	target := "#000000"
	if luminance(background) < 0.4 {
		target = "#FFFFFF"
	}
	for step := 1; step <= 20; step++ {
		adjusted := Mix(color, target, float64(step)/20)
		if Contrast(adjusted, background) >= minimumContrast {
			return adjusted, true
		}
	}
	return target, true
}

func (t Theme) Validate() error {
	checks := [][2]string{{t.Colors.Text, t.Colors.Background}, {t.Colors.OnPrimary, t.Colors.Primary}, {t.Colors.Text, t.Colors.Surface}}
	for _, pair := range checks {
		if Contrast(pair[0], pair[1]) < minimumContrast {
			return invalid("El tema no cumple el contraste AA entre " + pair[0] + " y " + pair[1] + ".")
		}
	}
	return nil
}
