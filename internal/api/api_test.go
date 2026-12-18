package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/lokielse/gostanbul-example/internal/store"
)

func do(t *testing.T, h http.Handler, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(method, path, strings.NewReader(body)))
	return rec
}

func TestCreateAndGet(t *testing.T) {
	h := New(store.New())
	rec := do(t, h, "POST", "/bookmarks", `{"url":"https://go.dev","title":"Go","tags":["Go"]}`)
	if rec.Code != http.StatusCreated || rec.Header().Get("Location") != "/bookmarks/1" {
		t.Fatalf("create: %d %s", rec.Code, rec.Body)
	}
	rec = do(t, h, "GET", "/bookmarks/1", "")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"tags":["go"]`) {
		t.Fatalf("get: %d %s", rec.Code, rec.Body)
	}
}

func TestCreateRejectsBadURL(t *testing.T) {
	rec := do(t, New(store.New()), "POST", "/bookmarks", `{"url":"ftp://x","title":"x"}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("got %d", rec.Code)
	}
}

func TestHealth(t *testing.T) {
	if rec := do(t, New(store.New()), "GET", "/healthz", ""); rec.Code != http.StatusOK {
		t.Fatalf("got %d", rec.Code)
	}
}
