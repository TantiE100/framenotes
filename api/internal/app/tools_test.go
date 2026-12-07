package app_test

import (
	"fmt"
	"strings"
	"testing"

	"framenotes/api/internal/domain"
	"framenotes/api/internal/testsupport"
)

const noteText = "Las ventas crecieron 12 % durante el semestre por la apertura de nuevas rutas comerciales y la mejora de los precios. "

type deck struct {
	env     *testsupport.Env
	c       *testsupport.Client
	pid     int
	base    string
	slides  []q
	dataset int
	source  int
	logo    int
}

func (d *deck) reload() {
	var body struct{ Slides []q }
	d.c.Do("GET", d.base, nil).JSON(&body)
	d.slides = body.Slides
}

func (d *deck) slideID(index int) int {
	if index >= len(d.slides) {
		return 9999
	}
	return int(d.slides[index]["id"].(float64))
}

func (d *deck) run(message string, selection any, calls ...testsupport.Call) q {
	d.env.Model.Queue(testsupport.Calls(calls...))
	reply := d.c.Do("POST", d.base+"/runs", q{"message": message, "selection": selection, "uploads": []q{}})
	expect(d.c.T(), reply, 202)
	result := waitRun(d.c.T(), d.c, d.pid, id(reply))
	d.reload()
	return result
}

func stepStatuses(run q) []string {
	var statuses []string
	for _, raw := range run["steps"].([]any) {
		statuses = append(statuses, raw.(q)["status"].(string))
	}
	return statuses
}

func newDeck(t *testing.T) *deck {
	env := testsupport.NewEnv(t)
	c := env.NewClient(t)
	expect(t, c.Do("POST", "/auth/signup", q{"name": "Ana", "email": "ana@example.com", "password": "clave-larga-1"}), 201)
	csv := c.Upload("ventas.csv", csvData(60, 1))
	note := c.Upload("notas.md", []byte("# Notas\n\n"+strings.Repeat(noteText, 5)))
	logo := c.Upload("logo.png", pngData())
	var list struct{ Items []q }
	c.Do("GET", "/templates", nil).JSON(&list)
	env.Model.Queue(testsupport.Calls(
		testsupport.Call{Name: "query_data", Input: totalAll(1)},
		testsupport.Call{Name: "create_slide", Input: slideInput("cover", el("title", "title", q{"text": "Ventas"}))},
		testsupport.Call{Name: "create_slide", Input: slideInput("title_text", el("title", "title", q{"text": "Resumen"}), el("bullets", "body", q{"heading": "", "items": []string{"Uno", "Dos"}}))},
		testsupport.Call{Name: "create_slide", Input: slideInput("chart", el("title", "title", q{"text": "Regiones"}), el("chart", "chart", q{"chart_type": "bar", "query": totalByRegion(1), "category": "region", "series": "", "unit": "Bs"}))},
		testsupport.Call{Name: "create_slide", Input: slideInput("table", el("title", "title", q{"text": "Tabla"}), el("table", "table", q{"query": totalByRegion(1)}))},
		testsupport.Call{Name: "create_slide", Input: slideInput("quote", el("quote", "quote", q{"text": "Una frase", "author": "Alguien"}))},
		testsupport.Call{Name: "create_slide", Input: slideInput("stat", el("title", "title", q{"text": "Total"}), el("stat", "stat", q{"value": "7770", "label": "Total"}))},
	))
	created := c.Do("POST", "/presentations", q{"prompt": "Arma ventas", "template_id": int(list.Items[0]["id"].(float64)), "uploads": []q{{"upload_id": id(csv), "sheet": nil}, {"upload_id": id(note), "sheet": nil}}})
	expect(t, created, 201)
	pid := id(created)
	firstRun := waitRun(t, c, pid, int(created.Field("active_run", "id").(float64)))
	d := &deck{env: env, c: c, pid: pid, base: fmt.Sprintf("/presentations/%d", pid), dataset: 1, source: 1}
	asset := c.Do("POST", d.base+"/images", q{"upload_id": id(logo)})
	expect(t, asset, 201)
	d.logo = id(asset)
	d.reload()
	if len(d.slides) != 6 {
		t.Fatalf("slides %d: %v", len(d.slides), firstRun["steps"])
	}
	return d
}

