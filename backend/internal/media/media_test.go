package media

import (
	"bytes"
	"errors"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func upload(t *testing.T, name, body string) *multipart.FileHeader {
	t.Helper()
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	fw, err := w.CreateFormFile("file", name)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := fw.Write([]byte(body)); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	r := multipart.NewReader(&buf, w.Boundary())
	form, err := r.ReadForm(1 << 20)
	if err != nil {
		t.Fatal(err)
	}
	return form.File["file"][0]
}

func TestSaveUploadStoresRelativePath(t *testing.T) {
	root := t.TempDir()
	t.Setenv("MEDIA_DIR", root)
	tenant := "11111111-1111-1111-1111-111111111111"

	rel, mimeType, name, err := SaveUpload(tenant, upload(t, "foto.jpg", "hello"))
	if err != nil {
		t.Fatal(err)
	}
	if filepath.IsAbs(rel) {
		t.Fatalf("expected relative path, got %q", rel)
	}
	if !strings.HasPrefix(rel, tenant+"/") {
		t.Fatalf("expected tenant prefix, got %q", rel)
	}
	if mimeType != "application/octet-stream" {
		t.Fatalf("unexpected mime %q", mimeType)
	}
	if name != "foto.jpg" {
		t.Fatalf("unexpected name %q", name)
	}
	if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(rel))); err != nil {
		t.Fatalf("file not written: %v", err)
	}

	f, info, err := Open(tenant, rel)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if info.Size() != int64(len("hello")) {
		t.Fatalf("unexpected size %d", info.Size())
	}
}

func TestOpenRejectsTraversalAndOtherTenant(t *testing.T) {
	root := t.TempDir()
	t.Setenv("MEDIA_DIR", root)
	tenant := "aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa"
	if err := os.MkdirAll(filepath.Join(root, tenant), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "secret.txt"), []byte("x"), 0o640); err != nil {
		t.Fatal(err)
	}

	cases := []string{"../secret.txt", "../../secret.txt", "bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb/file.txt"}
	for _, path := range cases {
		if _, _, err := Open(tenant, path); err == nil {
			t.Fatalf("expected rejection for %q", path)
		}
	}
}

func TestOpenMissingFile(t *testing.T) {
	t.Setenv("MEDIA_DIR", t.TempDir())
	tenant := "cccccccc-cccc-cccc-cccc-cccccccccccc"
	if _, _, err := Open(tenant, tenant+"/missing.bin"); err != ErrNotFound {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestSaveReaderSanitizesAndStores(t *testing.T) {
	root := t.TempDir()
	t.Setenv("MEDIA_DIR", root)
	tenant := "dddddddd-dddd-dddd-dddd-dddddddddddd"

	rel, name, size, err := SaveReader(tenant, "../evil name.txt", strings.NewReader("hello"))
	if err != nil {
		t.Fatal(err)
	}
	if name != "evil_name.txt" {
		t.Fatalf("unexpected name %q", name)
	}
	if size != int64(len("hello")) {
		t.Fatalf("unexpected size %d", size)
	}
	if filepath.IsAbs(rel) || !strings.HasPrefix(rel, tenant+"/") {
		t.Fatalf("unexpected relative path %q", rel)
	}
	if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(rel))); err != nil {
		t.Fatalf("file not written: %v", err)
	}
}

func TestSaveReaderRejectsTooLarge(t *testing.T) {
	t.Setenv("MEDIA_DIR", t.TempDir())
	tenant := "eeeeeeee-eeee-eeee-eeee-eeeeeeeeeeee"

	_, _, _, err := SaveReader(tenant, "big.bin", bytes.NewReader(make([]byte, MaxBytes+1)))
	if !errors.Is(err, ErrTooLarge) {
		t.Fatalf("expected ErrTooLarge, got %v", err)
	}
}

func TestAbs(t *testing.T) {
	root := t.TempDir()
	t.Setenv("MEDIA_DIR", root)
	if got := Abs("t/a.jpg"); got != filepath.Join(root, "t", "a.jpg") {
		t.Fatalf("unexpected relative abs: %q", got)
	}
	absolute := filepath.Join(root, "t", "a.jpg")
	if got := Abs(absolute); got != absolute {
		t.Fatalf("unexpected absolute abs: %q", got)
	}
}

func TestCanInline(t *testing.T) {
	if !CanInline("image/png") {
		t.Fatal("image/png should be inline")
	}
	if CanInline("image/svg+xml") {
		t.Fatal("svg must not be inline")
	}
	if CanInline("text/html") {
		t.Fatal("html must not be inline")
	}
}

func TestRemoveScopedToTenant(t *testing.T) {
	root := t.TempDir()
	t.Setenv("MEDIA_DIR", root)
	tenantA := "11111111-1111-1111-1111-111111111111"
	tenantB := "22222222-2222-2222-2222-222222222222"

	pathA, _, _, err := SaveReader(tenantA, "a.txt", bytes.NewReader([]byte("a")))
	if err != nil {
		t.Fatal(err)
	}
	pathB, _, _, err := SaveReader(tenantB, "b.txt", bytes.NewReader([]byte("b")))
	if err != nil {
		t.Fatal(err)
	}

	if err := Remove(tenantA, pathB); !errors.Is(err, ErrInvalidPath) {
		t.Fatalf("cross-tenant remove err=%v", err)
	}
	if _, err := os.Stat(Abs(pathB)); err != nil {
		t.Fatalf("tenant B file should remain: %v", err)
	}
	if err := Remove(tenantA, pathA); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(Abs(pathA)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("file should be removed, stat err=%v", err)
	}
	if err := Remove(tenantA, pathA); err != nil {
		t.Fatalf("removing missing file should be ignored: %v", err)
	}
}
