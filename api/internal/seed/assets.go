package seed

import (
	"archive/zip"
	"bytes"
	"embed"
	"fmt"
	"html"
	"math/rand"
	"strings"
	"time"
)

//go:embed assets/*
var files embed.FS

const (
	surveyResponses = 1200
	surveySeed      = 2026
)

func asset(name string) []byte {
	data, err := files.ReadFile("assets/" + name)
	if err != nil {
		panic(err)
	}
	return data
}

func survey() []byte {
	random := rand.New(rand.NewSource(surveySeed))
	careers := []string{"Sistemas", "Contaduría", "Derecho", "Diseño", "Enfermería"}
	channels := []string{"Redes sociales", "Compañeros", "Docentes", "Cartelera"}
	var out strings.Builder
	out.WriteString("Fecha,Carrera,Semestre,Usa la app,Horas por semana,Satisfacción,Medio por el que la conoció\n")
	start := time.Date(2026, 8, 3, 0, 0, 0, 0, time.UTC)
	for index := 0; index < surveyResponses; index++ {
		date := start.AddDate(0, 0, random.Intn(60))
		career := careers[random.Intn(len(careers))]
		uses := "Sí"
		if random.Float64() < 0.28 {
			uses = "No"
		}
		hours := 1 + random.Intn(9)
		satisfaction := 3 + random.Intn(3)
		if career == "Sistemas" && random.Float64() < 0.4 {
			satisfaction = 5
		}
		fmt.Fprintf(&out, "%s,%s,%d,%s,%d,%d,%s\n", date.Format("2006-01-02"), career, 1+random.Intn(10), uses, hours, satisfaction, channels[random.Intn(len(channels))])
	}
	return []byte(out.String())
}

type paragraph struct {
	heading bool
	text    string
	pageEnd bool
}

func profileDocument() []byte {
	paragraphs := []paragraph{
		{true, "Perfil de proyecto: separación de residuos en el campus", false},
		{false, "El proyecto propone un sistema de contenedores diferenciados y una campaña de sensibilización para reducir los residuos que llegan al relleno sanitario desde el campus universitario.", false},
		{true, "1. Problema", false},
		{false, "El campus genera cerca de 640 kilogramos de residuos por día y menos del 15 % se separa en origen. Los contenedores actuales no distinguen papel, plástico y orgánicos, y el personal de limpieza los mezcla al recoger.", true},
		{true, "2. Objetivo general", false},
		{false, "Aumentar la separación de residuos en origen hasta el 40 % en un semestre, con contenedores señalizados y un registro semanal de lo recolectado por tipo.", false},
		{true, "3. Objetivos específicos", false},
		{false, "Instalar 24 puntos de separación en aulas, pasillos y cafetería. Capacitar al personal de limpieza en dos jornadas. Medir cada semana los kilogramos por tipo de residuo.", true},
		{true, "4. Alcance", false},
		{false, "Incluye el bloque principal y la cafetería. No incluye los laboratorios, que tienen un manejo especial de residuos.", false},
		{true, "5. Cronograma", false},
		{false, "La primera fase, de diagnóstico, dura cuatro semanas. La instalación se hace en las dos semanas siguientes y la medición continúa durante diez semanas.", true},
		{true, "6. Presupuesto", false},
		{false, "El presupuesto estimado es de 18 500 Bs: contenedores 11 200 Bs, señalética 3 100 Bs, capacitación 1 800 Bs y materiales de campaña 2 400 Bs.", false},
	}
	var body strings.Builder
	for _, item := range paragraphs {
		body.WriteString("<w:p>")
		if item.heading {
			body.WriteString(`<w:pPr><w:pStyle w:val="Heading1"/></w:pPr>`)
		}
		fmt.Fprintf(&body, "<w:r><w:t>%s</w:t></w:r>", html.EscapeString(item.text))
		if item.pageEnd {
			body.WriteString("<w:r><w:lastRenderedPageBreak/></w:r>")
		}
		body.WriteString("</w:p>")
	}
	document := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?><w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"><w:body>` + body.String() + `</w:body></w:document>`
	types := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?><Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"><Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/><Default Extension="xml" ContentType="application/xml"/><Override PartName="/word/document.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.document.main+xml"/></Types>`
	rels := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?><Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="word/document.xml"/></Relationships>`
	var buffer bytes.Buffer
	archive := zip.NewWriter(&buffer)
	for name, content := range map[string]string{"[Content_Types].xml": types, "_rels/.rels": rels, "word/document.xml": document} {
		entry, err := archive.Create(name)
		if err != nil {
			panic(err)
		}
		if _, err := entry.Write([]byte(content)); err != nil {
			panic(err)
		}
	}
	if err := archive.Close(); err != nil {
		panic(err)
	}
	return buffer.Bytes()
}
