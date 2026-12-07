package app_test

import (
	"context"
	"encoding/binary"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"framenotes/api/internal/domain"
	"framenotes/api/internal/testsupport"
)

func offerOf(run q) int {
	return int(run["offer"].(q)["id"].(float64))
}

func TestPreferencesAndOffers(t *testing.T) {
	d := newDeck(t)
	c := d.c
	mine := c.Do("POST", "/preferences", q{"category": "design", "text": "Usar colores sobrios en todo"})
	expect(t, mine, 201)
	expect(t, c.Do("POST", "/preferences", q{"category": "design", "text": "usar COLORES sobrios en todo"}), 409)
	other := c.Do("POST", "/preferences", q{"category": "content", "text": "Siempre citar la fuente"})
	expect(t, other, 201)
	expect(t, c.Do("PATCH", fmt.Sprintf("/preferences/%d", id(other)), q{"category": "content", "text": "Usar colores sobrios en todo"}), 409)
	expect(t, c.Do("PATCH", fmt.Sprintf("/preferences/%d", id(other)), q{"category": "content", "text": "Siempre citar la fuente original"}), 200)

	propose := func(text string) testsupport.Call {
		return testsupport.Call{Name: "propose_preference", Input: q{"category": "language_tone", "text": text}}
	}
	run := d.run("Hazlo formal", nil, propose("Escribir siempre en tono formal"), propose("Otra preferencia distinta"))
	if run["offer"] == nil {
		t.Fatalf("%v", run)
	}
	accepted := c.Do("POST", fmt.Sprintf("%s/offers/%d/accept", d.base, offerOf(run)), nil)
	expect(t, accepted, 201)
	if accepted.Field("origin") != "offer" {
		t.Fatalf("%s", accepted.Body)
	}
	expect(t, c.Do("POST", fmt.Sprintf("%s/offers/%d/accept", d.base, offerOf(run)), nil), 409)
	expect(t, c.Do("POST", fmt.Sprintf("%s/offers/%d/dismiss", d.base, offerOf(run)), nil), 409)

	duplicate := d.run("Otra vez", nil, propose("Escribir siempre en tono formal"))
	if duplicate["offer"] != nil {
		t.Fatal("a saved preference must not be offered again")
	}
	second := d.run("Y esto", nil, propose("Preferir frases cortas en las viñetas"))
	expect(t, c.Do("POST", fmt.Sprintf("%s/offers/%d/dismiss", d.base, offerOf(second)), nil), 204)
	expect(t, c.Do("POST", fmt.Sprintf("%s/offers/%d/dismiss", d.base, offerOf(second)), nil), 409)

	for index := 0; index < domain.MaxPreferences; index++ {
		reply := c.Do("POST", "/preferences", q{"category": "design", "text": fmt.Sprintf("Preferencia numero %d de relleno", index)})
		if reply.Status == 409 {
			break
		}
		expect(t, reply, 201)
	}
	expect(t, c.Do("POST", "/preferences", q{"category": "design", "text": "Una preferencia mas de la cuenta"}), 409)
}

