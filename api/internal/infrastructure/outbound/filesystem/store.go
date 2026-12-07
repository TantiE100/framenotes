package filesystem

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"framenotes/api/internal/domain"
)

const (
	uploadsDir    = "uploads"
	partialSuffix = ".partial"
	directoryMode = 0o750
	fileMode      = 0o640
	tokenBytes    = 12
)

var ErrOutsideRoot = errors.New("path is outside the files root")

type Store struct {
	root string
}

func NewStore(root string) *Store {
	return &Store{root: filepath.Clean(root)}
}

func (s *Store) check(ctx context.Context, path string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	clean := filepath.Clean(path)
	if clean != s.root && !strings.HasPrefix(clean, s.root+string(filepath.Separator)) {
		return ErrOutsideRoot
	}
	return nil
}

type contextReader struct {
	ctx    context.Context
	reader io.Reader
}

func (r contextReader) Read(buffer []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	return r.reader.Read(buffer)
}

func (s *Store) SaveUpload(ctx context.Context, source io.Reader, limit int64) (string, int64, error) {
	directory := filepath.Join(s.root, uploadsDir)
	if err := os.MkdirAll(directory, directoryMode); err != nil {
		return "", 0, fmt.Errorf("create uploads directory: %w", err)
	}
	token := make([]byte, tokenBytes)
	if _, err := rand.Read(token); err != nil {
		return "", 0, fmt.Errorf("generate upload name: %w", err)
	}
	target := filepath.Join(directory, hex.EncodeToString(token))
	partial := target + partialSuffix
	file, err := os.OpenFile(partial, os.O_WRONLY|os.O_CREATE|os.O_EXCL, fileMode)
	if err != nil {
		return "", 0, fmt.Errorf("create upload: %w", err)
	}
	written, err := io.Copy(file, io.LimitReader(contextReader{ctx: ctx, reader: source}, limit+1))
	if err == nil && written > limit {
		err = domain.ErrFileTooLarge
	}
	if err == nil {
		err = file.Sync()
	}
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		_ = os.Remove(partial)
		if errors.Is(err, domain.ErrFileTooLarge) {
			return "", 0, err
		}
		return "", 0, fmt.Errorf("write upload: %w", err)
	}
	if err := os.Rename(partial, target); err != nil {
		_ = os.Remove(partial)
		return "", 0, fmt.Errorf("publish upload: %w", err)
	}
	return target, written, nil
}

func (s *Store) target(category string, id int64, extension string) string {
	name := strconv.FormatInt(id, 10)
	if extension != "" {
		name += "." + strings.TrimPrefix(extension, ".")
	}
	return filepath.Join(s.root, category, name)
}

func (s *Store) Adopt(ctx context.Context, uploadPath, category string, id int64, extension string) (string, error) {
	if err := s.check(ctx, uploadPath); err != nil {
		return "", err
	}
	target := s.target(category, id, extension)
	if err := os.MkdirAll(filepath.Dir(target), directoryMode); err != nil {
		return "", fmt.Errorf("create %s directory: %w", category, err)
	}
	if err := os.Rename(uploadPath, target); err != nil {
		return "", fmt.Errorf("adopt upload: %w", err)
	}
	return target, nil
}

func (s *Store) Write(ctx context.Context, category string, id int64, extension string, data []byte) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	target := s.target(category, id, extension)
	if err := os.MkdirAll(filepath.Dir(target), directoryMode); err != nil {
		return "", fmt.Errorf("create %s directory: %w", category, err)
	}
	partial := target + partialSuffix
	if err := os.WriteFile(partial, data, fileMode); err != nil {
		return "", fmt.Errorf("write %s: %w", category, err)
	}
	if err := os.Rename(partial, target); err != nil {
		_ = os.Remove(partial)
		return "", fmt.Errorf("publish %s: %w", category, err)
	}
	return target, nil
}

func (s *Store) Read(ctx context.Context, path string) ([]byte, error) {
	if err := s.check(ctx, path); err != nil {
		return nil, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read file: %w", err)
	}
	return data, nil
}

func (s *Store) Head(ctx context.Context, path string, size int) ([]byte, error) {
	if err := s.check(ctx, path); err != nil {
		return nil, err
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open file: %w", err)
	}
	defer file.Close()
	buffer := make([]byte, size)
	count, err := io.ReadFull(file, buffer)
	if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) && !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("read file head: %w", err)
	}
	return buffer[:count], nil
}

func (s *Store) Copy(ctx context.Context, path, category string, id int64, extension string) (string, error) {
	data, err := s.Read(ctx, path)
	if err != nil {
		return "", err
	}
	return s.Write(ctx, category, id, extension, data)
}

func (s *Store) Remove(ctx context.Context, path string) error {
	if err := s.check(ctx, path); err != nil {
		return err
	}
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("remove file: %w", err)
	}
	return nil
}
