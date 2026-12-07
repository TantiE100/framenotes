package render_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"framenotes/api/internal/domain"
	"framenotes/api/internal/domain/ports"
	"framenotes/api/internal/infrastructure/outbound/render"
)

func document(format domain.ExportFormat) ports.RenderDocument {
	return ports.RenderDocument{
		Format: format, Title: "Titulo", Author: "Autora", Theme: domain.BuiltinTheme(domain.FamilyAcademic),
		Slides: []domain.Slide{domain.EmptyCover("Portada")},
		Images: map[int64]ports.RenderImage{7: {MediaType: "image/png", Data: []byte("png")}},
	}
}

func TestRenderPostsTheDocument(t *testing.T) {
	var path string
	var received map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path = r.URL.Path
		json.NewDecoder(r.Body).Decode(&received)
		w.Write([]byte("%PDF-bytes"))
	}))
	defer server.Close()
	data, err := render.NewClient(server.URL+"/").Render(context.Background(), document(domain.ExportPDF))
	if err != nil || string(data) != "%PDF-bytes" || path != "/pdf" {
		t.Fatalf("%q %q %v", data, path, err)
	}
	images := received["images"].(map[string]any)
	if received["title"] != "Titulo" || received["author"] != "Autora" || images["7"] != "data:image/png;base64,cG5n" || len(received["slides"].([]any)) != 1 {
		t.Fatalf("%v", received)
	}
	if _, err := render.NewClient(server.URL).Render(context.Background(), document(domain.ExportPPTX)); err != nil || path != "/pptx" {
		t.Fatal("pptx")
	}
}

func TestRenderFailures(t *testing.T) {
	failing := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "boom", http.StatusInternalServerError)
	}))
	defer failing.Close()
	if _, err := render.NewClient(failing.URL).Render(context.Background(), document(domain.ExportPDF)); err == nil {
		t.Fatal("status")
	}
	if _, err := render.NewClient("http://127.0.0.1:1").Render(context.Background(), document(domain.ExportPDF)); err == nil {
		t.Fatal("unreachable")
	}
	if _, err := render.NewClient("http://bad host").Render(context.Background(), document(domain.ExportPDF)); err == nil {
		t.Fatal("bad url")
	}
	cancelled, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := render.NewClient(failing.URL).Render(cancelled, document(domain.ExportPDF)); err == nil {
		t.Fatal("cancelled")
	}
}
