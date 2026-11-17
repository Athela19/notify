package media

import (
	"errors"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const MaxBytes = 16 << 20

var (
	ErrStorage     = errors.New("media storage unavailable")
	ErrTooLarge    = errors.New("media too large")
	ErrInvalidPath = errors.New("invalid media path")
	ErrNotFound    = errors.New("media not found")
)

func Root() string {
	if v := strings.TrimSpace(os.Getenv("MEDIA_DIR")); v != "" {
		return filepath.Clean(v)
	}
	return filepath.Join("data", "media")
}

// Abs resolves a stored path. Relative paths are resolved against MEDIA_DIR;
// absolute paths are kept for messages created before paths became relative.
func Abs(path string) string {
	path = strings.TrimSpace(path)
	if path == "" {
		return ""
	}
	if filepath.IsAbs(path) {
		return filepath.Clean(path)
	}
	return filepath.Join(Root(), filepath.FromSlash(path))
}

func SaveUpload(tenantID string, fh *multipart.FileHeader) (rel, mimeType, name string, err error) {
	if fh == nil {
		return "", "", "", ErrNotFound
	}
	if fh.Size > MaxBytes {
		return "", "", "", ErrTooLarge
	}
	name = sanitizeName(filepath.Base(fh.Filename))
	mimeType = strings.TrimSpace(fh.Header.Get("Content-Type"))
	if mimeType == "" {
		mimeType = "application/octet-stream"
	}

	dir := filepath.Join(Root(), tenantID)
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return "", "", "", fmt.Errorf("%w: %v", ErrStorage, err)
	}
	filename := fmt.Sprintf("%d_%s", time.Now().UnixNano(), name)
	full := filepath.Join(dir, filename)

	src, err := fh.Open()
	if err != nil {
		return "", "", "", fmt.Errorf("%w: %v", ErrStorage, err)
	}
	defer src.Close()

	dst, err := os.OpenFile(full, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o640)
	if err != nil {
		return "", "", "", fmt.Errorf("%w: %v", ErrStorage, err)
	}
	defer dst.Close()

	n, err := io.Copy(dst, io.LimitReader(src, MaxBytes+1))
	if err != nil {
		_ = os.Remove(full)
		return "", "", "", fmt.Errorf("%w: %v", ErrStorage, err)
	}
	if n > MaxBytes {
		_ = os.Remove(full)
		return "", "", "", ErrTooLarge
	}
	return filepath.ToSlash(filepath.Join(tenantID, filename)), mimeType, name, nil
}

// SaveReader stores r as filename inside the tenant directory. The filename is
// sanitized and used as-is so the caller controls uniqueness. It returns the
// relative path, stored filename, and bytes written.
func SaveReader(tenantID, filename string, r io.Reader) (rel, name string, size int64, err error) {
	if strings.TrimSpace(tenantID) == "" {
		return "", "", 0, ErrInvalidPath
	}
	name = sanitizeName(filepath.Base(filename))
	dir := filepath.Join(Root(), tenantID)
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return "", "", 0, fmt.Errorf("%w: %v", ErrStorage, err)
	}
	full := filepath.Join(dir, name)
	dst, err := os.OpenFile(full, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o640)
	if err != nil {
		return "", "", 0, fmt.Errorf("%w: %v", ErrStorage, err)
	}
	n, copyErr := io.Copy(dst, io.LimitReader(r, MaxBytes+1))
	closeErr := dst.Close()
	if copyErr != nil {
		_ = os.Remove(full)
		return "", "", 0, fmt.Errorf("%w: %v", ErrStorage, copyErr)
	}
	if closeErr != nil {
		_ = os.Remove(full)
		return "", "", 0, fmt.Errorf("%w: %v", ErrStorage, closeErr)
	}
	if n > MaxBytes {
		_ = os.Remove(full)
		return "", "", 0, ErrTooLarge
	}
	return filepath.ToSlash(filepath.Join(tenantID, name)), name, n, nil
}

func Open(tenantID, path string) (*os.File, os.FileInfo, error) {
	if tenantID == "" || strings.TrimSpace(path) == "" {
		return nil, nil, ErrInvalidPath
	}
	base, err := filepath.Abs(filepath.Join(Root(), tenantID))
	if err != nil {
		return nil, nil, fmt.Errorf("%w: %v", ErrStorage, err)
	}
	target := Abs(path)
	if !within(base, target) {
		return nil, nil, ErrInvalidPath
	}
	f, err := os.Open(target)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil, ErrNotFound
	}
	if err != nil {
		return nil, nil, fmt.Errorf("%w: %v", ErrStorage, err)
	}
	if real, err := filepath.EvalSymlinks(target); err == nil {
		realBase, baseErr := filepath.EvalSymlinks(base)
		if baseErr == nil && !within(realBase, real) {
			_ = f.Close()
			return nil, nil, ErrInvalidPath
		}
	}
	info, err := f.Stat()
	if err != nil {
		_ = f.Close()
		return nil, nil, fmt.Errorf("%w: %v", ErrStorage, err)
	}
	if info.IsDir() {
		_ = f.Close()
		return nil, nil, ErrInvalidPath
	}
	return f, info, nil
}

// Remove deletes a stored media file but only inside the tenant directory.
// Missing files are treated as already removed.
func Remove(tenantID, path string) error {
	if tenantID == "" || strings.TrimSpace(path) == "" {
		return ErrInvalidPath
	}
	base, err := filepath.Abs(filepath.Join(Root(), tenantID))
	if err != nil {
		return fmt.Errorf("%w: %v", ErrStorage, err)
	}
	target := Abs(path)
	if !within(base, target) {
		return ErrInvalidPath
	}
	if err := os.Remove(target); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("%w: %v", ErrStorage, err)
	}
	return nil
}

func CanInline(mimeType string) bool {
	switch strings.ToLower(strings.TrimSpace(strings.Split(mimeType, ";")[0])) {
	case "image/jpeg", "image/png", "image/webp", "image/gif",
		"audio/mpeg", "audio/ogg", "audio/mp4", "audio/wav", "audio/amr",
		"video/mp4", "video/webm",
		"application/pdf":
		return true
	default:
		return false
	}
}

func within(base, target string) bool {
	rel, err := filepath.Rel(base, target)
	if err != nil || rel == "." {
		return false
	}
	if filepath.IsAbs(rel) {
		return false
	}
	return rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

func sanitizeName(name string) string {
	name = strings.ReplaceAll(name, "..", "_")
	name = strings.Map(func(r rune) rune {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '.', r == '-', r == '_':
			return r
		default:
			return '_'
		}
	}, name)
	name = strings.Trim(name, "._")
	if name == "" {
		return "file"
	}
	if runes := []rune(name); len(runes) > 100 {
		name = string(runes[len(runes)-100:])
	}
	return name
}

// FormatDisposition builds a safe Content-Disposition value.
func FormatDisposition(inline bool, name string) string {
	kind := "attachment"
	if inline {
		kind = "inline"
	}
	if name == "" {
		return kind
	}
	if v := mime.FormatMediaType(kind, map[string]string{"filename": name}); v != "" {
		return v
	}
	return kind
}