func TestAgentTools(t *testing.T) {
	d := newDeck(t)
	chartID := d.slides[2]["elements"].([]any)[1].(q)["id"].(string)
	cite := []q{{"source_id": d.source, "page": 0, "section": "Notas", "quote": "Las ventas crecieron 12 % durante el semestre", "claim": "Crecieron"}}
	badCite := []q{{"source_id": d.source, "page": 0, "section": "", "quote": "frase inventada", "claim": "x"}}
	update := func(slide int, extra q) testsupport.Call {
		input := q{"slide_id": d.slideID(slide), "layout": "", "elements": []q{}, "notes": "", "citations": []q{}}
		for key, value := range extra {
			input[key] = value
		}
		return testsupport.Call{Name: "update_slide", Input: input}
	}
	run := d.run("Prueba herramientas", nil,
		testsupport.Call{Name: "read_source", Input: q{"source_id": d.source, "page": 0, "section": "Notas"}},
		testsupport.Call{Name: "read_source", Input: q{"source_id": 99, "page": 0, "section": ""}},
		testsupport.Call{Name: "search_sources", Input: q{"query": "ventas rutas"}},
		testsupport.Call{Name: "search_sources", Input: q{"query": "zzzz"}},
		testsupport.Call{Name: "calculate", Input: q{"op": "pct_change", "operands": []q{totalAll(1), totalAll(1)}}},
		testsupport.Call{Name: "calculate", Input: q{"op": "ratio", "operands": []q{totalAll(1), q{"dataset_id": 1, "filters": []q{{"column": "total", "op": "lt", "values": []string{"0"}}}, "group_by": []q{}, "measures": []q{{"column": "total", "aggregate": "sum"}}, "order_by": []q{}, "limit": 0}}}},
		testsupport.Call{Name: "query_data", Input: q{"dataset_id": 77, "filters": []q{}, "group_by": []q{}, "measures": []q{{"column": "total", "aggregate": "sum"}}, "order_by": []q{}, "limit": 0}},
		testsupport.Call{Name: "query_data", Input: q{"dataset_id": 1, "filters": []q{{"column": "region", "op": "eq", "values": []string{"Inexistente"}}}, "group_by": []q{}, "measures": []q{{"column": "total", "aggregate": "sum"}}, "order_by": []q{}, "limit": 0}},
		testsupport.Call{Name: "query_data", Input: q{"dataset_id": 1, "filters": []q{}, "group_by": []q{{"column": "fecha", "bucket": "month"}}, "measures": []q{{"column": "total", "aggregate": "avg"}}, "order_by": []q{}, "limit": 3}},
		testsupport.Call{Name: "nada", Input: q{}},
		testsupport.Call{Name: "update_slide", Input: "no es objeto"},
		update(1, q{"notes": "Notas nuevas del presentador que son suficientemente largas", "citations": cite}),
		update(1, q{"citations": badCite}),
		update(1, q{"citations": []q{{"source_id": 99, "page": 0, "section": "", "quote": "x", "claim": "x"}}}),
		update(1, q{"elements": []q{el("bullets", "body", q{"id": "e2", "heading": "Puntos", "items": []string{"A", "B", "C"}})}}),
		update(1, q{"elements": []q{el("bullets", "body", q{"id": "zz", "heading": "", "items": []string{"A"}})}}),
		update(2, q{"elements": []q{el("chart", "chart", q{"id": chartID, "chart_type": "line", "query": totalByRegion(1), "category": "region", "series": "", "unit": "Bs"})}}),
		update(2, q{"elements": []q{el("chart", "chart", q{"id": chartID, "chart_type": "pie", "query": totalByRegion(2), "category": "region", "series": "", "unit": ""})}}),
		update(5, q{"elements": []q{el("stat", "stat", q{"id": "e2", "value": "no es cifra", "label": "x", "comparison": ""})}}),
		update(1, q{"layout": "two_columns"}),
		update(1, q{"layout": "nada"}),
		update(99, q{}),
		testsupport.Call{Name: "set_layout", Input: q{"slide_id": d.slideID(3), "layout": "quote"}},
		testsupport.Call{Name: "set_layout", Input: q{"slide_id": d.slideID(3), "layout": "nada"}},
		testsupport.Call{Name: "move_slide", Input: q{"slide_id": d.slideID(5), "position": 2}},
		testsupport.Call{Name: "move_slide", Input: q{"slide_id": 999, "position": 2}},
		testsupport.Call{Name: "apply_template", Input: q{"template_id": 3}},
		testsupport.Call{Name: "apply_template", Input: q{"template_id": 9999}},
		testsupport.Call{Name: "ask_confirmation", Input: q{"summary": "", "slide_ids": []int{}}},
		testsupport.Call{Name: "propose_preference", Input: q{"category": "xx", "text": "hola"}},
		testsupport.Call{Name: "suggest_next", Input: q{"items": []string{}}},
		testsupport.Call{Name: "set_outline", Input: q{"title": "", "slides": []q{}}},
	)
	statuses := stepStatuses(run)
	failed := 0
	for _, status := range statuses {
		if status == "failed" {
			failed++
		}
	}
	if len(statuses) < 30 || failed < 12 {
		t.Fatalf("steps %v", statuses)
	}
	run = d.run("Quita y cambia", nil,
		testsupport.Call{Name: "delete_slides", Input: q{"slide_ids": []int{d.slideID(1), d.slideID(2), d.slideID(3), d.slideID(4)}}},
		testsupport.Call{Name: "delete_slides", Input: q{"slide_ids": []int{}}},
		testsupport.Call{Name: "delete_slides", Input: q{"slide_ids": []int{d.slideID(1)}}},
		testsupport.Call{Name: "move_slide", Input: q{"slide_id": d.slideID(0), "position": 1}},
	)
	if len(d.slides) != 5 {
		t.Fatalf("delete: %d %v", len(d.slides), stepStatuses(run))
	}
}

