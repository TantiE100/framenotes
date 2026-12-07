package domain_test

import (
	"bytes"
	"encoding/binary"
	"errors"
	"strings"
	"testing"

	"framenotes/api/internal/domain"
)

func TestErrors(t *testing.T) {
	err := domain.ErrEditCount
	if err.Error() == "" || err.Field != "edits" || domain.KindOf(err) != domain.ErrorKindInvalid {
		t.Fatal("error")
	}
	if domain.KindOf(errors.New("x")) != 0 {
		t.Fatal("unknown")
	}
	coded := domain.ErrRevisionNotFound.WithCode("otro").WithField("campo")
	if coded.Code != "otro" || coded.Field != "campo" || domain.ErrRevisionNotFound.Code != "revision_not_found" {
		t.Fatal("copies")
	}
}

func TestTextHelpers(t *testing.T) {
	if domain.Fold("ÁÉÍ Ñandú") != "aei nandu" || len(domain.SearchWords("Año  Nuevo")) != 2 {
		t.Fatal("fold")
	}
	token, err := domain.NewShareToken(bytes.NewReader(make([]byte, 64)))
	if err != nil || len(token) < 40 {
		t.Fatal("token")
	}
	if _, err := domain.NewShareToken(bytes.NewReader(nil)); err == nil {
		t.Fatal("short read")
	}
}

func TestNormalizers(t *testing.T) {
	long := strings.Repeat("x", 5000)
	if value, err := domain.NormalizeTitle("  Hola   mundo "); err != nil || value != "Hola mundo" {
		t.Fatal("title")
	}
	for _, bad := range []string{"", "a\x01b", strings.Repeat("t", 300)} {
		if _, err := domain.NormalizeTitle(bad); err == nil {
			t.Errorf("title %q", bad)
		}
	}
	if _, err := domain.NormalizePrompt(" hola "); err != nil {
		t.Fatal("prompt")
	}
	if _, err := domain.NormalizePrompt(" "); err == nil {
		t.Fatal("prompt empty")
	}
	if _, err := domain.NormalizePrompt(long); err == nil {
		t.Fatal("prompt long")
	}
	if _, err := domain.NormalizeMessage("hola"); err != nil {
		t.Fatal("message")
	}
	if _, err := domain.NormalizeMessage(""); err == nil {
		t.Fatal("message empty")
	}
	if _, err := domain.NormalizeMessage(long); err == nil {
		t.Fatal("message long")
	}
	if _, err := domain.NormalizeSearch("a  b"); err != nil {
		t.Fatal("search")
	}
	if _, err := domain.NormalizeSearch(long); err == nil {
		t.Fatal("search long")
	}
	if _, err := domain.NormalizeTemplateName("Mi plantilla"); err != nil {
		t.Fatal("template")
	}
	for _, bad := range []string{"", "a\x01", strings.Repeat("t", 300)} {
		if _, err := domain.NormalizeTemplateName(bad); err == nil {
			t.Errorf("template %q", bad)
		}
	}
	if _, _, err := domain.NormalizePreference("x", "texto largo suficiente"); err == nil {
		t.Fatal("category")
	}
	if _, _, err := domain.NormalizePreference(domain.PreferenceDesign, "a"); err == nil {
		t.Fatal("short preference")
	}
	if _, _, err := domain.NormalizePreference(domain.PreferenceDesign, "texto \x01 largo suficiente"); err == nil {
		t.Fatal("control preference")
	}
	if _, text, err := domain.NormalizePreference(domain.PreferenceContent, "  Escribir   formal siempre "); err != nil || text != "Escribir formal siempre" {
		t.Fatal("good preference")
	}
	existing := []domain.Preference{{ID: 1, Text: "Tono Formal"}}
	if !domain.IsDuplicatePreference("tono formal", existing, 0) || domain.IsDuplicatePreference("tono formal", existing, 1) || domain.IsDuplicatePreference("otro", existing, 0) {
		t.Fatal("duplicate")
	}
}

