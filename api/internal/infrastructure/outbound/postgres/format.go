package postgres

import (
	"strconv"
	"strings"
)

func numberText(value float64) string {
	return strconv.FormatFloat(value, 'f', -1, 64)
}

func joinSamples(samples []string) string {
	return strings.Join(samples, ", ")
}
