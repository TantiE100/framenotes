package seed_test

import (
	"testing"

	"framenotes/api/internal/domain"
	"framenotes/api/internal/seed"
)

func TestExamplesAreValid(t *testing.T) {
	for _, deck := range seed.Examples() {
		if deck.Key == "" || deck.Title == "" || len(deck.Slides) == 0 {
			t.Fatalf("%v", deck.Key)
		}
		for _, slide := range deck.Slides {
			if err := slide.ValidateStructure(false); err != nil {
				t.Fatalf("%s: %v", deck.Key, err)
			}
		}
		if domain.BuiltinTheme(deck.Family).Family != deck.Family {
			t.Fatal(deck.Family)
		}
	}
}
