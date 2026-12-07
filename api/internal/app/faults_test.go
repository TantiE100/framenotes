package app_test

import (
	"context"
	"fmt"
	"framenotes/api/internal/testsupport"
	"os"
	"testing"
	"time"
)

type probe struct {
	method string
	path   string
	body   func() any
}

func (d *deck) revision() int {
	var current struct{ Revision int }
	d.c.Do("GET", d.base, nil).JSON(&current)
	return current.Revision
}

func TestDatabaseFailuresNeverBreakTheAPI(t *testing.T) {
	d := newDeck(t)
	c := d.c
	preference := c.Do("POST", "/preferences", q{"category": "design", "text": "Usar colores sobrios en todo"})
	expect(t, preference, 201)
	exported := c.Do("POST", d.base+"/exports", q{"format": "pdf"})
	expect(t, exported, 202)
	template := c.Upload("plantilla.pptx", pptxData(t))
	imported := c.Do("POST", "/templates", q{"upload_id": id(template), "family": "academic", "name": "Importada"})
	expect(t, imported, 201)
	shared := c.Do("PUT", d.base+"/share", q{"enabled": true})
	expect(t, shared, 200)
	token := shared.Field("token").(string)
	fault := d.env.Faults()
	signups := 0
	none := func() any { return nil }
	rev := func() any { return q{"revision": d.revision()} }
	slide := d.slideID(0)
	second := d.slideID(1)
	probes := []probe{
		{"GET", "/health", none}, {"GET", "/ready", none}, {"GET", "/auth/me", none}, {"GET", "/limits", none},
		{"GET", "/presentations", none}, {"GET", "/presentations?search=ventas", none}, {"GET", d.base, none},
		{"GET", d.base + "/revisions", none}, {"GET", d.base + "/messages", none}, {"GET", d.base + "/runs/1", none},
		{"GET", d.base + "/sources", none}, {"GET", d.base + "/datasets", none}, {"GET", d.base + "/images", none},
		{"GET", fmt.Sprintf("%s/images/%d", d.base, d.logo), none}, {"GET", d.base + "/exports/1", none}, {"GET", d.base + "/exports/1/file", none},
		{"GET", "/templates", none}, {"GET", "/templates/1", none}, {"GET", fmt.Sprintf("/templates/%d", id(imported)), none}, {"GET", fmt.Sprintf("/templates/%d/logo", id(imported)), none},
		{"GET", "/preferences", none}, {"GET", "/examples", none}, {"GET", "/examples/informe-ventas", none},
		{"GET", "/shared/" + token, none}, {"GET", fmt.Sprintf("/shared/%s/images/%d", token, d.logo), none},
		{"POST", "/preferences", func() any { return q{"category": "content", "text": "Siempre citar la fuente"} }},
		{"PATCH", fmt.Sprintf("/preferences/%d", id(preference)), func() any { return q{"category": "design", "text": "Usar colores muy sobrios"} }},
		{"PUT", "/preferences/favorite-template", func() any { return q{"template_id": 1} }},
		{"POST", "/examples/informe-ventas/copy", none},
		{"PATCH", d.base, func() any { return q{"title": "Otro titulo", "revision": d.revision()} }},
		{"POST", fmt.Sprintf("%s/slides/%d/edits", d.base, slide), func() any {
			return q{"revision": d.revision(), "edits": []q{{"op": "set_notes", "notes": "nota nueva"}}}
		}},
		{"POST", fmt.Sprintf("%s/slides/%d/duplicate", d.base, second), rev},
		{"PUT", d.base + "/slides/order", func() any {
			d.reload()
			ids := []int{}
			for index := len(d.slides) - 1; index >= 0; index-- {
				ids = append(ids, d.slideID(index))
			}
			return q{"revision": d.revision(), "slide_ids": ids}
		}},
		{"POST", d.base + "/undo", rev}, {"POST", d.base + "/redo", rev},
		{"POST", d.base + "/revisions/1/restore", rev}, {"POST", d.base + "/revisions/1/revert", rev},
		{"PUT", d.base + "/template", func() any { return q{"template_id": 2, "revision": d.revision()} }},
		{"PUT", d.base + "/template", func() any { return q{"template_id": id(imported), "revision": d.revision()} }},
		{"POST", "/templates", func() any {
			return q{"upload_id": uploaded(c.Upload("nueva.pptx", pptxData(t))), "family": "academic", "name": fmt.Sprintf("Otra %d", signups)}
		}},
		{"POST", d.base + "/template-copy", func() any { return q{"name": "Mi diseno"} }},
		{"POST", d.base + "/duplicate", none},
		{"POST", d.base + "/exports", func() any { return q{"format": "pptx"} }},
		{"PATCH", fmt.Sprintf("/templates/%d", id(imported)), func() any { return q{"name": "Renombrada"} }},
		{"PATCH", d.base + "/datasets/1", func() any { return q{"sheet": nil, "column_types": []q{{"key": "total", "type": "text"}}} }},
		{"PUT", d.base + "/datasets/1/file", func() any {
			return q{"upload_id": uploaded(c.Upload("nuevo.csv", csvData(10, 1))), "sheet": nil}
		}},
		{"POST", d.base + "/datasets", func() any { return q{"upload_id": uploaded(c.Upload("otro.csv", csvData(10, 1))), "sheet": nil} }},
		{"POST", d.base + "/sources", func() any {
			return q{"upload_id": uploaded(c.Upload("otro.md", []byte("# Otra\n\n"+noteText+noteText+noteText+noteText+noteText)))}
		}},
		{"POST", d.base + "/images", func() any { return q{"upload_id": uploaded(c.Upload("otro.png", pngData()))} }},
		{"POST", "/uploads", none},
		{"DELETE", fmt.Sprintf("/templates/%d", id(imported)), none},
		{"DELETE", "/preferences/" + fmt.Sprint(id(preference)), none},
		{"DELETE", fmt.Sprintf("%s/sources/%d", d.base, d.source), none},
		{"DELETE", fmt.Sprintf("%s/datasets/%d", d.base, 2), none},
		{"DELETE", fmt.Sprintf("%s/slides/%d?revision=%d", d.base, second, 1), none},
		{"PUT", d.base + "/share", func() any { return q{"enabled": false} }},
		{"POST", "/auth/login", func() any { return q{"email": "ana@example.com", "password": "clave-larga-1"} }},
		{"POST", "/auth/signup", func() any {
			signups++
			return q{"name": "Nueva", "email": fmt.Sprintf("nueva%d@example.com", signups), "password": "clave-larga-3"}
		}},
		{"GET", d.base + "/messages?limit=1", none}, {"GET", d.base + "/revisions?limit=1", none},
		{"POST", fmt.Sprintf("%s/offers/%d/accept", d.base, 1), none}, {"POST", fmt.Sprintf("%s/offers/%d/dismiss", d.base, 1), none},
		{"POST", d.base + "/runs/1/cancel", none}, {"POST", d.base + "/runs/1/retry", none}, {"POST", d.base + "/runs/1/confirm", none},
		{"POST", d.base + "/datasets/1/findings/h1/slide", func() any { return q{"revision": d.revision(), "position": nil} }},
		{"DELETE", d.base, none},
		{"POST", "/auth/logout", none},
	}
	for _, item := range probes {
		for k := 1; k <= 80; k++ {
			body := item.body()
			fault.Arm(k)
			reply := c.Unchecked(item.method, item.path, body)
			hit := fault.Disarm()
			if !hit {
				break
			}
			if reply.Status < 400 && reply.Status != 200 && reply.Status != 201 && reply.Status != 202 && reply.Status != 204 {
				t.Errorf("%s %s fault %d answered %d", item.method, item.path, k, reply.Status)
			}
		}
	}
}

