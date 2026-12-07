package poppler

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"strings"
	"time"

	"framenotes/api/internal/domain"
)

const extractionTimeout = 60 * time.Second

type Reader struct{}

func NewReader() *Reader {
	return &Reader{}
}

func (r *Reader) PDF(ctx context.Context, path string) (domain.RawDocument, error) {
	ctx, cancel := context.WithTimeout(ctx, extractionTimeout)
	defer cancel()
	var output, failure bytes.Buffer
	command := exec.CommandContext(ctx, "pdftotext", "-layout", "-enc", "UTF-8", path, "-")
	command.Stdout, command.Stderr = &output, &failure
	if err := command.Run(); err != nil {
		return domain.RawDocument{}, fmt.Errorf("pdftotext: %w: %s", err, strings.TrimSpace(failure.String()))
	}
	pages := strings.Split(output.String(), "\f")
	document := domain.RawDocument{PageMarks: true}
	for index, text := range pages {
		if index == len(pages)-1 && strings.TrimSpace(text) == "" {
			break
		}
		document.Pages = append(document.Pages, domain.RawPage{Number: index + 1, Text: text})
	}
	document.PageCount = len(document.Pages)
	return document, nil
}
