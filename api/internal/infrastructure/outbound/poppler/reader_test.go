package poppler_test

import (
	"context"
	"testing"

	"framenotes/api/internal/infrastructure/outbound/poppler"
)

func TestPDF(t *testing.T) {
	document, err := poppler.NewReader().PDF(context.Background(), "../../../seed/assets/plan-comercial.pdf")
	if err != nil || !document.PageMarks || document.PageCount < 1 || len(document.Pages) != document.PageCount || document.Pages[0].Number != 1 {
		t.Fatalf("%+v %v", document, err)
	}
	if document.Letters() < 200 {
		t.Fatal("not enough text")
	}
}

func TestPDFFailures(t *testing.T) {
	if _, err := poppler.NewReader().PDF(context.Background(), "/no/existe.pdf"); err == nil {
		t.Fatal("missing")
	}
	cancelled, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := poppler.NewReader().PDF(cancelled, "../../../seed/assets/plan-comercial.pdf"); err == nil {
		t.Fatal("cancelled")
	}
}
