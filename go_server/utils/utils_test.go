package utils

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestWriteJSON(t *testing.T) {
	rec := httptest.NewRecorder()
	WriteJSON(rec, 200, map[string]string{"status": "ok"})

	if rec.Code != 200 {
		t.Fatalf("code = %d, want 200", rec.Code)
	}
	ct := rec.Header().Get("Content-Type")
	if !strings.HasPrefix(ct, "application/json") {
		t.Fatalf("content-type = %q", ct)
	}
	if strings.TrimSpace(rec.Body.String()) != `{"status":"ok"}` {
		t.Fatalf("body = %q", rec.Body.String())
	}
}

func TestDecodeJSON(t *testing.T) {
	req := httptest.NewRequest("POST", "/adduser", strings.NewReader(`{"name":"Alice"}`))
	var payload struct {
		Name string `json:"name"`
	}
	if err := DecodeJSON(req, &payload); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if payload.Name != "Alice" {
		t.Fatalf("name = %q, want Alice", payload.Name)
	}
}

func TestDecodeJSONInvalid(t *testing.T) {
	req := httptest.NewRequest("POST", "/adduser", strings.NewReader(`{bad`))
	var payload struct {
		Name string `json:"name"`
	}
	if err := DecodeJSON(req, &payload); err == nil {
		t.Fatal("expected error for invalid json")
	}
}
