package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/kosamrv-ux/shortn/internal/shorten"
)

func newTestServer() http.Handler {
	svc := shorten.NewService(shorten.NewMemoryStore())
	return NewRouter(NewHandler(svc, "http://short.test"))
}

func TestCreateLink(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		wantStatus int
	}{
		{"valid url", `{"url":"https://example.com/very/long/path"}`, http.StatusCreated},
		{"invalid url", `{"url":"not-a-url"}`, http.StatusBadRequest},
		{"empty url", `{"url":""}`, http.StatusBadRequest},
		{"malformed json", `{`, http.StatusBadRequest},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := newTestServer()
			req := httptest.NewRequest(http.MethodPost, "/api/links", strings.NewReader(tt.body))
			rec := httptest.NewRecorder()
			srv.ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d (body: %s)", rec.Code, tt.wantStatus, rec.Body)
			}
		})
	}
}

func TestRedirectFlow(t *testing.T) {
	srv := newTestServer()

	// create
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(
		http.MethodPost, "/api/links", strings.NewReader(`{"url":"https://example.com"}`)))
	var created linkResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatalf("decode create response: %v", err)
	}

	// redirect
	rrec := httptest.NewRecorder()
	srv.ServeHTTP(rrec, httptest.NewRequest(http.MethodGet, "/"+created.Code, nil))
	if rrec.Code != http.StatusFound {
		t.Fatalf("redirect status = %d, want 302", rrec.Code)
	}
	if loc := rrec.Header().Get("Location"); loc != "https://example.com" {
		t.Fatalf("Location = %q", loc)
	}

	// stats should now show one visit
	srec := httptest.NewRecorder()
	srv.ServeHTTP(srec, httptest.NewRequest(http.MethodGet, "/api/links/"+created.Code, nil))
	var stats linkResponse
	_ = json.Unmarshal(srec.Body.Bytes(), &stats)
	if stats.Visits != 1 {
		t.Fatalf("visits = %d, want 1", stats.Visits)
	}
}

func TestRedirectUnknownCodeIs404(t *testing.T) {
	srv := newTestServer()
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/doesnotexist", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", rec.Code)
	}
}

func TestListAndDelete(t *testing.T) {
	srv := newTestServer()
	for _, u := range []string{"https://a.example", "https://b.example"} {
		rec := httptest.NewRecorder()
		body, _ := json.Marshal(createRequest{URL: u})
		srv.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/links", bytes.NewReader(body)))
	}

	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/links", nil))
	var listed struct {
		Links []linkResponse `json:"links"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &listed)
	if len(listed.Links) != 2 {
		t.Fatalf("listed %d links, want 2", len(listed.Links))
	}

	// delete one
	drec := httptest.NewRecorder()
	srv.ServeHTTP(drec, httptest.NewRequest(http.MethodDelete, "/api/links/"+listed.Links[0].Code, nil))
	if drec.Code != http.StatusNoContent {
		t.Fatalf("delete status = %d, want 204", drec.Code)
	}
}