func TestImagesUploadsAndCleanup(t *testing.T) {
	d := newDeck(t)
	c := d.c
	var list struct{ Items []q }
	expect(t, c.Do("POST", d.base+"/images", q{"upload_id": uploaded(c.Upload("hoja.csv", csvData(3, 1)))}), 409)
	expect(t, c.Upload("rota.png", append([]byte("\x89PNG\r\n\x1a\n"), make([]byte, 20)...)), 400)
	webp := make([]byte, 40)
	copy(webp, "RIFF")
	copy(webp[8:], "WEBP")
	copy(webp[12:], "VP8 ")
	binary.LittleEndian.PutUint16(webp[26:], 64)
	binary.LittleEndian.PutUint16(webp[28:], 48)
	small := c.Upload("fondo.webp", webp)
	expect(t, small, 201)
	asset := c.Do("POST", d.base+"/images", q{"upload_id": id(small)})
	expect(t, asset, 201)
	if reply := c.Raw(fmt.Sprintf("%s/images/%d", d.base, id(asset))); reply.Status != 200 {
		t.Fatalf("webp image %d", reply.Status)
	}
	expect(t, c.Do("POST", d.base+"/images", q{"upload_id": id(small)}), 404)
	for index := 0; index < domain.MaxImagesPerPresentation; index++ {
		upload := c.Upload("logo.png", pngData())
		if upload.Status != 201 {
			break
		}
		if reply := c.Do("POST", d.base+"/images", q{"upload_id": id(upload)}); reply.Status == 409 {
			break
		}
	}
	over := c.Upload("logo.png", pngData())
	expect(t, over, 201)
	expect(t, c.Do("POST", d.base+"/images", q{"upload_id": id(over)}), 409)
	c.Do("GET", d.base+"/images", nil).JSON(&list)
	if len(list.Items) != domain.MaxImagesPerPresentation {
		t.Fatalf("images %d", len(list.Items))
	}

	spaced := c.Upload("  mi   reporte final  .csv  ", csvData(3, 1))
	expect(t, spaced, 201)
	expect(t, c.Upload("sin extension", []byte("hola")), 400)
	expect(t, c.Upload(strings.Repeat("n", 300)+".csv", csvData(3, 1)), 201)
	pdf, err := readSeed("plan-comercial.pdf")
	if err != nil {
		t.Fatal(err)
	}
	pages := c.Upload("plan.pdf", pdf)
	expect(t, pages, 201)
	if pages.Field("pages") == nil {
		t.Fatal("pdf pages")
	}
	expect(t, c.Upload("vacio.docx", []byte("PK\x03\x04no es un docx")), 400)
	expect(t, c.Upload("libro.xlsx", []byte("PK\x03\x04no es un libro")), 400)
	expect(t, c.Upload("fake.pdf", []byte("%PDF-1.4 roto")), 400)

	d.env.Advance(48 * time.Hour)
	if err := d.env.App.Uploads.CleanExpired(context.Background()); err != nil {
		t.Fatal(err)
	}
	expect(t, c.Do("POST", d.base+"/sources", q{"upload_id": id(pages)}), 404)
}

func TestTemplatesLifecycle(t *testing.T) {
	d := newDeck(t)
	c := d.c
	pptx := pptxData(t)
	expect(t, c.Upload("falsa.pptx", []byte("PK\x03\x04vacio")), 400)
	expect(t, c.Do("POST", "/templates", q{"upload_id": uploaded(c.Upload("hoja.csv", csvData(3, 1))), "family": "academic", "name": "Hoja"}), 409)
	imported := c.Do("POST", "/templates", q{"upload_id": uploaded(c.Upload("a.pptx", pptx)), "family": "academic", "name": "Instituto"})
	expect(t, imported, 201)
	tid := id(imported)
	expect(t, c.Invalid("POST", "/templates", q{"upload_id": uploaded(c.Upload("b.pptx", pptx)), "family": "nada", "name": "Mala"}), 400)
	expect(t, c.Do("PATCH", fmt.Sprintf("/templates/%d", tid), q{"name": "Renombrada"}), 200)
	expect(t, c.Invalid("PATCH", fmt.Sprintf("/templates/%d", tid), q{"name": ""}), 400)
	if reply := c.Raw(fmt.Sprintf("/templates/%d/logo", tid)); reply.Status != 200 {
		t.Fatalf("logo %d", reply.Status)
	}
	expect(t, c.Do("PUT", d.base+"/template", q{"template_id": tid, "revision": d.revision()}), 200)
	d.reload()
	saved := c.Do("POST", d.base+"/template-copy", q{"name": "Mi diseno guardado"})
	expect(t, saved, 201)
	expect(t, c.Do("PUT", "/preferences/favorite-template", q{"template_id": id(saved)}), 200)
	expect(t, c.Do("PUT", "/preferences/favorite-template", q{"template_id": nil}), 200)
	expect(t, c.Do("DELETE", fmt.Sprintf("/templates/%d", id(saved)), nil), 204)
	expect(t, c.Do("DELETE", fmt.Sprintf("/templates/%d", tid), nil), 204)
	for index := 0; index < domain.MaxTemplates; index++ {
		reply := c.Do("POST", d.base+"/template-copy", q{"name": fmt.Sprintf("Copia %d", index)})
		if reply.Status == 409 {
			return
		}
		expect(t, reply, 201)
	}
	expect(t, c.Do("POST", d.base+"/template-copy", q{"name": "Una de mas"}), 409)
}

func readSeed(name string) ([]byte, error) {
	return os.ReadFile("../seed/assets/" + name)
}
