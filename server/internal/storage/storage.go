package storage

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"

	"sutraapp/server/internal/ids"
)

type StoredFile struct {
	Key         string
	URL         string
	ContentType string
	Size        int64
}

type Storage interface {
	Save(ctx context.Context, key string, r io.Reader, contentType string, size int64) (StoredFile, error)
	Delete(ctx context.Context, key string) error
	PublicURL(key string) string
}

var (
	ErrInvalidKey = errors.New("storage: khóa tệp không hợp lệ")
	ErrEmptyBody  = errors.New("storage: nội dung tệp rỗng")
)

var keySegmentPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)

// ValidateKey kiểm tra key tương đối dạng dấu /, chặn path traversal/tuyệt đối/ký tự lạ.
func ValidateKey(key string) error {
	if key == "" || len(key) > 512 {
		return ErrInvalidKey
	}
	if strings.ContainsAny(key, "\\\x00") || strings.HasPrefix(key, "/") || strings.HasSuffix(key, "/") {
		return ErrInvalidKey
	}
	if path.Clean(key) != key {
		return ErrInvalidKey
	}
	for _, seg := range strings.Split(key, "/") {
		if seg == "" || seg == "." || seg == ".." || !keySegmentPattern.MatchString(seg) {
			return ErrInvalidKey
		}
	}
	return nil
}

// LocalStorage lưu tệp trên đĩa dưới root, phục vụ qua /media/<key>.
type LocalStorage struct {
	root string
}

func NewLocalStorage(rootDir string) (*LocalStorage, error) {
	if strings.TrimSpace(rootDir) == "" {
		return nil, fmt.Errorf("storage: thư mục upload rỗng")
	}
	abs, err := filepath.Abs(rootDir)
	if err != nil {
		return nil, fmt.Errorf("storage: không xác định được thư mục upload: %w", err)
	}
	if err := os.MkdirAll(abs, 0o755); err != nil {
		return nil, fmt.Errorf("storage: không tạo được thư mục upload: %w", err)
	}
	return &LocalStorage{root: abs}, nil
}

func (l *LocalStorage) Root() string { return l.root }

func (l *LocalStorage) PublicURL(key string) string {
	return "/media/" + key
}

func (l *LocalStorage) Save(ctx context.Context, key string, r io.Reader, contentType string, size int64) (StoredFile, error) {
	if r == nil {
		return StoredFile{}, ErrEmptyBody
	}
	if err := ctx.Err(); err != nil {
		return StoredFile{}, err
	}
	if key == "" {
		generated, err := ids.NewULID()
		if err != nil {
			return StoredFile{}, fmt.Errorf("storage: sinh key: %w", err)
		}
		key = generated
	}
	if err := ValidateKey(key); err != nil {
		return StoredFile{}, err
	}
	if contentType == "" {
		contentType = "application/octet-stream"
	}

	clean := path.Clean(key)
	target := filepath.Join(l.root, filepath.FromSlash(clean))
	rel, err := filepath.Rel(l.root, target)
	if err != nil || rel == "." || strings.HasPrefix(rel, "..") {
		return StoredFile{}, ErrInvalidKey
	}
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return StoredFile{}, fmt.Errorf("storage: tạo thư mục: %w", err)
	}

	tmp, err := os.CreateTemp(filepath.Dir(target), ".upload-*")
	if err != nil {
		return StoredFile{}, fmt.Errorf("storage: tạo tệp tạm: %w", err)
	}
	tmpName := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpName)
		}
	}()

	n, copyErr := io.Copy(tmp, r)
	if copyErr == nil {
		copyErr = ctx.Err()
	}
	if closeErr := tmp.Close(); copyErr == nil {
		copyErr = closeErr
	}
	if copyErr != nil {
		return StoredFile{}, fmt.Errorf("storage: ghi tệp: %w", copyErr)
	}
	if n == 0 {
		return StoredFile{}, ErrEmptyBody
	}
	if err := os.Chmod(tmpName, 0o644); err != nil {
		return StoredFile{}, fmt.Errorf("storage: phân quyền tệp: %w", err)
	}
	if err := os.Rename(tmpName, target); err != nil {
		// Windows không ghi đè khi rename tới tệp đã tồn tại.
		if removeErr := os.Remove(target); removeErr == nil {
			err = os.Rename(tmpName, target)
		}
		if err != nil {
			return StoredFile{}, fmt.Errorf("storage: lưu tệp: %w", err)
		}
	}
	cleanup = false

	return StoredFile{
		Key:         clean,
		URL:         l.PublicURL(clean),
		ContentType: contentType,
		Size:        n,
	}, nil
}

func (l *LocalStorage) Delete(ctx context.Context, key string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := ValidateKey(key); err != nil {
		return err
	}
	target := filepath.Join(l.root, filepath.FromSlash(key))
	rel, err := filepath.Rel(l.root, target)
	if err != nil || rel == "." || strings.HasPrefix(rel, "..") {
		return ErrInvalidKey
	}
	if err := os.Remove(target); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("storage: xoá tệp: %w", err)
	}
	return nil
}

var _ Storage = (*LocalStorage)(nil)
