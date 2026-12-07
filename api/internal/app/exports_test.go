package app_test

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"
)

func waitExport(t *testing.T, d *deck, export int) string {
	t.Helper()
	for i := 0; i < 200; i++ {
		var body q
		d.c.Do("GET", fmt.Sprintf("%s/exports/%d", d.base, export), nil).JSON(&body)
		if status := body["status"].(string); status != "queued" && status != "rendering" {
			return status
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatal("the export never finished")
	return ""
}

func TestExportLifecycle(t *testing.T) {
	d := newDeck(t)
	c := d.c
	d.env.Renderer.Err = errors.New("render down")
	failed := c.Do("POST", d.base+"/exports", q{"format": "pdf"})
	expect(t, failed, 202)
	if waitExport(t, d, id(failed)) != "failed" {
		t.Fatal("renderer failure must fail the export")
	}
	expect(t, c.Do("GET", fmt.Sprintf("%s/exports/%d/file", d.base, id(failed)), nil), 409)
	d.env.Renderer.Err = nil
	edit := c.Do("POST", fmt.Sprintf("%s/slides/%d/edits", d.base, d.slideID(0)), q{"revision": d.revision(), "edits": []q{{"op": "set_image", "slot": "image", "asset_id": d.logo, "alt": "Logo"}}})
	expect(t, edit, 200)
	ready := c.Do("POST", d.base+"/exports", q{"format": "pptx"})
	expect(t, ready, 202)
	if waitExport(t, d, id(ready)) != "ready" {
		t.Fatal("export should be ready")
	}
	if len(d.env.Renderer.Last.Images) != 1 || d.env.Renderer.Last.Author == "" {
		t.Fatalf("%+v", d.env.Renderer.Last)
	}
	file := fmt.Sprintf("%s/exports/%d/file", d.base, id(ready))
	if reply := c.Raw(file); reply.Status != 200 {
		t.Fatalf("download %d", reply.Status)
	}
	if err := d.env.App.Exports.Render(context.Background(), int64(id(ready))); err != nil {
		t.Fatal(err)
	}
	if err := d.env.App.Exports.Render(context.Background(), 99999); err == nil {
		t.Fatal("unknown export")
	}
	d.env.Advance(48 * time.Hour)
	expect(t, c.Do("GET", file, nil), 409)
	if err := d.env.App.Exports.CleanExpired(context.Background()); err != nil {
		t.Fatal(err)
	}
	expect(t, c.Do("GET", fmt.Sprintf("%s/exports/%d", d.base, id(ready)), nil), 404)
	expect(t, c.Invalid("POST", d.base+"/exports", q{"format": "gif"}), 400)
}
