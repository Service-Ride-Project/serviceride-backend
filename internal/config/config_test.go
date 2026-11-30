package config

import "testing"

// TestLoadFromUsesDefaultValues memastikan LoadFrom menggunakan nilai default
// ketika environment tidak menyediakan APP_ENV dan PORT.
//
// Parameters:
//   - t: konteks testing untuk menjalankan pemeriksaan dan melaporkan kegagalan.
//
// Returns:
//   - Tidak ada.
func TestLoadFromUsesDefaultValues(t *testing.T) {
	cfg, err := LoadFrom(func(string) string { return "" })
	if err != nil {
		t.Fatalf("LoadFrom returned an error: %v", err)
	}
	if cfg.AppEnv != "development" {
		t.Errorf("expected default APP_ENV development, got %q", cfg.AppEnv)
	}
	if cfg.Port != "8080" {
		t.Errorf("expected default PORT 8080, got %q", cfg.Port)
	}
}

// TestLoadFromRejectsInvalidPort memastikan LoadFrom mengembalikan error
// ketika PORT berada di luar rentang yang diizinkan.
//
// Parameters:
//   - t: konteks testing untuk menjalankan pemeriksaan dan melaporkan kegagalan.
//
// Returns:
//   - Tidak ada.
func TestLoadFromRejectsInvalidPort(t *testing.T) {
	_, err := LoadFrom(func(key string) string {
		if key == "PORT" {
			return "70000"
		}
		return ""
	})
	if err == nil {
		t.Fatal("expected invalid port to return an error")
	}
}
