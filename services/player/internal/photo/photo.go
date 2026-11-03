package photo

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
)

// ErrNotFound is returned when a player has no stored photo.
var ErrNotFound = errors.New("photo not found")

// Store persists one normalized JPEG per player.
type Store interface {
	Save(ctx context.Context, playerID uuid.UUID, data []byte) (string, error)
	Open(ctx context.Context, name string) (io.ReadSeekCloser, error)
	Delete(ctx context.Context, name string) error
}

// LocalStore stores photos on a local filesystem directory. The directory is
// expected to be a Docker volume in Compose.
type LocalStore struct {
	dir string
}

// NewLocalStore creates a local photo store and ensures its directory exists.
func NewLocalStore(dir string) (*LocalStore, error) {
	if dir == "" {
		return nil, errors.New("profile photo directory is required")
	}
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return nil, fmt.Errorf("create profile photo directory: %w", err)
	}
	return &LocalStore{dir: dir}, nil
}

// Save writes the normalized JPEG atomically and returns the stored filename.
func (s *LocalStore) Save(ctx context.Context, playerID uuid.UUID, data []byte) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	name, err := newFilename(playerID)
	if err != nil {
		return "", err
	}
	target := filepath.Join(s.dir, name)

	tmp, err := os.CreateTemp(s.dir, ".upload-*")
	if err != nil {
		return "", fmt.Errorf("create temporary photo: %w", err)
	}
	tmpName := tmp.Name()

	cleanup := func() {
		_ = tmp.Close()
		_ = os.Remove(tmpName)
	}

	if err := tmp.Chmod(0o640); err != nil {
		cleanup()
		return "", fmt.Errorf("set photo permissions: %w", err)
	}
	if _, err := tmp.Write(data); err != nil {
		cleanup()
		return "", fmt.Errorf("write photo: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		cleanup()
		return "", fmt.Errorf("sync photo: %w", err)
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpName)
		return "", fmt.Errorf("close photo: %w", err)
	}
	if err := os.Rename(tmpName, target); err != nil {
		_ = os.Remove(tmpName)
		return "", fmt.Errorf("replace photo: %w", err)
	}

	return name, nil
}

// Open opens a stored photo for serving.
func (s *LocalStore) Open(ctx context.Context, name string) (io.ReadSeekCloser, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if !safeName(name) {
		return nil, ErrNotFound
	}

	file, err := os.Open(filepath.Join(s.dir, name))
	if errors.Is(err, os.ErrNotExist) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("open photo: %w", err)
	}
	return file, nil
}

// Delete removes a stored photo. A missing file is not an error.
func (s *LocalStore) Delete(ctx context.Context, name string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if !safeName(name) {
		return nil
	}

	err := os.Remove(filepath.Join(s.dir, name))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("delete photo: %w", err)
	}
	return nil
}

func newFilename(playerID uuid.UUID) (string, error) {
	suffix := make([]byte, 8)
	if _, err := rand.Read(suffix); err != nil {
		return "", fmt.Errorf("generate photo name: %w", err)
	}
	return playerID.String() + "-" + hex.EncodeToString(suffix) + ".jpg", nil
}

func safeName(name string) bool {
	return name != "" &&
		filepath.Base(name) == name &&
		strings.HasSuffix(name, ".jpg")
}
