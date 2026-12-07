package domain

import (
	"fmt"
	"regexp"
	"strconv"
)

var speakerMarker = regexp.MustCompile(`\{\{speaker:(\d+)\}\}`)

func SpeakerMarker(id int64) string {
	return fmt.Sprintf("{{speaker:%d}}", id)
}

func MarkerIDs(text string) []int64 {
	var ids []int64
	for _, match := range speakerMarker.FindAllStringSubmatch(text, -1) {
		id, err := strconv.ParseInt(match[1], 10, 64)
		if err == nil {
			ids = append(ids, id)
		}
	}
	return ids
}

func MarkersKnown(text string, known map[int64]bool) bool {
	for _, id := range MarkerIDs(text) {
		if !known[id] {
			return false
		}
	}
	return true
}

func RenderMarkers(text string, labels map[int64]string) string {
	return speakerMarker.ReplaceAllStringFunc(text, func(marker string) string {
		id, err := strconv.ParseInt(speakerMarker.FindStringSubmatch(marker)[1], 10, 64)
		if err != nil {
			return marker
		}
		if label, found := labels[id]; found {
			return label
		}
		return marker
	})
}
