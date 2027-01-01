package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type mockPaster struct {
	lastText  string
	lastEnter bool
	lastKey   string
}

func (m *mockPaster) PasteText(text string, enter bool) error {
	m.lastText = text
	m.lastEnter = enter
	return nil
}

func (m *mockPaster) PressKey(key string) error {
	m.lastKey = key
	return nil
}

func TestNormalizeNewlines(t *testing.T) {
	got := normalizeNewlines("a\nb\r\nc\rd")
	want := "a\r\nb\r\nc\r\nd"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestWebEndpointsHindiAndEmoji(t *testing.T) {
	m := &mockPaster{}
	mux := buildWebMux("TEST-PC", httpPort, m)

	// GET /
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Winoboard") {
		t.Fatalf("GET / failed: code=%d", rec.Code)
	}

	// GET /ping
	req = httptest.NewRequest(http.MethodGet, "/ping", nil)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "TEST-PC") {
		t.Fatalf("GET /ping failed: code=%d body=%s", rec.Code, rec.Body.String())
	}

	// GET /qr.svg
	req = httptest.NewRequest(http.MethodGet, "/qr.svg", nil)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "<svg") {
		t.Fatalf("GET /qr.svg failed: code=%d", rec.Code)
	}

	// POST /type with Hindi + emoji
	sample := "नमस्ते दुनिया! 😊\nदूसरी लाइन"
	body, _ := json.Marshal(typeRequest{Text: sample, Enter: true})
	req = httptest.NewRequest(http.MethodPost, "/type", bytes.NewReader(body))
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /type failed: code=%d body=%s", rec.Code, rec.Body.String())
	}
	if m.lastText != sample || !m.lastEnter {
		t.Fatalf("unexpected paste: text=%q enter=%v", m.lastText, m.lastEnter)
	}

	// POST /key valid
	req = httptest.NewRequest(http.MethodPost, "/key", strings.NewReader(`{"key":"undo"}`))
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || m.lastKey != "undo" {
		t.Fatalf("POST /key failed: code=%d key=%q", rec.Code, m.lastKey)
	}

	// POST /key invalid
	req = httptest.NewRequest(http.MethodPost, "/key", strings.NewReader(`{"key":"format_c"}`))
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid key, got %d", rec.Code)
	}
}
