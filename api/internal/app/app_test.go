package app_test

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"framenotes/api/internal/domain"
	"framenotes/api/internal/domain/ports"
	"framenotes/api/internal/seed"
	"framenotes/api/internal/testsupport"
)

type q = map[string]any

func totalByRegion(dataset int) q {
	return q{"dataset_id": dataset, "filters": []q{}, "group_by": []q{{"column": "region", "bucket": ""}}, "measures": []q{{"column": "total", "aggregate": "sum"}}, "order_by": []q{{"output": 1, "direction": "desc"}}, "limit": 0}
}

func totalAll(dataset int) q {
	return q{"dataset_id": dataset, "filters": []q{}, "group_by": []q{}, "measures": []q{{"column": "total", "aggregate": "sum"}}, "order_by": []q{}, "limit": 0}
}

func csvData(rows int, factor int) []byte {
	var out strings.Builder
	out.WriteString("Fecha,Región,Total\n")
	regions := []string{"Norte", "Sur", "Centro"}
	for i := 0; i < rows; i++ {
		fmt.Fprintf(&out, "2026-%02d-%02d,%s,%d\n", 1+i%12, 1+i%28, regions[i%3], (100+i)*factor)
	}
	return []byte(out.String())
}

func pngData() []byte {
	var buffer bytes.Buffer
	png.Encode(&buffer, image.NewRGBA(image.Rect(0, 0, 40, 30)))
	return buffer.Bytes()
}

func el(kind, slot string, extra q) q {
	element := q{"type": kind, "slot": slot}
	for key, value := range extra {
		element[key] = value
	}
	return element
}

func slideInput(layout string, elements ...q) q {
	return q{"position": 0, "layout": layout, "elements": elements, "notes": "", "citations": []q{}}
}

