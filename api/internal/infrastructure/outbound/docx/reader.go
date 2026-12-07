package docx

import (
	"archive/zip"
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"strings"

	"framenotes/api/internal/domain"
)

type Reader struct{}

func NewReader() *Reader {
	return &Reader{}
}

const maxPartBytes = 64 << 20

func readPart(archive *zip.ReadCloser, name string) ([]byte, error) {
	for _, file := range archive.File {
		if file.Name != name {
			continue
		}
		stream, err := file.Open()
		if err != nil {
			return nil, err
		}
		defer stream.Close()
		return io.ReadAll(io.LimitReader(stream, maxPartBytes))
	}
	return nil, fmt.Errorf("missing part %s", name)
}

func (r *Reader) DOCX(ctx context.Context, path string) (domain.RawDocument, error) {
	archive, err := zip.OpenReader(path)
	if err != nil {
		return domain.RawDocument{}, fmt.Errorf("open docx: %w", err)
	}
	defer archive.Close()
	body, err := readPart(archive, "word/document.xml")
	if err != nil {
		return domain.RawDocument{}, fmt.Errorf("read docx body: %w", err)
	}
	return parseBody(ctx, body)
}

func parseBody(ctx context.Context, body []byte) (domain.RawDocument, error) {
	decoder := xml.NewDecoder(strings.NewReader(string(body)))
	document := domain.RawDocument{PageCount: 1}
	page := 1
	var text strings.Builder
	heading, marked, inParagraph := false, false, false
	for {
		if err := ctx.Err(); err != nil {
			return domain.RawDocument{}, err
		}
		token, err := decoder.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return domain.RawDocument{}, fmt.Errorf("parse docx: %w", err)
		}
		switch element := token.(type) {
		case xml.StartElement:
			switch element.Name.Local {
			case "p":
				inParagraph = true
				text.Reset()
				heading = false
			case "pStyle":
				for _, attribute := range element.Attr {
					if attribute.Name.Local == "val" && (strings.HasPrefix(strings.ToLower(attribute.Value), "heading") || strings.EqualFold(attribute.Value, "title")) {
						heading = true
					}
				}
			case "lastRenderedPageBreak":
				marked = true
				if text.Len() == 0 {
					page++
				}
			case "br":
				for _, attribute := range element.Attr {
					if attribute.Name.Local == "type" && attribute.Value == "page" {
						marked = true
						page++
					}
				}
			case "tab":
				if inParagraph {
					text.WriteString(" ")
				}
			case "t":
				var value string
				if err := decoder.DecodeElement(&value, &element); err != nil {
					return domain.RawDocument{}, fmt.Errorf("parse docx text: %w", err)
				}
				text.WriteString(value)
			}
		case xml.EndElement:
			if element.Name.Local == "p" && inParagraph {
				inParagraph = false
				if value := strings.TrimSpace(text.String()); value != "" {
					document.Paragraphs = append(document.Paragraphs, domain.RawParagraph{Page: page, Heading: heading, Text: value})
				}
			}
		}
	}
	document.PageMarks = marked
	if marked {
		document.PageCount = page
	} else {
		document.PageCount = 0
		for index := range document.Paragraphs {
			document.Paragraphs[index].Page = 1
		}
	}
	return document, nil
}
