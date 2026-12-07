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
	meetingsDir   = "meetings"
	scenesDir     = "scenes"
	clipsDir      = "clips"
	sourceName    = "source"
	mediaName     = "media.mp4"
	posterName    = "poster.jpg"
	audioName     = "audio.wav"
	partialSuffix = ".partial"
	directoryMode = 0o750
	fileMode      = 0o640
	tokenBytes    = 12
)

var ErrOutsideRoot = errors.New("path is outside the media root")

type Store struct {
	root string
}

func NewStore(root string) *Store {
	return &Store{root: filepath.Clean(root)}
}

func (s *Store) meetingDir(meetingID int64) string {
	return filepath.Join(s.root, meetingsDir, strconv.FormatInt(meetingID, 10))
}

func (s *Store) MediaPath(meetingID int64) string {
	return filepath.Join(s.meetingDir(meetingID), mediaName)
}

func (s *Store) PosterPath(meetingID int64) string {
	return filepath.Join(s.meetingDir(meetingID), posterName)
}

func (s *Store) AudioPath(meetingID int64) string {
	return filepath.Join(s.meetingDir(meetingID), audioName)
}

func (s *Store) ScenePath(meetingID, sceneID int64) string {
	return filepath.Join(s.meetingDir(meetingID), scenesDir, strconv.FormatInt(sceneID, 10)+".jpg")
}

func (s *Store) SceneThumbnailPath(meetingID, sceneID int64) string {
	return filepath.Join(s.meetingDir(meetingID), scenesDir, strconv.FormatInt(sceneID, 10)+"-thumb.jpg")
}

func (s *Store) ClipPath(meetingID, clipID int64) string {
	return filepath.Join(s.meetingDir(meetingID), clipsDir, strconv.FormatInt(clipID, 10)+".mp4")
}

func (s *Store) SaveUpload(ctx context.Context, source io.Reader) (string, error) {
	directory := filepath.Join(s.root, uploadsDir)
	if err := os.MkdirAll(directory, directoryMode); err != nil {
		return "", fmt.Errorf("create uploads directory: %w", err)
	}
	token := make([]byte, tokenBytes)
	if _, err := rand.Read(token); err != nil {
		return "", fmt.Errorf("generate upload name: %w", err)
	}
	target := filepath.Join(directory, hex.EncodeToString(token)+partialSuffix)
	file, err := os.OpenFile(target, os.O_WRONLY|os.O_CREATE|os.O_EXCL, fileMode)
	if err != nil {
		return "", fmt.Errorf("create upload: %w", err)
	}
	if _, err := io.Copy(file, contextReader{ctx: ctx, reader: source}); err != nil {
		_ = file.Close()
		_ = os.Remove(target)
		return "", fmt.Errorf("write upload: %w", err)
	}
	if err := file.Sync(); err != nil {
		_ = file.Close()
		_ = os.Remove(target)
		return "", fmt.Errorf("sync upload: %w", err)
	}
	if err := file.Close(); err != nil {
		_ = os.Remove(target)
		return "", fmt.Errorf("close upload: %w", err)
	}
	return target, nil
}

func (s *Store) AdoptUpload(ctx context.Context, uploadPath string, meetingID int64, extension string) error {
	if err := s.check(ctx, uploadPath); err != nil {
		return err
	}
	target := filepath.Join(s.meetingDir(meetingID), sourceName+"."+extension)
	if err := os.MkdirAll(filepath.Dir(target), directoryMode); err != nil {
		return fmt.Errorf("create meeting directory: %w", err)
	}
	if err := os.Rename(uploadPath, target); err != nil {
		return fmt.Errorf("adopt upload: %w", err)
	}
	return nil
}

func (s *Store) DiscardUpload(ctx context.Context, uploadPath string) error {
	return s.Remove(ctx, uploadPath)
}

func (s *Store) CleanUploads(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := os.RemoveAll(filepath.Join(s.root, uploadsDir)); err != nil {
		return fmt.Errorf("clean uploads: %w", err)
	}
	return nil
}

func (s *Store) SourcePath(ctx context.Context, meetingID int64) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	matches, err := filepath.Glob(filepath.Join(s.meetingDir(meetingID), sourceName+".*"))
	if err != nil {
		return "", fmt.Errorf("find source: %w", err)
	}
	if len(matches) == 0 {
		return "", domain.ErrMediaMissing
	}
	return matches[0], nil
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

func (s *Store) RemoveScenes(ctx context.Context, meetingID int64) error {
	return s.removeAll(ctx, filepath.Join(s.meetingDir(meetingID), scenesDir))
}

func (s *Store) DeleteMeeting(ctx context.Context, meetingID int64) error {
	return s.removeAll(ctx, s.meetingDir(meetingID))
}

func (s *Store) DeleteClip(ctx context.Context, meetingID, clipID int64) error {
	return s.Remove(ctx, s.ClipPath(meetingID, clipID))
}

func (s *Store) removeAll(ctx context.Context, path string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := os.RemoveAll(path); err != nil {
		return fmt.Errorf("remove directory: %w", err)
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
