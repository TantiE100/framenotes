package spreadsheet_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"framenotes/api/internal/infrastructure/outbound/spreadsheet"
)

func write(t *testing.T, name string, data []byte) string {
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestDelimitedFiles(t *testing.T) {
	reader := spreadsheet.NewReader()
	cases := []struct {
		name      string
		extension string
		content   []byte
		cell      string
	}{
		{"comma.csv", "csv", []byte("a,b\n1,2\n"), "b"},
		{"semicolon.csv", "CSV", []byte("a;b\n1;2\n"), "b"},
		{"tabs.tsv", "tsv", []byte("a\tb\n1\t2\n"), "b"},
		{"bom.csv", "csv", append([]byte{0xEF, 0xBB, 0xBF}, []byte("a,b\n1,2\n")...), "a"},
		{"latin1.csv", "csv", []byte("Regi\xf3n,total\nSur,1\n"), "Región"},
	}
	for _, item := range cases {
		sheets, err := reader.Sheets(context.Background(), write(t, item.name, item.content), item.extension)
		if err != nil || len(sheets) != 1 || len(sheets[0].Rows) != 2 || sheets[0].Rows[0][0] != item.cell && sheets[0].Rows[0][1] != item.cell {
			t.Errorf("%s: %v %v", item.name, sheets, err)
		}
	}
	if _, err := reader.Sheets(context.Background(), "/no/existe.csv", "csv"); err == nil {
		t.Fatal("missing file")
	}
	if _, err := reader.Sheets(context.Background(), write(t, "x.ods", []byte("x")), "ods"); err == nil {
		t.Fatal("unsupported")
	}
}

func TestWorkbook(t *testing.T) {
	reader := spreadsheet.NewReader()
	sheets, err := reader.Sheets(context.Background(), "../../../seed/assets/ventas.xlsx", "xlsx")
	if err != nil || len(sheets) < 2 || len(sheets[0].Rows) < 2 {
		t.Fatalf("%v %v", sheets, err)
	}
	if _, err := reader.Sheets(context.Background(), write(t, "roto.xlsx", []byte("no es un libro")), "xlsx"); err == nil {
		t.Fatal("broken workbook")
	}
	cancelled, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := reader.Sheets(cancelled, "../../../seed/assets/ventas.xlsx", "xlsx"); err == nil {
		t.Fatal("cancelled")
	}
}
