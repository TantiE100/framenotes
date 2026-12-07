package app_test

import (
	"fmt"
	"strings"
	"testing"
)

type call struct {
	method string
	path   string
	body   any
}

func resourceCalls(base string, slide, other int) []call {
	rev := q{"revision": 1}
	return []call{
		{"GET", base, nil},
		{"PATCH", base, q{"title": "Nuevo"}},
		{"DELETE", base, nil},
		{"POST", base + "/duplicate", nil},
		{"PUT", base + "/template", q{"template_id": 1, "revision": 1}},
		{"POST", base + "/template-copy", q{"name": "Copia"}},
		{"PUT", base + "/share", q{"enabled": true}},
		{"POST", fmt.Sprintf("%s/slides/%d/edits", base, slide), q{"revision": 1, "edits": []q{{"op": "set_notes", "notes": "x"}}}},
		{"POST", fmt.Sprintf("%s/slides/%d/duplicate", base, slide), rev},
		{"DELETE", fmt.Sprintf("%s/slides/%d?revision=1", base, slide), nil},
		{"PUT", base + "/slides/order", q{"revision": 1, "slide_ids": []int{slide}}},
		{"GET", base + "/revisions", nil},
		{"POST", base + "/undo", rev},
		{"POST", base + "/redo", rev},
		{"POST", base + "/revisions/1/restore", rev},
		{"POST", base + "/revisions/1/revert", rev},
		{"GET", base + "/messages", nil},
		{"POST", base + "/runs", q{"message": "hola", "selection": nil, "uploads": []q{}}},
		{"GET", fmt.Sprintf("%s/runs/%d", base, other), nil},
		{"GET", fmt.Sprintf("%s/runs/%d/events", base, other), nil},
		{"POST", fmt.Sprintf("%s/runs/%d/cancel", base, other), nil},
		{"POST", fmt.Sprintf("%s/runs/%d/retry", base, other), nil},
		{"POST", fmt.Sprintf("%s/runs/%d/confirm", base, other), nil},
		{"POST", fmt.Sprintf("%s/offers/%d/accept", base, other), nil},
		{"POST", fmt.Sprintf("%s/offers/%d/dismiss", base, other), nil},
		{"GET", base + "/sources", nil},
		{"POST", base + "/sources", q{"upload_id": 999}},
		{"DELETE", fmt.Sprintf("%s/sources/%d", base, other), nil},
		{"GET", base + "/datasets", nil},
		{"POST", base + "/datasets", q{"upload_id": 999, "sheet": nil}},
		{"PATCH", fmt.Sprintf("%s/datasets/%d", base, other), q{"sheet": nil, "column_types": []q{}}},
		{"DELETE", fmt.Sprintf("%s/datasets/%d", base, other), nil},
		{"PUT", fmt.Sprintf("%s/datasets/%d/file", base, other), q{"upload_id": 999, "sheet": nil}},
		{"POST", fmt.Sprintf("%s/datasets/%d/findings/h1/slide", base, other), q{"revision": 1, "position": nil}},
		{"GET", base + "/images", nil},
		{"POST", base + "/images", q{"upload_id": 999}},
		{"GET", fmt.Sprintf("%s/images/%d", base, other), nil},
		{"POST", base + "/exports", q{"format": "pdf"}},
		{"GET", fmt.Sprintf("%s/exports/%d", base, other), nil},
		{"GET", fmt.Sprintf("%s/exports/%d/file", base, other), nil},
	}
}

func TestOtherUsersAndMissingResources(t *testing.T) {
	d := newDeck(t)
	owner := d.c
	stranger := d.env.NewClient(t)
	expect(t, stranger.Do("POST", "/auth/signup", q{"name": "Beto", "email": "beto@example.com", "password": "clave-larga-2"}), 201)
	slide := d.slideID(0)
	for _, item := range resourceCalls(d.base, slide, 999) {
		reply := stranger.Invalid(item.method, item.path, item.body)
		if reply.Status != 404 {
			t.Errorf("stranger %s %s answered %d: %s", item.method, item.path, reply.Status, reply.Body)
		}
	}
	missing := "/presentations/9999"
	for _, item := range resourceCalls(missing, 999, 999) {
		if reply := owner.Invalid(item.method, item.path, item.body); reply.Status != 404 {
			t.Errorf("missing presentation %s %s answered %d: %s", item.method, item.path, reply.Status, reply.Body)
		}
	}
	for _, item := range resourceCalls(d.base, 999, 999) {
		if item.method == "GET" && strings.HasSuffix(item.path, "/events") {
			continue
		}
		reply := owner.Invalid(item.method, item.path, item.body)
		if reply.Status >= 500 {
			t.Errorf("owner %s %s answered %d: %s", item.method, item.path, reply.Status, reply.Body)
		}
	}
}

