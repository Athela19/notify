package messaging

import (
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const maxMediaBytes = 16 << 20

var ErrMediaStorage = errors.New("media storage unavailable")

func mediaRoot() string {
	if v := strings.TrimSpace(os.Getenv("MEDIA_DIR")); v != "" {
		return v
	}
	return filepath.Join("data", "media")
}

func SaveUpload(tenantID string, fh *multipart.FileHeader) (path, mime, name string, err error) {
	if fh == nil {
		return "", "", "", invalid("file", "File tidak ditemukan.")
	}
	if fh.Size > maxMediaBytes {
		return "", "", "", invalid("file", "Ukuran file maksimal 16 MB.")
	}
	name = filepath.Base(fh.Filename)
	mime = fh.Header.Get("Content-Type")
	if mime == "" {
		mime = "application/octet-stream"
	}

	dir := filepath.Join(mediaRoot(), tenantID)
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return "", "", "", fmt.Errorf("%w: %v", ErrMediaStorage, err)
	}
	path = filepath.Join(dir, fmt.Sprintf("%d_%s", time.Now().UnixNano(), sanitizeName(name)))

	src, err := fh.Open()
	if err != nil {
		return "", "", "", fmt.Errorf("%w: %v", ErrMediaStorage, err)
	}
	defer src.Close()

	dst, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o640)
	if err != nil {
		return "", "", "", fmt.Errorf("%w: %v", ErrMediaStorage, err)
	}
	defer dst.Close()

	if _, err := io.Copy(dst, io.LimitReader(src, maxMediaBytes+1)); err != nil {
		_ = os.Remove(path)
		return "", "", "", fmt.Errorf("%w: %v", ErrMediaStorage, err)
	}
	return path, mime, name, nil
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
	if name == "" {
		return "file"
	}
	return name
}