func pptxData(t *testing.T) []byte {
	t.Helper()
	data, err := os.ReadFile("../seed/assets/instituto.pptx")
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func uploaded(reply testsupport.Reply) int {
	var body q
	reply.JSON(&body)
	if value, ok := body["id"].(float64); ok {
		return int(value)
	}
	return 999
}

func TestDirectJobsSurviveDatabaseFailures(t *testing.T) {
	d := newDeck(t)
	c := d.c
	exported := c.Do("POST", d.base+"/exports", q{"format": "pdf"})
	expect(t, exported, 202)
	if waitExport(t, d, id(exported)) != "ready" {
		t.Fatal("export")
	}
	d.env.Advance(48 * time.Hour)
	fault := d.env.Faults()
	ctx := context.Background()
	jobs := map[string]func() error{
		"clean exports": func() error { return d.env.App.Exports.CleanExpired(ctx) },
		"clean uploads": func() error { return d.env.App.Uploads.CleanExpired(ctx) },
		"findings":      func() error { return d.env.App.Datasets.Findings(ctx, 1) },
		"summary":       func() error { return d.env.App.Sources.Summarize(ctx, 1) },
		"recover":       func() error { return d.env.App.Agent.Recover(ctx) },
		"pending":       func() error { _, err := d.env.App.Exports.Pending(ctx); return err },
	}
	for name, job := range jobs {
		for k := 1; k <= 40; k++ {
			fault.Arm(k)
			err := job()
			if !fault.Disarm() {
				break
			}
			if err == nil && name != "recover" && name != "summary" && name != "findings" {
				t.Errorf("%s with fault %d returned no error", name, k)
			}
		}
	}
}
