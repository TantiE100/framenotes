package ports

import (
	"context"
	"io"
)

type FileStore interface {
	SaveUpload(ctx context.Context, source io.Reader, limit int64) (string, int64, error)
	Adopt(ctx context.Context, uploadPath, category string, id int64, extension string) (string, error)
	Write(ctx context.Context, category string, id int64, extension string, data []byte) (string, error)
	Read(ctx context.Context, path string) ([]byte, error)
	Head(ctx context.Context, path string, size int) ([]byte, error)
	Copy(ctx context.Context, path, category string, id int64, extension string) (string, error)
	Remove(ctx context.Context, path string) error
}
