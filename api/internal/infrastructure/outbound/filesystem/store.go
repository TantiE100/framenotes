package filesystem

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const (
	versionsDir   = "versions"
	framesDir     = "frames"
	sourceName    = "source"
	videoName     = "video.mp4"
	posterName    = "poster.jpg"
	audioName     = "audio.wav"
	frameExt      = ".jpg"
	tempPattern   = ".partial-*"
	directoryMode = 0o750
	fileMode      = 0o640
)

var ErrOutsideRoot = errors.New("path is outside the media root")

type Store struct {
	root string
}

func NewStore(root string) *Store {
	return &Store{root: filepath.Clean(root)}
}

func (s *Store) versionDir(versionID int64) string {
	return filepath.Join(s.root, versionsDir, strconv.FormatInt(versionID, 10))
}

func (s *Store) SourcePath(versionID int64) string {
	return filepath.Join(s.versionDir(versionID), sourceName)
}

func (s *Store) VideoPath(versionID int64) string {
	return filepath.Join(s.versionDir(versionID), videoName)
}

func (s *Store) PosterPath(versionID int64) string {
	return filepath.Join(s.versionDir(versionID), posterName)
}

func (s *Store) AudioPath(versionID int64) string {
	return filepath.Join(s.versionDir(versionID), audioName)
}

func (s *Store) FramePath(versionID int64, atMs int64) string {
	return filepath.Join(s.versionDir(versionID), framesDir, strconv.FormatInt(atMs, 10)+frameExt)
}

func (s *Store) SaveSource(ctx context.Context, versionID int64, source io.Reader) error {
	target := s.SourcePath(versionID)
	if err := os.MkdirAll(filepath.Dir(target), directoryMode); err != nil {
		return fmt.Errorf("create version directory: %w", err)
	}
	temp, err := os.CreateTemp(filepath.Dir(target), tempPattern)
	if err != nil {
		return fmt.Errorf("create temporary source: %w", err)
	}
	committed := false
	defer func() {
		if !committed {
			_ = temp.Close()
			_ = os.Remove(temp.Name())
		}
	}()
	if _, err := io.Copy(temp, contextReader{ctx: ctx, reader: source}); err != nil {
		return fmt.Errorf("write source: %w", err)
	}
	if err := temp.Chmod(fileMode); err != nil {
		return fmt.Errorf("set source permissions: %w", err)
	}
	if err := temp.Sync(); err != nil {
		return fmt.Errorf("sync source: %w", err)
	}
	if err := temp.Close(); err != nil {
		return fmt.Errorf("close source: %w", err)
	}
	if err := os.Rename(temp.Name(), target); err != nil {
		return fmt.Errorf("commit source: %w", err)
	}
	committed = true
	return nil
}

func (s *Store) Read(ctx context.Context, path string) ([]byte, error) {
	if err := s.check(ctx, path); err != nil {
		return nil, err
	}
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read file: %w", err)
	}
	return content, nil
}

func (s *Store) Exists(ctx context.Context, path string) (bool, error) {
	if err := s.check(ctx, path); err != nil {
		return false, err
	}
	info, err := os.Stat(path)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("stat file: %w", err)
	}
	return info.Mode().IsRegular(), nil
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

func (s *Store) DeleteVersion(ctx context.Context, versionID int64) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := os.RemoveAll(s.versionDir(versionID)); err != nil {
		return fmt.Errorf("delete version directory: %w", err)
	}
	return nil
}

func (s *Store) check(ctx context.Context, path string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	relative, err := filepath.Rel(s.root, filepath.Clean(path))
	if err != nil || relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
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