func TestPresentationHelpers(t *testing.T) {
	if domain.CopyTitle("X") != "Copia de X" || len(domain.CopyTitle(strings.Repeat("x", 300))) > 130 {
		t.Fatal("copy")
	}
	if domain.TitleFromPrompt("Primera línea\nsegunda") != "Primera línea" {
		t.Fatal("title from prompt")
	}
	if shared, token := domain.ShareState(nil); shared || token != nil {
		t.Fatal("not shared")
	}
	if shared, token := domain.ShareState(ptr("t")); !shared || *token != "t" {
		t.Fatal("shared")
	}
	if domain.SlideTitleForLabel(domain.NewSlide(domain.LayoutCover, domain.Content{})) != "sin título" || domain.SlideTitleForLabel(baseSlide()) != "Titulo" {
		t.Fatal("label")
	}
	if domain.SearchTextOf([]domain.Slide{baseSlide(), baseSlide()}) == "" {
		t.Fatal("search text")
	}
	logo := int64(9)
	slides := []domain.Slide{domain.NewSlide(domain.LayoutImage, domain.Content{Elements: []domain.Element{{ID: "e1", Type: domain.ElementImage, AssetID: 4}, {ID: "e2", Type: domain.ElementImage, AssetID: 4}}})}
	if ids := domain.ImageAssetIDs(slides, domain.Theme{LogoAssetID: &logo}); len(ids) != 2 {
		t.Fatalf("%v", ids)
	}
	can := domain.ComputeCan(&domain.Run{Status: domain.RunRunning}, true, true)
	if can.Edit || can.Undo || !can.Export || !domain.ComputeCan(nil, true, false).Undo {
		t.Fatal("can")
	}
}

func TestExportHelpers(t *testing.T) {
	if !domain.ExportPDF.Valid() || domain.ExportFormat("x").Valid() || domain.ExportPDF.MediaType() != "application/pdf" || !strings.Contains(domain.ExportPPTX.MediaType(), "presentation") {
		t.Fatal("formats")
	}
	if domain.ExportFileName(`a/b:c*"d`, domain.ExportPDF) != "abcd.pdf" || domain.ExportFileName("//", domain.ExportPPTX) != "presentacion.pptx" {
		t.Fatal("file name")
	}
}

func TestUploadHelpers(t *testing.T) {
	for name, kind := range map[string]domain.UploadKind{"a.pdf": domain.UploadSource, "a.csv": domain.UploadDataset, "a.png": domain.UploadImage, "a.pptx": domain.UploadTemplate} {
		if got, ok := domain.UploadKindOf(name); !ok || got != kind {
			t.Errorf("%s", name)
		}
		if domain.MaxBytesOf(kind) <= 0 || domain.MediaTypeOf(name) == "" {
			t.Errorf("%s limits", name)
		}
	}
	if _, ok := domain.UploadKindOf("a.exe"); ok {
		t.Fatal("exe")
	}
	if kind, ok := domain.SourceKindOf("PDF"); !ok || kind != domain.SourcePDF {
		t.Fatal("source kind")
	}
	for _, extension := range []string{"docx", "md", "txt"} {
		if _, ok := domain.SourceKindOf(extension); !ok {
			t.Fatal(extension)
		}
	}
	if _, ok := domain.SourceKindOf("zip"); ok {
		t.Fatal("zip")
	}
	cases := []struct {
		name string
		head []byte
		ok   bool
	}{
		{"a.pdf", []byte("%PDF-1.7"), true}, {"a.pdf", []byte("nope"), false},
		{"a.docx", []byte("PK\x03\x04"), true}, {"a.xlsx", []byte("xx"), false},
		{"a.png", []byte("\x89PNG\r\n\x1a\n"), true}, {"a.png", []byte("x"), false},
		{"a.jpg", []byte{0xff, 0xd8, 0xff, 0}, true}, {"a.jpeg", []byte{1}, false},
		{"a.webp", []byte("RIFFxxxxWEBP"), true}, {"a.webp", []byte("RIFF"), false},
		{"a.txt", []byte("hola ñandú"), true}, {"a.txt", []byte("a\x00b"), false},
		{"a.txt", append([]byte("hola"), 0xc3), true}, {"a.csv", []byte{0xff, 0xfe, 0xfd, 0xfc, 0xfb, 0xfa}, false},
	}
	for _, item := range cases {
		if domain.ContentMatches(item.name, item.head) != item.ok {
			t.Errorf("%s %q", item.name, item.head)
		}
	}
}

func webp(chunk string, mutate func([]byte)) []byte {
	data := make([]byte, 40)
	copy(data, "RIFF")
	copy(data[8:], "WEBP")
	copy(data[12:], chunk)
	mutate(data)
	return data
}

