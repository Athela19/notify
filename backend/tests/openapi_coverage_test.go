package tests

import (
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"testing"
)

// TestOpenAPICoversActualRoutes memastikan spec OpenAPI tidak pernah
// mendokumentasikan route fiktif dan tidak tertinggal saat route baru
// didaftarkan. /internal/metrics sengaja bukan API publik.
func TestOpenAPICoversActualRoutes(t *testing.T) {
	t.Parallel()

	root := repoRoot(t)
	routes := actualRoutes(t, filepath.Join(root, "internal"))
	docs := documentedOperations(t, filepath.Join(root, "docs", "openapi"))

	delete(routes, "GET /internal/metrics")
	if _, ok := docs["GET /internal/metrics"]; ok {
		t.Fatalf("/internal/metrics tidak boleh didokumentasikan sebagai API publik")
	}

	var missing, extra []string
	for key := range routes {
		if _, ok := docs[key]; !ok {
			missing = append(missing, key)
		}
	}
	for key := range docs {
		if _, ok := routes[key]; !ok {
			extra = append(extra, key)
		}
	}
	sort.Strings(missing)
	sort.Strings(extra)

	if len(missing) > 0 {
		t.Errorf("route aktual belum ada di OpenAPI:\n  %s", strings.Join(missing, "\n  "))
	}
	if len(extra) > 0 {
		t.Errorf("OpenAPI memuat route yang tidak terdaftar di kode:\n  %s", strings.Join(extra, "\n  "))
	}
}

var routePattern = regexp.MustCompile(`mux\.Handle(?:Func)?\("(GET|POST|PUT|PATCH|DELETE|HEAD|OPTIONS) ([^"]+)"`)

func actualRoutes(t *testing.T, internalDir string) map[string]struct{} {
	t.Helper()

	out := map[string]struct{}{}
	err := filepath.WalkDir(internalDir, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			return nil
		}
		name := entry.Name()
		if name != "routes.go" && path != filepath.Join(internalDir, "platform", "httpapi", "router.go") {
			return nil
		}
		body, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		for _, match := range routePattern.FindAllStringSubmatch(string(body), -1) {
			out[match[1]+" "+match[2]] = struct{}{}
		}
		// WebSocket realtime dipasang tanpa method pada ServeMux; handshake-nya GET.
		if strings.Contains(string(body), `mux.Handle("/api/v1/realtime/ws"`) {
			out["GET /api/v1/realtime/ws"] = struct{}{}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("gagal membaca route: %v", err)
	}
	return out
}

var (
	openapiPathPattern = regexp.MustCompile(`^  (/[^:]+):$`)
	openapiRefPattern  = regexp.MustCompile(`^\s+\$ref: '\./paths/[^'#]+#/([A-Za-z0-9_]+)'`)
	pathItemPattern    = regexp.MustCompile(`^([A-Za-z][A-Za-z0-9_]*):$`)
	methodPattern      = regexp.MustCompile(`^  (get|post|put|patch|delete|head|options):$`)
)

func documentedOperations(t *testing.T, specDir string) map[string]struct{} {
	t.Helper()

	body, err := os.ReadFile(filepath.Join(specDir, "openapi.yaml"))
	if err != nil {
		t.Fatalf("baca openapi.yaml: %v", err)
	}

	items := map[string][]string{}
	lines := strings.Split(strings.ReplaceAll(string(body), "\r\n", "\n"), "\n")
	inPaths := false
	for i := 0; i < len(lines); i++ {
		line := lines[i]
		if strings.TrimSpace(line) == "paths:" && !strings.HasPrefix(line, " ") {
			inPaths = true
			continue
		}
		if inPaths && strings.TrimSpace(line) == "components:" {
			break
		}
		if !inPaths {
			continue
		}
		m := openapiPathPattern.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		if i+1 >= len(lines) {
			t.Fatalf("path %s tidak punya $ref", m[1])
		}
		ref := openapiRefPattern.FindStringSubmatch(lines[i+1])
		if ref == nil {
			t.Fatalf("path %s tidak memakai $ref paths/*.yaml: %q", m[1], lines[i+1])
		}
		items[m[1]] = append(items[m[1]], ref[1])
	}

	methodsByItem := map[string][]string{}
	pathFiles, err := filepath.Glob(filepath.Join(specDir, "paths", "*.yaml"))
	if err != nil {
		t.Fatalf("glob paths: %v", err)
	}
	if len(pathFiles) == 0 {
		t.Fatalf("tidak ada file paths/*.yaml")
	}
	for _, file := range pathFiles {
		content, err := os.ReadFile(file)
		if err != nil {
			t.Fatalf("baca %s: %v", file, err)
		}
		var current string
		for _, line := range strings.Split(strings.ReplaceAll(string(content), "\r\n", "\n"), "\n") {
			if m := pathItemPattern.FindStringSubmatch(line); m != nil {
				current = m[1]
				if _, ok := methodsByItem[current]; !ok {
					methodsByItem[current] = nil
				}
				continue
			}
			if current == "" {
				continue
			}
			if m := methodPattern.FindStringSubmatch(line); m != nil {
				methodsByItem[current] = append(methodsByItem[current], strings.ToUpper(m[1]))
			}
		}
	}

	out := map[string]struct{}{}
	for path, refs := range items {
		for _, item := range refs {
			methods, ok := methodsByItem[item]
			if !ok {
				t.Fatalf("%s -> %s tidak ditemukan di paths/*.yaml", path, item)
			}
			if len(methods) == 0 {
				t.Fatalf("%s -> %s tidak punya method", path, item)
			}
			for _, method := range methods {
				out[method+" "+path] = struct{}{}
			}
		}
	}
	return out
}

func repoRoot(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller gagal")
	}
	return filepath.Dir(filepath.Dir(file))
}