func waitRun(t *testing.T, c *testsupport.Client, presentation, run int) q {
	t.Helper()
	for i := 0; i < 200; i++ {
		reply := c.Do("GET", fmt.Sprintf("/presentations/%d/runs/%d", presentation, run), nil)
		var body q
		reply.JSON(&body)
		if body["status"] != "running" {
			return body
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatal("the run never finished")
	return nil
}

func expect(t *testing.T, reply testsupport.Reply, status int) {
	t.Helper()
	if reply.Status != status {
		t.Fatalf("status %d, want %d: %s", reply.Status, status, reply.Body)
	}
}

func id(reply testsupport.Reply) int {
	return int(reply.Field("id").(float64))
}

func TestFullFlow(t *testing.T) {
	env := testsupport.NewEnv(t, seed.Examples()...)
	env.Analyst.Proposals = []ports.ProposedFinding{{
		Text: "El total es {{f1}}.", Layout: domain.FindingStat, Format: domain.FigureFormat{Style: domain.StyleNumber, Scale: domain.ScaleOne},
		Formula: domain.Formula{Op: domain.FormulaValue, Operands: []domain.DataQuery{{DatasetID: 1, Measures: []domain.Measure{{Column: "total", Aggregate: domain.AggSum}}}}},
	}}
	c := env.NewClient(t)

	expect(t, c.Do("GET", "/health", nil), 200)
	expect(t, c.Do("GET", "/ready", nil), 200)
	expect(t, c.Do("GET", "/auth/me", nil), 401)
	expect(t, c.Do("POST", "/auth/signup", q{"name": "Ana", "email": "ana@example.com", "password": "clave-larga-1"}), 201)
	expect(t, c.Do("POST", "/auth/signup", q{"name": "Ana", "email": "ana@example.com", "password": "clave-larga-1"}), 409)
	expect(t, c.Invalid("POST", "/auth/signup", q{"name": "", "email": "x", "password": "1"}), 400)
	expect(t, c.Do("POST", "/auth/logout", nil), 204)
	expect(t, c.Do("POST", "/auth/login", q{"email": "ana@example.com", "password": "mal"}), 401)
	expect(t, c.Do("POST", "/auth/login", q{"email": "ana@example.com", "password": "clave-larga-1"}), 200)
	expect(t, c.Do("GET", "/auth/me", nil), 200)
	expect(t, c.Do("GET", "/limits", nil), 200)

	csv := c.Upload("ventas.csv", csvData(60, 1))
	expect(t, csv, 201)
	note := c.Upload("notas.md", []byte("# Notas\n\n"+strings.Repeat("Las ventas crecieron 12 % durante el semestre por la apertura de nuevas rutas comerciales y la mejora de los precios. ", 5)))
	expect(t, note, 201)
	expect(t, c.Upload("malo.exe", []byte("MZ")), 400)
	templates := c.Do("GET", "/templates", nil)
	expect(t, templates, 200)
	var list struct{ Items []q }
	templates.JSON(&list)
	template := int(list.Items[0]["id"].(float64))

	env.Model.Queue(testsupport.Calls(
		testsupport.Call{Name: "query_data", Input: totalByRegion(1)},
		testsupport.Call{Name: "query_data", Input: totalAll(1)},
		testsupport.Call{Name: "set_outline", Input: q{"title": "Ventas del semestre", "slides": []q{{"title": "Portada", "layout": "cover", "brief": "x"}, {"title": "Total", "layout": "stat", "brief": "x"}, {"title": "Regiones", "layout": "chart", "brief": "x"}}}},
		testsupport.Call{Name: "create_slide", Input: slideInput("cover", el("title", "title", q{"text": "Ventas del semestre"}))},
		testsupport.Call{Name: "create_slide", Input: slideInput("title_text", el("title", "title", q{"text": "Se vendieron 987654 unidades"}), el("text", "body", q{"text": "Texto"}))},
		testsupport.Call{Name: "create_slide", Input: slideInput("stat", el("title", "title", q{"text": "Total"}), el("stat", "stat", q{"value": "7770", "label": "Total"}))},
		testsupport.Call{Name: "create_slide", Input: slideInput("chart", el("title", "title", q{"text": "Regiones"}), el("chart", "chart", q{"chart_type": "bar", "query": totalByRegion(1), "category": "region", "series": "", "unit": "Bs"}))},
		testsupport.Call{Name: "propose_preference", Input: q{"category": "design", "text": "Usa títulos cortos"}},
		testsupport.Call{Name: "suggest_next", Input: q{"items": []string{"Agrega una tabla"}}},
	))
	created := c.Do("POST", "/presentations", q{"prompt": "Arma una presentación de ventas", "template_id": template, "uploads": []q{{"upload_id": id(csv), "sheet": nil}, {"upload_id": id(note), "sheet": nil}}})
	expect(t, created, 201)
	pid := id(created)
	run := int(created.Field("active_run", "id").(float64))
	done := waitRun(t, c, pid, run)
	if done["status"] != "completed" {
		t.Fatalf("run: %v", done)
	}
	stream := c.Raw(fmt.Sprintf("/presentations/%d/runs/%d/events", pid, run))
	if !strings.Contains(string(stream.Body), "event: snapshot") || !strings.Contains(string(stream.Body), "event: done") {
		t.Fatalf("stream: %s", stream.Body)
	}
	view := c.Do("GET", fmt.Sprintf("/presentations/%d", pid), nil)
	var presentation struct {
		Revision int
		Slides   []q
	}
	view.JSON(&presentation)
	if len(presentation.Slides) != 3 {
		t.Fatalf("slides: %s", view.Body)
	}
	if steps := done["steps"].([]any); len(steps) < 8 {
		t.Fatalf("steps: %v", steps)
	}
	failed := 0
	for _, raw := range done["steps"].([]any) {
		if raw.(q)["status"] == "failed" {
			failed++
		}
	}
	if failed != 1 {
		t.Fatalf("the figure without origin must fail exactly once, failed %d", failed)
	}
	base := fmt.Sprintf("/presentations/%d", pid)
	first := int(presentation.Slides[0]["id"].(float64))
	second := int(presentation.Slides[1]["id"].(float64))
	titleID := presentation.Slides[1]["elements"].([]any)[0].(q)["id"].(string)

	edit := c.Do("POST", fmt.Sprintf("%s/slides/%d/edits", base, second), q{"revision": presentation.Revision, "edits": []q{{"op": "set_text", "element_id": titleID, "text": "Total del semestre"}}})
	expect(t, edit, 200)
	revision := int(edit.Field("revision").(float64))
	expect(t, c.Do("POST", fmt.Sprintf("%s/slides/%d/edits", base, second), q{"revision": 0, "edits": []q{{"op": "set_notes", "notes": "x"}}}), 409)
	dup := c.Do("POST", fmt.Sprintf("%s/slides/%d/duplicate", base, second), q{"revision": revision})
	expect(t, dup, 200)
	var after struct {
		Revision int
		Slides   []q
	}
	dup.JSON(&after)
	reorder := c.Do("PUT", base+"/slides/order", q{"revision": after.Revision, "slide_ids": reversed(after.Slides)})
	if reorder.Status != 200 {
		t.Fatalf("reorder rev=%d dup=%s cur=%s", after.Revision, dup.Body[:120], c.Do("GET", base, nil).Body[:60])
	}
	reorder.JSON(&after)
	expect(t, c.Do("DELETE", fmt.Sprintf("%s/slides/%d?revision=%d", base, int(after.Slides[0]["id"].(float64)), after.Revision), nil), 200)
	c.Do("GET", base, nil).JSON(&after)
	undo := c.Do("POST", base+"/undo", q{"revision": after.Revision})
	expect(t, undo, 200)
	var undone struct{ Revision int }
	undo.JSON(&undone)
	expect(t, c.Do("POST", base+"/redo", q{"revision": undone.Revision}), 200)
	revisions := c.Do("GET", base+"/revisions", nil)
	expect(t, revisions, 200)
	var history struct{ Items []q }
	revisions.JSON(&history)
	if len(history.Items) < 2 {
		t.Fatalf("revisions: %s", revisions.Body)
	}
	oldest := int(history.Items[len(history.Items)-1]["id"].(float64))
	current := c.Do("GET", base, nil)
	var now struct{ Revision int }
	current.JSON(&now)
	c.Do("POST", fmt.Sprintf("%s/revisions/%d/restore", base, oldest), q{"revision": now.Revision})
	c.Do("GET", base, nil).JSON(&now)
	expect(t, c.Do("POST", fmt.Sprintf("%s/revisions/999/revert", base), q{"revision": now.Revision}), 404)
	expect(t, c.Do("GET", base+"/messages", nil), 200)
	expect(t, c.Do("PATCH", base, q{"title": "Ventas 2026", "revision": 0}), 409)

	env.Model.Queue(testsupport.Calls(testsupport.Call{Name: "ask_confirmation", Input: q{"summary": "Cambiaría la portada", "slide_ids": []int{first}}}))
	chat := c.Do("POST", base+"/runs", q{"message": "Cambia la portada", "selection": q{"slide_id": first, "element_id": nil}, "uploads": []q{}})
	expect(t, chat, 202)
	chatRun := id(chat)
	if waitRun(t, c, pid, chatRun)["status"] != "awaiting_confirmation" {
		t.Fatal("expected awaiting confirmation")
	}
	env.Model.Queue(testsupport.Calls())
	confirm := c.Do("POST", fmt.Sprintf("%s/runs/%d/confirm", base, chatRun), nil)
	expect(t, confirm, 202)
	waitRun(t, c, pid, id(confirm))
	env.Model.Queue(testsupport.Fail(ports.ErrAIUnavailable))
	broken := c.Do("POST", base+"/runs", q{"message": "Hazlo", "selection": nil, "uploads": []q{}})
	expect(t, broken, 202)
	if waitRun(t, c, pid, id(broken))["status"] != "failed" {
		t.Fatal("expected failure")
	}
	env.Model.Queue(testsupport.Calls())
	retry := c.Do("POST", fmt.Sprintf("%s/runs/%d/retry", base, id(broken)), nil)
	expect(t, retry, 202)
	waitRun(t, c, pid, id(retry))
	expect(t, c.Do("POST", fmt.Sprintf("%s/runs/%d/cancel", base, id(retry)), nil), 409)

	var offerID int
	runs := c.Do("GET", base+"/messages", nil)
	var messages struct{ Items []q }
	runs.JSON(&messages)
	for _, message := range messages.Items {
		if run, ok := message["run"].(q); ok && run["offer"] != nil {
			offerID = int(run["offer"].(q)["id"].(float64))
		}
	}
	if offerID == 0 {
		t.Fatalf("no offer in %s", runs.Body)
	}
	expect(t, c.Do("POST", fmt.Sprintf("%s/offers/%d/accept", base, offerID), nil), 201)
	expect(t, c.Do("POST", fmt.Sprintf("%s/offers/%d/accept", base, offerID), nil), 409)
	preference := c.Do("POST", "/preferences", q{"category": "content", "text": "Cita siempre la fuente"})
	expect(t, preference, 201)
	expect(t, c.Do("PATCH", fmt.Sprintf("/preferences/%d", id(preference)), q{"category": "content", "text": "Cita la fuente"}), 200)
	expect(t, c.Do("GET", "/preferences", nil), 200)
	expect(t, c.Do("DELETE", fmt.Sprintf("/preferences/%d", id(preference)), nil), 204)

	expect(t, c.Do("GET", base+"/sources", nil), 200)
	expect(t, c.Do("GET", base+"/datasets", nil), 200)
	newCSV := c.Upload("ventas.csv", csvData(30, 2))
	replaced := c.Do("PUT", base+"/datasets/1/file", q{"upload_id": id(newCSV), "sheet": nil})
	expect(t, replaced, 200)
	expect(t, c.Do("PATCH", base+"/datasets/1", q{"sheet": nil, "column_types": []q{{"key": "region", "type": "text"}}}), 200)
	logo := c.Upload("logo.png", pngData())
	expect(t, logo, 201)
	image := c.Do("POST", base+"/images", q{"upload_id": id(logo)})
	expect(t, image, 201)
	expect(t, c.Do("GET", base+"/images", nil), 200)
	if got := c.Raw(fmt.Sprintf("%s/images/%d", base, id(image))); got.Status != 200 {
		t.Fatal("image")
	}

	exported := c.Do("POST", base+"/exports", q{"format": "pdf"})
	expect(t, exported, 202)
	var state q
	for i := 0; i < 100; i++ {
		c.Do("GET", fmt.Sprintf("%s/exports/%d", base, id(exported)), nil).JSON(&state)
		if state["status"] != "queued" && state["status"] != "rendering" {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if state["status"] != "ready" {
		t.Fatalf("export: %v", state)
	}
	if got := c.Raw(fmt.Sprintf("%s/exports/%d/file", base, id(exported))); got.Status != 200 || !bytes.HasPrefix(got.Body, []byte("%PDF")) {
		t.Fatalf("download: %d", got.Status)
	}
	expect(t, c.Invalid("POST", base+"/exports", q{"format": "doc"}), 400)

	shared := c.Do("PUT", base+"/share", q{"enabled": true})
	expect(t, shared, 200)
	token := shared.Field("token").(string)
	guest := env.NewClient(t)
	guestView := guest.Do("GET", "/shared/"+token, nil)
	expect(t, guestView, 200)
	if strings.Contains(string(guestView.Body), "\"explanation\":\"") {
		t.Fatal("the guest must not see explanations")
	}
	expect(t, guest.Do("GET", fmt.Sprintf("/shared/%s/images/%d", token, id(image)), nil), 404)
	expect(t, c.Do("PUT", base+"/share", q{"enabled": false}), 200)
	expect(t, guest.Do("GET", "/shared/"+token, nil), 404)
	expect(t, c.Do("PUT", base+"/share", q{"enabled": true}), 200)

	other := env.NewClient(t)
	expect(t, other.Do("POST", "/auth/signup", q{"name": "Beto", "email": "beto@example.com", "password": "clave-larga-2"}), 201)
	expect(t, other.Do("GET", base, nil), 404)
	expect(t, other.Do("GET", base+"/messages", nil), 404)
	expect(t, other.Do("POST", base+"/runs", q{"message": "hola", "selection": nil, "uploads": []q{}}), 404)
	expect(t, other.Do("GET", fmt.Sprintf("/templates/%d", 99999), nil), 404)
	expect(t, other.Do("GET", "/presentations", nil), 200)

	pptx, err := os.ReadFile("../seed/assets/instituto.pptx")
	if err != nil {
		t.Fatal(err)
	}
	deck := c.Upload("instituto.pptx", pptx)
	expect(t, deck, 201)
	imported := c.Do("POST", "/templates", q{"upload_id": id(deck), "name": "Instituto", "family": "academic"})
	expect(t, imported, 201)
	tid := id(imported)
	expect(t, c.Do("GET", fmt.Sprintf("/templates/%d", tid), nil), 200)
	expect(t, c.Do("GET", fmt.Sprintf("/templates/%d/logo", tid), nil), 200)
	expect(t, c.Do("PATCH", fmt.Sprintf("/templates/%d", tid), q{"name": "Instituto 2"}), 200)
	current = c.Do("GET", base, nil)
	current.JSON(&now)
	expect(t, c.Do("PUT", base+"/template", q{"template_id": tid, "revision": now.Revision}), 200)
	expect(t, c.Do("POST", base+"/template-copy", q{"name": "Mi copia"}), 201)
	expect(t, c.Do("PUT", "/preferences/favorite-template", q{"template_id": tid}), 200)
	expect(t, c.Do("DELETE", fmt.Sprintf("/templates/%d", template), nil), 409)
	expect(t, c.Do("DELETE", fmt.Sprintf("/templates/%d", tid), nil), 204)

	expect(t, c.Do("GET", "/examples", nil), 200)
	expect(t, c.Do("GET", "/examples/informe-ventas", nil), 200)
	expect(t, c.Do("GET", "/examples/nada", nil), 404)
	expect(t, c.Do("POST", "/examples/informe-ventas/copy", nil), 201)
	dupe := c.Do("POST", base+"/duplicate", nil)
	expect(t, dupe, 201)
	expect(t, c.Do("DELETE", fmt.Sprintf("/presentations/%d", id(dupe)), nil), 204)
	expect(t, c.Do("DELETE", base, nil), 204)
	expect(t, c.Do("GET", base, nil), 404)
	_ = http.StatusOK
}

func reversed(slides []q) []int {
	ids := make([]int, len(slides))
	for index, slide := range slides {
		ids[len(slides)-1-index] = int(slide["id"].(float64))
	}
	return ids
}
