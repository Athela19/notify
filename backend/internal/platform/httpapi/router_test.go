package httpapi

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSwaggerMountedOnlyWhenDocsProvided(t *testing.T) {
	t.Parallel()

	log := slog.New(slog.NewTextHandler(io.Discard, nil))

	withoutDocs := New(Deps{Log: log})
	rec := httptest.NewRecorder()
	withoutDocs.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/swagger/", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("tanpa Docs status=%d want=%d", rec.Code, http.StatusNotFound)
	}

	withDocs := New(Deps{Log: log, Docs: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("docs"))
	})})
	rec = httptest.NewRecorder()
	withDocs.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/swagger/", nil))
	if rec.Code != http.StatusOK || rec.Body.String() != "docs" {
		t.Fatalf("dengan Docs status=%d body=%q", rec.Code, rec.Body.String())
	}
}
