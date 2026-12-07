package docx_test

import (
	"archive/zip"
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"

	"framenotes/api/internal/infrastructure/outbound/docx"
)

func build(t *testing.T, body string, parts ...string) string {
	var buffer bytes.Buffer
	archive := zip.NewWriter(&buffer)
	if len(parts) == 0 {
		file, _ := archive.Create("word/document.xml")
		file.Write([]byte(`<w:document xmlns:w="w"><w:body>` + body + `</w:body></w:document>`))
	}
	archive.Close()
	path := filepath.Join(t.TempDir(), "x.docx")
	if err := os.WriteFile(path, buffer.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestParagraphsAndHeadings(t *testing.T) {
	path := build(t, `<w:p><w:pPr><w:pStyle w:val="Heading1"/></w:pPr><w:r><w:t>Titulo</w:t></w:r></w:p>
		<w:p><w:r><w:t>Uno</w:t></w:r><w:r><w:tab/></w:r><w:r><w:t>dos</w:t></w:r></w:p>
		<w:p></w:p>
		<w:p><w:pPr><w:pStyle w:val="Title"/></w:pPr><w:r><w:t>Otro</w:t></w:r></w:p>`)
	document, err := docx.NewReader().DOCX(context.Background(), path)
	if err != nil || len(document.Paragraphs) != 3 || !document.Paragraphs[0].Heading || document.Paragraphs[1].Text != "Uno dos" || !document.Paragraphs[2].Heading {
		t.Fatalf("%+v %v", document, err)
	}
	if document.PageMarks || document.PageCount != 0 || document.Paragraphs[0].Page != 1 {
		t.Fatalf("%+v", document)
	}
}

func TestPageMarks(t *testing.T) {
	path := build(t, `<w:p><w:r><w:t>Uno</w:t></w:r></w:p><w:p><w:r><w:br w:type="page"/></w:r><w:r><w:t>Dos</w:t></w:r></w:p><w:p><w:r><w:lastRenderedPageBreak/><w:t>Tres</w:t></w:r></w:p><w:p><w:r><w:br w:type="line"/><w:t>Cuatro</w:t></w:r></w:p>`)
	document, err := docx.NewReader().DOCX(context.Background(), path)
	if err != nil || !document.PageMarks || document.PageCount != 3 || len(document.Paragraphs) != 4 || document.Paragraphs[1].Page != 2 || document.Paragraphs[2].Page != 3 {
		t.Fatalf("%+v %v", document, err)
	}
}

func TestFailures(t *testing.T) {
	reader := docx.NewReader()
	if _, err := reader.DOCX(context.Background(), "/no/existe.docx"); err == nil {
		t.Fatal("missing")
	}
	if _, err := reader.DOCX(context.Background(), build(t, "", "vacio")); err == nil {
		t.Fatal("no body")
	}
	if _, err := reader.DOCX(context.Background(), build(t, `<w:p><w:r><w:t>sin cierre`)); err == nil {
		t.Fatal("broken xml")
	}
	cancelled, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := reader.DOCX(cancelled, build(t, `<w:p><w:r><w:t>x</w:t></w:r></w:p>`)); err == nil {
		t.Fatal("cancelled")
	}
}