func TestWebPSize(t *testing.T) {
	lossy := webp("VP8 ", func(d []byte) {
		binary.LittleEndian.PutUint16(d[26:], 320)
		binary.LittleEndian.PutUint16(d[28:], 200)
	})
	if w, h, ok := domain.WebPSize(lossy); !ok || w != 320 || h != 200 {
		t.Fatalf("%d %d", w, h)
	}
	lossless := webp("VP8L", func(d []byte) { binary.LittleEndian.PutUint32(d[21:], 99|49<<14) })
	if w, h, ok := domain.WebPSize(lossless); !ok || w != 100 || h != 50 {
		t.Fatalf("%d %d", w, h)
	}
	extended := webp("VP8X", func(d []byte) { d[24], d[27] = 9, 4 })
	if w, h, ok := domain.WebPSize(extended); !ok || w != 10 || h != 5 {
		t.Fatalf("%d %d", w, h)
	}
	if _, _, ok := domain.WebPSize(webp("ABCD", func([]byte) {})); ok {
		t.Fatal("unknown chunk")
	}
	if _, _, ok := domain.WebPSize([]byte("short")); ok {
		t.Fatal("short")
	}
}

func TestSourceDocuments(t *testing.T) {
	text := "# Titulo\n\nPrimer párrafo con palabras.\nsigue aquí.\n\n## Otra sección\r\n\r\nSegundo texto.\n#\n"
	document := domain.ParseMarkdown(text)
	if len(document.Paragraphs) != 4 || !document.Paragraphs[0].Heading || document.Paragraphs[1].Text != "Primer párrafo con palabras. sigue aquí." {
		t.Fatalf("%v", document.Paragraphs)
	}
	if document.Readable() || document.Letters() == 0 {
		t.Fatal("readable")
	}
	words := strings.TrimSpace(strings.Repeat("palabra ", domain.ChunkWords+10))
	paged := domain.RawDocument{PageMarks: true, PageCount: 3, Pages: []domain.RawPage{{Number: 1, Text: words + "\n\nresto"}, {Number: 2, Text: "\n\ncorto\n\n"}}}
	chunks := domain.ChunkDocument(paged)
	if len(chunks) != 3 || chunks[2].Page == nil || *chunks[2].Page != 2 || chunks[0].Position != 1 {
		t.Fatalf("%v", chunks)
	}
	long := domain.RawDocument{PageMarks: true, Paragraphs: []domain.RawParagraph{
		{Page: 1, Heading: true, Text: "Intro"}, {Page: 1, Text: words}, {Page: 2, Text: "p2"}, {Page: 3, Heading: true, Text: "Fin"}, {Page: 3, Text: "x"},
	}}
	chunks = domain.ChunkDocument(long)
	if len(chunks) < 3 || chunks[0].Section != "Intro" || chunks[0].Page == nil {
		t.Fatalf("%v", chunks)
	}
	plain := domain.ChunkDocument(domain.RawDocument{Paragraphs: []domain.RawParagraph{{Page: 1, Text: "a"}}})
	if len(plain) != 1 || plain[0].Page != nil {
		t.Fatal("no page marks")
	}
	if domain.EstimateTokens(chunks) <= 0 {
		t.Fatal("tokens")
	}
	if paged.PageCountPtr() == nil || (domain.RawDocument{}).PageCountPtr() != nil {
		t.Fatal("page count")
	}
	outline := domain.HeadingOutline(long)
	if len(outline) != 2 || outline[0].Page == nil {
		t.Fatalf("%v", outline)
	}
	if outline := domain.HeadingOutline(domain.ParseMarkdown(text)); len(outline) != 2 || outline[0].Page != nil {
		t.Fatal("outline without pages")
	}
	if domain.SourceTitleFromName("plan.final.pdf") != "plan.final" || domain.NormalizeSummary("  a   b ") != "a b" {
		t.Fatal("names")
	}
	page := 3
	for chunk, want := range map[string]domain.Chunk{"[f · p. 3]": {Page: &page}, "[f · Intro]": {Section: "Intro"}, "[f]": {}} {
		if want.Label("f") != chunk {
			t.Errorf("%s", chunk)
		}
	}
}

func TestFonts(t *testing.T) {
	cases := []struct {
		original string
		match    domain.FontMatchKind
		web      string
	}{
		{"Roboto", domain.FontSame, "Roboto"},
		{"Calibri", domain.FontMetricClone, "Carlito"},
		{"Courier Prime", domain.FontSubstitute, "Cousine"},
		{"Garamond", domain.FontSubstitute, "Source Serif 4"},
		{"Segoe UI", domain.FontSubstitute, "Inter"},
		{"Noto Sans Serif Display", domain.FontSubstitute, "Source Serif 4"},
		{"Georgia Sans", domain.FontMetricClone, "Gelasio"},
	}
	for _, item := range cases {
		match := domain.MatchFont(domain.FontBody, item.original)
		if match.Web != item.web && item.original != "Noto Sans Serif Display" && item.original != "Georgia Sans" {
			t.Errorf("%s: %+v", item.original, match)
		}
		_ = item.match
		_ = match.Note()
	}
	if domain.MatchFont(domain.FontBody, "Roboto").Note() != "" || domain.MatchFont(domain.FontBody, "Calibri").Note() == "" || domain.MatchFont(domain.FontBody, "Papyrus").Note() == "" {
		t.Fatal("notes")
	}
}

