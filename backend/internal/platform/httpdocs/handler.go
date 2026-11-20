// Package httpdocs menyajikan Swagger UI dan spesifikasi OpenAPI yang di-embed.
package httpdocs

import (
	"bytes"
	"embed"
	"io"
	"io/fs"
	"mime"
	"net/http"
	"path"
	"strings"

	"notifwa/docs/openapi"
)

//go:embed assets
var assetsFS embed.FS

type handler struct {
	assets fs.FS
	spec   fs.FS
}

// New membuat handler same-origin untuk /swagger/. Spec dilayani dari
// embedded docs/openapi, bukan salinan terpisah di frontend.
func New() http.Handler {
	assets, err := fs.Sub(assetsFS, "assets")
	if err != nil {
		panic("httpdocs: assets tidak valid: " + err.Error())
	}
	return &handler{assets: assets, spec: openapi.Files}
}

func (h *handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("X-Frame-Options", "DENY")
	w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")

	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if r.URL.Path == "/swagger" {
		http.Redirect(w, r, "/swagger/", http.StatusMovedPermanently)
		return
	}

	switch {
	case strings.HasPrefix(r.URL.Path, "/swagger/openapi/"):
		h.serveFile(w, r, h.spec, strings.TrimPrefix(r.URL.Path, "/swagger/openapi/"), true)
	case strings.HasPrefix(r.URL.Path, "/swagger/"):
		h.serveFile(w, r, h.assets, strings.TrimPrefix(r.URL.Path, "/swagger/"), false)
	default:
		http.NotFound(w, r)
	}
}

func (h *handler) serveFile(w http.ResponseWriter, r *http.Request, fsys fs.FS, name string, noStore bool) {
	name = path.Clean("/" + name)
	name = strings.TrimPrefix(name, "/")
	if name == "" || name == "." {
		name = "index.html"
	}
	if name == ".." || strings.HasPrefix(name, "../") || strings.Contains(name, "/../") {
		http.NotFound(w, r)
		return
	}

	file, err := fsys.Open(name)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer file.Close()

	info, err := file.Stat()
	if err != nil || info.IsDir() {
		http.NotFound(w, r)
		return
	}
	body, err := io.ReadAll(file)
	if err != nil {
		http.Error(w, "gagal membaca file", http.StatusInternalServerError)
		return
	}

	contentType := mime.TypeByExtension(path.Ext(name))
	switch {
	case strings.HasSuffix(name, ".yaml"), strings.HasSuffix(name, ".yml"):
		w.Header().Set("Content-Type", "application/yaml; charset=utf-8")
	case strings.HasSuffix(name, ".js"):
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
	case strings.HasSuffix(name, ".css"):
		w.Header().Set("Content-Type", "text/css; charset=utf-8")
	case contentType != "":
		w.Header().Set("Content-Type", contentType)
	}
	if noStore {
		w.Header().Set("Cache-Control", "no-store")
	} else {
		w.Header().Set("Cache-Control", "public, max-age=3600")
	}
	http.ServeContent(w, r, info.Name(), info.ModTime(), bytes.NewReader(body))
}
