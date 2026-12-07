package domain

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

func cleanText(text string) string {
	return strings.TrimSpace(text)
}

func textLength(text string) int {
	return utf8.RuneCountInString(text)
}

func hasControl(text string) bool {
	return strings.ContainsFunc(text, func(r rune) bool {
		return unicode.IsControl(r) && r != '\n' && r != '\t'
	})
}
