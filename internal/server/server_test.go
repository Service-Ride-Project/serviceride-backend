package server

import (
	"encoding/json"
	"net/http/httptest"
	"testing"

	"go.uber.org/zap"
)

// TestHealthEndpointReturnsOK memastikan GET /health mengembalikan status HTTP 200
// dan body JSON dengan nilai status ok.
//
// Parameters:
//   - t: konteks testing untuk menjalankan pemeriksaan dan melaporkan kegagalan.
//
// Returns:
//   - Tidak ada.
func TestHealthEndpointReturnsOK(t *testing.T) {
	app := New(zap.NewNop())

	response, err := app.Test(httptest.NewRequest("GET", "/health", nil))
	if err != nil {
		t.Fatalf("send health request: %v", err)
	}
	defer response.Body.Close()

	if response.StatusCode != 200 {
		t.Fatalf("expected status 200, got %d", response.StatusCode)
	}

	var body map[string]string
	if err := json.NewDecoder(response.Body).Decode(&body); err != nil {
		t.Fatalf("decode health response: %v", err)
	}
	if got, want := body["status"], "ok"; got != want {
		t.Errorf("expected health status %q, got %q", want, got)
	}
}
