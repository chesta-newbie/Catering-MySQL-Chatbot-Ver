package middleware

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAPINotFoundReturnsJSON404(t *testing.T) {
	rec := httptest.NewRecorder()
	APINotFound(rec, httptest.NewRequest(http.MethodGet, "/api/v1/tidak-ada", nil))

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404; body = %s", rec.Code, rec.Body.String())
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json; charset=utf-8" {
		t.Fatalf("Content-Type = %q", ct)
	}
	if loc := rec.Header().Get("Location"); loc != "" {
		t.Fatalf("tidak boleh redirect, Location = %q", loc)
	}

	var got map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got["error"] != "data tidak ditemukan" {
		t.Fatalf("error = %q", got["error"])
	}
}
