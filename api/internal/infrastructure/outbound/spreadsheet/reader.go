package spreadsheet

import (
	"bytes"
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"unicode/utf8"

	"framenotes/api/internal/domain"

	"github.com/xuri/excelize/v2"
)

type Reader struct{}

func NewReader() *Reader {
	return &Reader{}
}

func (r *Reader) Sheets(ctx context.Context, path, extension string) ([]domain.RawSheet, error) {
	switch strings.ToLower(extension) {
	case "xlsx":
		return readWorkbook(ctx, path)
	case "csv":
		return readDelimited(path, ',')
	case "tsv":
		return readDelimited(path, '\t')
	}
	return nil, fmt.Errorf("unsupported spreadsheet extension %q", extension)
}

func readWorkbook(ctx context.Context, path string) ([]domain.RawSheet, error) {
	workbook, err := excelize.OpenFile(path)
	if err != nil {
		return nil, fmt.Errorf("open workbook: %w", err)
	}
	defer workbook.Close()
	var sheets []domain.RawSheet
	for _, name := range workbook.GetSheetList() {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if visible, _ := workbook.GetSheetVisible(name); !visible {
			continue
		}
		rows, err := workbook.GetRows(name)
		if err != nil {
			return nil, fmt.Errorf("read sheet %q: %w", name, err)
		}
		sheets = append(sheets, domain.RawSheet{Name: name, Rows: rows})
	}
	return sheets, nil
}

func readDelimited(path string, delimiter rune) ([]domain.RawSheet, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read delimited file: %w", err)
	}
	raw = bytes.TrimPrefix(raw, []byte{0xEF, 0xBB, 0xBF})
	if !utf8.Valid(raw) {
		decoded := make([]rune, len(raw))
		for index, value := range raw {
			decoded[index] = rune(value)
		}
		raw = []byte(string(decoded))
	}
	if delimiter == ',' {
		delimiter = detectDelimiter(raw)
	}
	reader := csv.NewReader(bytes.NewReader(raw))
	reader.Comma, reader.FieldsPerRecord, reader.LazyQuotes = delimiter, -1, true
	var rows [][]string
	for {
		record, err := reader.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("parse delimited file: %w", err)
		}
		rows = append(rows, record)
	}
	return []domain.RawSheet{{Name: "", Rows: rows}}, nil
}

func detectDelimiter(raw []byte) rune {
	line := raw
	if index := bytes.IndexByte(raw, '\n'); index >= 0 {
		line = raw[:index]
	}
	if bytes.Count(line, []byte(";")) > bytes.Count(line, []byte(",")) {
		return ';'
	}
	return ','
}