func TestBadInputs(t *testing.T) {
	d := newDeck(t)
	c := d.c
	cases := []call{
		{"GET", "/presentations/abc", nil},
		{"GET", "/presentations?limit=0", nil},
		{"GET", "/presentations?cursor=basura", nil},
		{"GET", "/presentations?search=" + strings.Repeat("x", 300), nil},
		{"GET", "/presentations?search=ventas&sort=title", nil},
		{"PATCH", d.base, q{"title": ""}},
		{"PATCH", d.base, q{"title": strings.Repeat("t", 300)}},
		{"POST", "/presentations", q{"prompt": "", "template_id": 1, "uploads": []q{}}},
		{"POST", "/presentations", q{"prompt": "hola", "template_id": 9999, "uploads": []q{}}},
		{"POST", "/presentations", q{"prompt": "hola", "template_id": 1, "uploads": []q{{"upload_id": 9999, "sheet": nil}}}},
		{"POST", d.base + "/runs", q{"message": "", "selection": nil, "uploads": []q{}}},
		{"POST", d.base + "/runs", q{"message": "hola", "selection": q{"slide_id": 9999, "element_id": nil}, "uploads": []q{}}},
		{"POST", d.base + "/runs", q{"message": "hola", "selection": q{"slide_id": d.slideID(0), "element_id": "zz"}, "uploads": []q{}}},
		{"POST", fmt.Sprintf("%s/slides/%d/edits", d.base, d.slideID(0)), q{"revision": 99, "edits": []q{{"op": "set_notes", "notes": "x"}}}},
		{"POST", fmt.Sprintf("%s/slides/%d/edits", d.base, d.slideID(0)), q{"revision": 1, "edits": []q{}}},
		{"POST", fmt.Sprintf("%s/slides/%d/edits", d.base, d.slideID(0)), q{"revision": 1, "edits": make([]q, 30)}},
		{"PUT", d.base + "/slides/order", q{"revision": 1, "slide_ids": []int{1}}},
		{"POST", d.base + "/undo", q{"revision": 1}},
		{"POST", d.base + "/redo", q{"revision": 1}},
		{"POST", d.base + "/revisions/abc/restore", q{"revision": 1}},
		{"GET", d.base + "/revisions?limit=0", nil},
		{"GET", d.base + "/messages?limit=0", nil},
		{"GET", d.base + "/messages?before=abc", nil},
		{"POST", d.base + "/exports", q{"format": "gif"}},
		{"GET", d.base + "/exports/abc", nil},
		{"POST", "/preferences", q{"category": "x", "text": "texto suficiente largo"}},
		{"POST", "/preferences", q{"category": "design", "text": "a"}},
		{"PATCH", "/preferences/9999", q{"text": "texto suficiente largo"}},
		{"DELETE", "/preferences/9999", nil},
		{"PUT", "/preferences/favorite-template", q{"template_id": 9999}},
		{"GET", "/templates/9999", nil},
		{"PATCH", "/templates/9999", q{"name": "x"}},
		{"PATCH", "/templates/1", q{"name": "x"}},
		{"DELETE", "/templates/1", nil},
		{"DELETE", "/templates/9999", nil},
		{"GET", "/templates/9999/logo", nil},
		{"GET", "/templates/1/logo", nil},
		{"POST", "/templates", q{"upload_id": 9999, "family": "academic", "name": "x"}},
		{"GET", "/examples/nada", nil},
		{"POST", "/examples/nada/copy", nil},
		{"GET", "/shared/inventado", nil},
		{"GET", "/shared/inventado/images/1", nil},
		{"POST", "/auth/login", q{"email": "nadie@example.com", "password": "clave-larga-1"}},
		{"POST", "/auth/login", q{"email": "ana@example.com", "password": "otra-clave-larga"}},
		{"POST", "/auth/signup", q{"name": "Ana", "email": "ana@example.com", "password": "clave-larga-1"}},
		{"POST", "/auth/signup", q{"name": "", "email": "x", "password": "1"}},
	}
	for _, item := range cases {
		reply := c.Invalid(item.method, item.path, item.body)
		if reply.Status >= 500 {
			t.Errorf("%s %s answered %d: %s", item.method, item.path, reply.Status, reply.Body)
		}
	}
	bad := c.Upload("virus.exe", []byte("MZ"))
	expect(t, bad, 400)
	expect(t, c.Upload("vacio.csv", nil), 400)
	expect(t, c.Upload("falso.pdf", []byte("no soy pdf")), 400)
	expect(t, c.Upload("falso.png", []byte("no soy png")), 400)
	expect(t, c.Upload("vacio.pdf", []byte("%PDF-1.4\n")), 400)
}