func TestDatasetsAndSources(t *testing.T) {
	d := newDeck(t)
	c := d.c
	datasets := c.Do("GET", d.base+"/datasets", nil)
	expect(t, datasets, 200)
	expect(t, c.Do("GET", d.base+"/sources", nil), 200)
	expect(t, c.Invalid("PATCH", d.base+"/datasets/1", q{"sheet": nil, "column_types": []q{{"key": "nada", "type": "text"}}}), 400)
	expect(t, c.Do("PATCH", d.base+"/datasets/9", q{"sheet": nil, "column_types": []q{}}), 404)
	d.env.Analyst.Err = fmt.Errorf("%w", domain.ErrFileUnreadable)
	smaller := c.Upload("ventas.csv", []byte("Fecha,Región\n2026-01-01,Norte\n2026-01-02,Sur\n"))
	replaced := c.Do("PUT", d.base+"/datasets/1/file", q{"upload_id": id(smaller), "sheet": nil})
	expect(t, replaced, 200)
	if len(replaced.Field("needs_review").([]any)) < 1 {
		t.Fatalf("needs review: %s", replaced.Body)
	}
	d.reload()
	extra := c.Upload("otra.csv", csvData(20, 3))
	attached := c.Do("POST", d.base+"/datasets", q{"upload_id": id(extra), "sheet": nil})
	expect(t, attached, 201)
	expect(t, c.Do("POST", fmt.Sprintf("%s/datasets/%d/findings/h1/slide", d.base, id(attached)), q{"revision": 0, "position": nil}), 409)
	expect(t, c.Do("DELETE", fmt.Sprintf("%s/datasets/%d", d.base, id(attached)), nil), 204)
	expect(t, c.Do("DELETE", d.base+"/datasets/1", nil), 204)
	expect(t, c.Do("DELETE", d.base+"/datasets/1", nil), 404)
	expect(t, c.Do("DELETE", fmt.Sprintf("%s/sources/%d", d.base, d.source), nil), 204)
	expect(t, c.Do("DELETE", fmt.Sprintf("%s/sources/%d", d.base, d.source), nil), 404)
	extraNote := c.Upload("otra.md", []byte("# Otra\n\n"+strings.Repeat(noteText, 5)))
	source := c.Do("POST", d.base+"/sources", q{"upload_id": id(extraNote)})
	expect(t, source, 201)
	expect(t, c.Do("DELETE", fmt.Sprintf("/uploads/%d", id(c.Upload("x.png", pngData()))), nil), 204)
	expect(t, c.Do("DELETE", "/uploads/999", nil), 404)
	if c.Raw(fmt.Sprintf("%s/images/%d", d.base, d.logo)).Status != 200 {
		t.Fatal("image")
	}
}
