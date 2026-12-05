package server

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAllowedOrigin(t *testing.T) {
	allowed := []string{
		"",
		"tauri://localhost",
		"http://tauri.localhost",
		"https://tauri.localhost",
		"http://localhost:1420",
		"http://localhost:5173",
	}
	for _, origin := range allowed {
		if !allowedOrigin(origin) {
			t.Errorf("allowedOrigin(%q) = false, want true", origin)
		}
	}

	denied := []string{
		"https://evil.example",
		"http://localhost:3000",
		"null",
		"https://tauri.localhost.evil.example",
	}
	for _, origin := range denied {
		if allowedOrigin(origin) {
			t.Errorf("allowedOrigin(%q) = true, want false", origin)
		}
	}
}

func TestApplyCORSRejectsUntrustedOrigin(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/account", nil)
	req.Header.Set("Origin", "https://evil.example")
	rec := httptest.NewRecorder()

	if applyCORS(rec, req) {
		t.Fatal("applyCORS() accepted an untrusted origin")
	}
	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusForbidden)
	}
	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Fatalf("untrusted origin received CORS access: %q", got)
	}
}

func TestApplyCORSAllowsTrustedOrigin(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/account", nil)
	req.Header.Set("Origin", "tauri://localhost")
	rec := httptest.NewRecorder()

	if !applyCORS(rec, req) {
		t.Fatal("applyCORS() rejected the Tauri origin")
	}
	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "tauri://localhost" {
		t.Fatalf("Access-Control-Allow-Origin = %q, want tauri://localhost", got)
	}
	if got := rec.Header().Get("Vary"); got != "Origin" {
		t.Fatalf("Vary = %q, want Origin", got)
	}
}

func TestApplyCORSAllowsNonBrowserRequest(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/account", nil)
	rec := httptest.NewRecorder()

	if !applyCORS(rec, req) {
		t.Fatal("applyCORS() rejected a request with no Origin")
	}
	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Fatalf("non-browser request received a CORS header: %q", got)
	}
}
