package domain

import (
	"bytes"
	"encoding/binary"
	"path"
	"strings"
	"time"
	"unicode/utf8"
)

var (
	ErrUploadNotFound  = notFound("No encontramos este archivo.").WithCode("upload_not_found")
	ErrUploadKind      = conflict("Este archivo no sirve para eso.").WithCode("upload_kind").WithField("upload_id")
	ErrFileRequired    = invalid("Elige un archivo.").WithField("file")
	ErrFileUnsupported = invalid("Este formato no se puede leer. Usa PDF, DOCX, Markdown, texto, CSV, TSV, XLSX, PNG, JPEG, WebP o PPTX.").WithCode("unsupported_file").WithField("file")
	ErrFileUnreadable  = invalid("El archivo está dañado o no es del formato que dice su nombre.").WithCode("unreadable_file").WithField("file")
	ErrFileTooLarge    = &Error{Kind: ErrorKindTooLarge, Message: "El archivo pasa el tamaño permitido para su tipo.", Code: "file_too_large", Field: "file"}
	ErrImageLimit      = conflict("Una presentación admite hasta 30 imágenes.").WithCode("image_limit")
	ErrAssetNotFound   = notFound("No encontramos esta imagen.").WithCode("asset_not_found")
	ErrImageUnreadable = invalid("La imagen no se puede leer.").WithCode("unreadable_file").WithField("file")
)

type UploadKind string

const (
	UploadSource   UploadKind = "source"
	UploadDataset  UploadKind = "dataset"
	UploadImage    UploadKind = "image"
	UploadTemplate UploadKind = "template"
)

type Upload struct {
	ID        int64
	AccountID int64
	Kind      UploadKind
	Name      string
	MediaType string
	ByteSize  int64
	Path      string
	Pages     *int
	Sheets    []SheetInfo
	Suggested *string
	Width     *int
	Height    *int
	CreatedAt time.Time
	ExpiresAt time.Time
}

func Extension(name string) string {
	return strings.ToLower(strings.TrimPrefix(path.Ext(name), "."))
}

func UploadKindOf(name string) (UploadKind, bool) {
	extension := Extension(name)
	for kind, extensions := range map[UploadKind][]string{UploadSource: SourceExtensions, UploadDataset: DatasetExtensions, UploadImage: ImageExtensions, UploadTemplate: TemplateExtensions} {
		for _, known := range extensions {
			if known == extension {
				return kind, true
			}
		}
	}
	return "", false
}

func MaxBytesOf(kind UploadKind) int64 {
	switch kind {
	case UploadSource:
		return MaxSourceBytes
	case UploadDataset:
		return MaxDatasetBytes
	case UploadImage:
		return MaxImageBytes
	}
	return MaxTemplateBytes
}

var mediaTypes = map[string]string{
	"pdf": "application/pdf", "docx": "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
	"md": "text/markdown", "txt": "text/plain", "csv": "text/csv", "tsv": "text/tab-separated-values",
	"xlsx": "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", "png": "image/png", "jpg": "image/jpeg",
	"jpeg": "image/jpeg", "webp": "image/webp", "pptx": "application/vnd.openxmlformats-officedocument.presentationml.presentation",
}

func MediaTypeOf(name string) string {
	return mediaTypes[Extension(name)]
}

func ContentMatches(name string, head []byte) bool {
	switch Extension(name) {
	case "pdf":
		return bytes.HasPrefix(head, []byte("%PDF"))
	case "docx", "xlsx", "pptx":
		return bytes.HasPrefix(head, []byte("PK\x03\x04"))
	case "png":
		return bytes.HasPrefix(head, []byte("\x89PNG\r\n\x1a\n"))
	case "jpg", "jpeg":
		return bytes.HasPrefix(head, []byte{0xff, 0xd8, 0xff})
	case "webp":
		return len(head) >= 12 && string(head[0:4]) == "RIFF" && string(head[8:12]) == "WEBP"
	}
	return !bytes.Contains(head, []byte{0}) && validUTF8Prefix(head)
}

func validUTF8Prefix(head []byte) bool {
	for trim := 0; trim <= utf8.UTFMax && trim <= len(head); trim++ {
		if utf8.Valid(head[:len(head)-trim]) {
			return true
		}
	}
	return false
}

func WebPSize(data []byte) (int, int, bool) {
	if len(data) < 30 || string(data[0:4]) != "RIFF" || string(data[8:12]) != "WEBP" {
		return 0, 0, false
	}
	switch string(data[12:16]) {
	case "VP8 ":
		return int(binary.LittleEndian.Uint16(data[26:28]) & 0x3fff), int(binary.LittleEndian.Uint16(data[28:30]) & 0x3fff), true
	case "VP8L":
		bits := binary.LittleEndian.Uint32(data[21:25])
		return int(bits&0x3fff) + 1, int(bits>>14&0x3fff) + 1, true
	case "VP8X":
		width := int(data[24]) | int(data[25])<<8 | int(data[26])<<16
		height := int(data[27]) | int(data[28])<<8 | int(data[29])<<16
		return width + 1, height + 1, true
	}
	return 0, 0, false
}

type AssetKind string

const (
	AssetImage AssetKind = "image"
	AssetLogo  AssetKind = "logo"
)

type Asset struct {
	ID             int64
	AccountID      int64
	PresentationID *int64
	Kind           AssetKind
	Name           string
	MediaType      string
	Width          int
	Height         int
	ByteSize       int64
	SHA256         string
	Path           string
	CreatedAt      time.Time
}