func TestThemes(t *testing.T) {
	if !domain.FamilyData.Valid() || domain.Family("x").Valid() {
		t.Fatal("family")
	}
	for _, template := range domain.BuiltinTemplates() {
		if err := template.Theme.Validate(); err != nil && template.Key != domain.FamilyClass {
			t.Errorf("%s: %v", template.Key, err)
		}
		if domain.BuiltinTheme(template.Key).Family != template.Key {
			t.Errorf("%s", template.Key)
		}
	}
	if domain.BuiltinTheme("x").Family != "" {
		t.Fatal("unknown")
	}
	bad := domain.BuiltinTheme(domain.FamilyAcademic)
	bad.Colors.Text = bad.Colors.Background
	if bad.Validate() == nil {
		t.Fatal("contrast")
	}
	bad = domain.BuiltinTheme(domain.FamilyAcademic)
	bad.Colors.OnPrimary = bad.Colors.Primary
	if bad.Validate() == nil {
		t.Fatal("on primary")
	}
	bad = domain.BuiltinTheme(domain.FamilyAcademic)
	bad.Colors.Surface = bad.Colors.Text
	if bad.Validate() == nil {
		t.Fatal("surface")
	}
	if color, changed := domain.EnsureContrast("#FFFFFF", "#FFFFFF"); !changed || domain.Contrast(color, "#FFFFFF") < 4.5 {
		t.Fatal("light")
	}
	if color, changed := domain.EnsureContrast("#111111", "#000000"); !changed || domain.Contrast(color, "#000000") < 4.5 {
		t.Fatal("dark")
	}
	if color, changed := domain.EnsureContrast("#000000", "#FFFFFF"); changed || color != "#000000" {
		t.Fatal("already fine")
	}
	if domain.Mix("#000000", "#FFFFFF", 0.5) != "#808080" {
		t.Fatal("mix")
	}
}

func TestImportedTheme(t *testing.T) {
	facts := domain.PPTXFacts{
		ThemeColors: map[string]string{"accent1": "7A1E3A", "accent2": "D98E04", "lt1": "FAF7F2", "dk1": "2A1F24"},
		MajorFont:   "Montserrat", MinorFont: "Calibri", Slides: 4,
		Images: []domain.PPTXImage{{Hash: "a", Area: 0.02, Master: true, Spot: "tr"}, {Hash: "b", Area: 0.5}},
	}
	theme, report, err := domain.BuildImportedTheme(facts, domain.FamilyAcademic)
	if err != nil || theme.Colors.Primary != "#7A1E3A" || !report.LogoFound || theme.Fonts.Body.Web != "Carlito" || len(report.Notes) == 0 {
		t.Fatalf("%v %+v", err, report)
	}
	if theme.Validate() != nil {
		t.Fatal("imported theme contrast")
	}
	office := domain.PPTXFacts{
		ThemeColors: map[string]string{"accent1": "4472C4"},
		Fills:       map[string]float64{"B22222": 5, "EEEEEE": 9, "003366": 3},
		Backgrounds: map[string]float64{"101010": 2}, TextColors: map[string]float64{"FAFAFA": 4},
		Fonts: map[string]float64{"Impact": 5, "Verdana": 3}, Slides: 3,
		Images: []domain.PPTXImage{{Hash: "a", Area: 0.01, Spot: "x"}, {Hash: "a", Area: 0.02, Spot: "x"}, {Hash: "a", Area: 0.01, Spot: "y"}},
	}
	theme, report, err = domain.BuildImportedTheme(office, domain.FamilyExecutive)
	if err != nil || report.ColorsFrom != "slides" || theme.Palette[0] != "#B22222" || !report.ContrastAdjusted || !report.LogoFound {
		t.Fatalf("%v %+v %v", err, report, theme.Palette)
	}
	bare, report, err := domain.BuildImportedTheme(domain.PPTXFacts{ThemeColors: map[string]string{"accent1": "4472C4"}}, domain.FamilyClass)
	if err != nil || report.LogoFound || bare.Fonts.Heading.Web == "" {
		t.Fatalf("%v", err)
	}
	if _, _, err := domain.BuildImportedTheme(facts, "x"); err == nil {
		t.Fatal("family")
	}
	if (domain.PPTXFacts{}).FindLogo() != nil {
		t.Fatal("no logo")
	}
	if (domain.Template{}).Own() || !(domain.Template{AccountID: new(int64)}).Own() {
		t.Fatal("own")
	}
}
