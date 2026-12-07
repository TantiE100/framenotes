package app_test

import (
	"fmt"
	"testing"

	"framenotes/api/internal/testsupport"
)

func (d *deck) revisions() []q {
	var history struct{ Items []q }
	d.c.Do("GET", d.base+"/revisions", nil).JSON(&history)
	return history.Items
}

func TestHistoryRoundTrips(t *testing.T) {
	d := newDeck(t)
	c := d.c
	expect(t, c.Do("POST", d.base+"/redo", q{"revision": d.revision()}), 409)
	expect(t, c.Do("PUT", d.base+"/template", q{"template_id": 3, "revision": d.revision()}), 200)
	expect(t, c.Do("PATCH", d.base, q{"title": "Titulo cambiado", "revision": d.revision()}), 200)
	edited := c.Do("POST", fmt.Sprintf("%s/slides/%d/edits", d.base, d.slideID(1)), q{"revision": d.revision(), "edits": []q{{"op": "set_notes", "notes": "una nota larga de prueba"}}})
	expect(t, edited, 200)
	expect(t, c.Do("POST", fmt.Sprintf("%s/slides/%d/duplicate", d.base, d.slideID(1)), q{"revision": d.revision()}), 200)
	history := d.revisions()
	design := int(history[2]["id"].(float64))
	expect(t, c.Do("POST", fmt.Sprintf("%s/revisions/%d/revert", d.base, design), q{"revision": d.revision()}), 200)
	for _, item := range d.revisions() {
		reply := c.Do("POST", fmt.Sprintf("%s/revisions/%d/revert", d.base, int(item["id"].(float64))), q{"revision": d.revision()})
		if reply.Status != 200 && reply.Status != 409 {
			t.Fatalf("revert answered %d: %s", reply.Status, reply.Body)
		}
	}
	oldest := d.revisions()
	for _, item := range oldest {
		reply := c.Do("POST", fmt.Sprintf("%s/revisions/%d/restore", d.base, int(item["id"].(float64))), q{"revision": d.revision()})
		if reply.Status != 200 && reply.Status != 409 {
			t.Fatalf("restore answered %d: %s", reply.Status, reply.Body)
		}
	}
	undone := 0
	for ; undone < 40; undone++ {
		if c.Do("POST", d.base+"/undo", q{"revision": d.revision()}).Status != 200 {
			break
		}
	}
	if undone == 0 || undone == 40 {
		t.Fatalf("undone %d", undone)
	}
	expect(t, c.Do("POST", d.base+"/undo", q{"revision": d.revision()}), 409)
	for index := 0; index < undone; index++ {
		expect(t, c.Do("POST", d.base+"/redo", q{"revision": d.revision()}), 200)
	}
	expect(t, c.Do("POST", d.base+"/redo", q{"revision": d.revision()}), 409)
	expect(t, c.Do("POST", fmt.Sprintf("%s/revisions/99999/restore", d.base), q{"revision": d.revision()}), 404)
}

func TestGuestSeesSharedImages(t *testing.T) {
	d := newDeck(t)
	c := d.c
	expect(t, c.Do("POST", fmt.Sprintf("%s/slides/%d/edits", d.base, d.slideID(0)), q{"revision": d.revision(), "edits": []q{{"op": "set_image", "slot": "image", "asset_id": d.logo, "alt": "Logo"}}}), 200)
	shared := c.Do("PUT", d.base+"/share", q{"enabled": true})
	expect(t, shared, 200)
	token := shared.Field("token").(string)
	if reply := d.env.NewClient(t).Raw(fmt.Sprintf("/shared/%s/images/%d", token, d.logo)); reply.Status != 200 {
		t.Fatalf("guest image %d", reply.Status)
	}
	if reply := d.env.NewClient(t).Raw(fmt.Sprintf("/shared/%s/images/%d", token, d.logo+50)); reply.Status != 404 {
		t.Fatalf("other image %d", reply.Status)
	}
	expect(t, c.Do("PUT", d.base+"/share", q{"enabled": false}), 200)
	if reply := d.env.NewClient(t).Raw("/shared/" + token); reply.Status != 404 {
		t.Fatalf("disabled link %d", reply.Status)
	}
}

func TestRunCancellationAndRetry(t *testing.T) {
	d := newDeck(t)
	c := d.c
	d.env.Model.Queue(testsupport.Calls(testsupport.Call{Name: "ask_confirmation", Input: q{"summary": "Cambiaria todo", "slide_ids": []int{d.slideID(0)}}}))
	started := c.Do("POST", d.base+"/runs", q{"message": "Cambia todo", "selection": nil, "uploads": []q{}})
	expect(t, started, 202)
	run := id(started)
	waitRun(t, c, d.pid, run)
	expect(t, c.Do("POST", fmt.Sprintf("%s/runs/%d/cancel", d.base, run), nil), 200)
	retried := c.Do("POST", fmt.Sprintf("%s/runs/%d/retry", d.base, run), nil)
	expect(t, retried, 202)
	waitRun(t, c, d.pid, id(retried))
	expect(t, c.Do("POST", fmt.Sprintf("%s/runs/%d/confirm", d.base, run), nil), 409)
}
