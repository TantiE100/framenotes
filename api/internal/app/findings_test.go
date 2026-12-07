package app_test

import (
	"archive/zip"
	"bytes"
	"fmt"
	"strings"
	"testing"
	"time"

	"framenotes/api/internal/domain"
	"framenotes/api/internal/domain/ports"
	"framenotes/api/internal/testsupport"
)

func sumQuery(dataset int64, grouped bool) *domain.DataQuery {
	query := &domain.DataQuery{DatasetID: dataset, Measures: []domain.Measure{{Column: "total", Aggregate: domain.AggSum}}}
	if grouped {
		query.GroupBy = []domain.GroupBy{{Column: "region"}}
	}
	return query
}

func waitFindings(t *testing.T, d *deck, id int) []any {
	t.Helper()
	for i := 0; i < 200; i++ {
		var list struct{ Items []q }
		d.c.Do("GET", d.base+"/datasets", nil).JSON(&list)
		for _, item := range list.Items {
			if int(item["id"].(float64)) == id && item["findings_status"] != "pending" {
				return item["findings"].([]any)
			}
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatal("findings never finished")
	return nil
}

func TestFindingsToSlides(t *testing.T) {
	d := newDeck(t)
	number := domain.FigureFormat{Style: domain.StyleNumber, Scale: domain.ScaleOne}
	value := domain.Formula{Op: domain.FormulaValue, Operands: []domain.DataQuery{*sumQuery(2, false)}}
	d.env.Analyst.Proposals = []ports.ProposedFinding{
		{Text: "El total es {{f1}}", Formula: value, Format: number, Layout: domain.FindingStat},
		{Text: "Por región el total es {{f1}}", Formula: value, Format: number, Layout: domain.FindingChart, Query: sumQuery(2, true)},
		{Text: "Sin marca", Formula: value, Format: number, Layout: domain.FindingStat},
		{Text: "Formato {{f1}}", Formula: value, Format: domain.FigureFormat{Style: "x"}, Layout: domain.FindingStat},
		{Text: "Fórmula {{f1}}", Formula: domain.Formula{Op: "x"}, Format: number, Layout: domain.FindingStat},
		{Text: "Gráfico sin consulta {{f1}}", Formula: value, Format: number, Layout: domain.FindingChart},
		{Text: "Gráfico roto {{f1}}", Formula: value, Format: number, Layout: domain.FindingChart, Query: &domain.DataQuery{DatasetID: 2, Measures: sumQuery(2, false).Measures}},
		{Text: strings.Repeat("largo ", 200) + "{{f1}}", Formula: value, Format: number, Layout: domain.FindingStat},
	}
	extra := d.c.Upload("otra.csv", csvData(30, 2))
	attached := d.c.Do("POST", d.base+"/datasets", q{"upload_id": id(extra), "sheet": nil})
	expect(d.c.T(), attached, 201)
	dataset := id(attached)
	findings := waitFindings(t, d, dataset)
	if len(findings) != 2 {
		t.Fatalf("findings %v", findings)
	}
	var rev struct{ Revision int }
	d.c.Do("GET", d.base, nil).JSON(&rev)
	path := func(finding string) string {
		return fmt.Sprintf("%s/datasets/%d/findings/%s/slide", d.base, dataset, finding)
	}
	expect(t, d.c.Do("POST", path("h1"), q{"revision": rev.Revision - 1, "position": nil}), 409)
	expect(t, d.c.Do("POST", path("h9"), q{"revision": rev.Revision, "position": nil}), 404)
	stat := d.c.Do("POST", path("h1"), q{"revision": rev.Revision, "position": 2})
	expect(t, stat, 201)
	d.c.Do("GET", d.base, nil).JSON(&rev)
	chart := d.c.Do("POST", path("h2"), q{"revision": rev.Revision, "position": nil})
	expect(t, chart, 201)
	d.reload()
	if len(d.slides) != 8 {
		t.Fatalf("slides %d", len(d.slides))
	}
	d.env.Analyst.Err = fmt.Errorf("boom")
	again := d.c.Upload("tercera.csv", csvData(30, 3))
	third := d.c.Do("POST", d.base+"/datasets", q{"upload_id": id(again), "sheet": nil})
	expect(t, third, 201)
	waitFindings(t, d, id(third))
}

func TestSourcesLifecycle(t *testing.T) {
	d := newDeck(t)
	c := d.c
	var list struct{ Items []q }
	c.Do("GET", d.base+"/sources", nil).JSON(&list)
	if len(list.Items) != 1 {
		t.Fatalf("%v", list.Items)
	}
	d.env.Summary.Err = fmt.Errorf("sin resumen")
	second := c.Upload("otra.txt", []byte(strings.Repeat(noteText, 6)))
	attached := c.Do("POST", d.base+"/sources", q{"upload_id": id(second)})
	expect(t, attached, 201)
	time.Sleep(300 * time.Millisecond)
	docx := c.Upload("perfil.docx", docxBytes(t))
	expect(t, c.Do("POST", d.base+"/sources", q{"upload_id": id(docx)}), 201)
	expect(t, c.Do("POST", d.base+"/sources", q{"upload_id": id(c.Upload("hoja.csv", csvData(3, 1)))}), 409)
	expect(t, c.Do("DELETE", fmt.Sprintf("%s/sources/%d", d.base, id(attached)), nil), 204)
	cited := d.run("Cita la nota", nil,
		testsupport.Call{Name: "update_slide", Input: q{"slide_id": d.slideID(1), "layout": "", "elements": []q{}, "notes": "", "citations": []q{{"source_id": d.source, "page": 0, "section": "Notas", "quote": "Las ventas crecieron 12 % durante el semestre", "claim": "Crecieron"}}}},
		testsupport.Call{Name: "read_source", Input: q{"source_id": d.source, "page": 0, "section": "Notas"}},
	)
	if cited["status"] != "completed" {
		t.Fatalf("%v", cited)
	}
	expect(t, c.Do("DELETE", fmt.Sprintf("%s/sources/%d", d.base, d.source), nil), 204)
	d.reload()
	flagged := false
	for _, slide := range d.slides {
		if len(slide["review"].([]any)) > 0 {
			flagged = true
		}
	}
	if !flagged {
		t.Fatal("removing a cited source must flag the slide")
	}
}

func docxBytes(t *testing.T) []byte {
	t.Helper()
	var buffer bytes.Buffer
	archive := zip.NewWriter(&buffer)
	write := func(name, content string) {
		file, err := archive.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		file.Write([]byte(content))
	}
	write("[Content_Types].xml", `<?xml version="1.0" encoding="UTF-8"?><Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"><Default Extension="xml" ContentType="application/xml"/><Override PartName="/word/document.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.document.main+xml"/></Types>`)
	write("_rels/.rels", `<?xml version="1.0" encoding="UTF-8"?><Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="word/document.xml"/></Relationships>`)
	var body strings.Builder
	body.WriteString(`<w:p><w:pPr><w:pStyle w:val="Heading1"/></w:pPr><w:r><w:t>Perfil del proyecto</w:t></w:r></w:p>`)
	for i := 0; i < 6; i++ {
		body.WriteString(`<w:p><w:r><w:t>` + noteText + `</w:t></w:r></w:p>`)
	}
	write("word/document.xml", `<?xml version="1.0" encoding="UTF-8"?><w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"><w:body>`+body.String()+`</w:body></w:document>`)
	if err := archive.Close(); err != nil {
		t.Fatal(err)
	}
	return buffer.Bytes()
}
