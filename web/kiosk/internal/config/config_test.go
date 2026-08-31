package config

import (
	"os"
	"path/filepath"
	"testing"
)

func writeTemp(t *testing.T, content string) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "config.toml")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("write temp config: %v", err)
	}
	return path
}

func TestDefaultsWhenMissing(t *testing.T) {
	cfg, err := Load("/nonexistent/config.toml")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	d := Default()
	if cfg.Latitude != d.Latitude || cfg.Longitude != d.Longitude {
		t.Errorf("expected Elk Grove defaults, got %f,%f", cfg.Latitude, cfg.Longitude)
	}
	if cfg.Timezone != "America/Los_Angeles" {
		t.Errorf("timezone: got %q", cfg.Timezone)
	}
	if cfg.Method != MethodNorthAmerica || cfg.Madhab != MadhabShafi {
		t.Errorf("method/madhab defaults wrong: %q/%q", cfg.Method, cfg.Madhab)
	}
}

func TestOverridesApplied(t *testing.T) {
	path := writeTemp(t, `
latitude = 21.4225
longitude = 39.8262
timezone = "Asia/Riyadh"
method = "umm_al_qura"
madhab = "hanafi"
`)
	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Latitude != 21.4225 || cfg.Longitude != 39.8262 {
		t.Errorf("coords wrong: %f,%f", cfg.Latitude, cfg.Longitude)
	}
	if cfg.Timezone != "Asia/Riyadh" {
		t.Errorf("timezone: got %q", cfg.Timezone)
	}
	if cfg.Method != MethodUmmAlQura || cfg.Madhab != MadhabHanafi {
		t.Errorf("method/madhab wrong: %q/%q", cfg.Method, cfg.Madhab)
	}
}

func TestPartialConfigKeepsDefaults(t *testing.T) {
	path := writeTemp(t, `
latitude = 51.5
`)
	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Latitude != 51.5 {
		t.Errorf("latitude: got %f", cfg.Latitude)
	}
	// Unspecified fields keep defaults.
	if cfg.Timezone != "America/Los_Angeles" {
		t.Errorf("timezone should default, got %q", cfg.Timezone)
	}
	if cfg.Method != MethodNorthAmerica {
		t.Errorf("method should default, got %q", cfg.Method)
	}
}

func TestCorruptConfigFallsBack(t *testing.T) {
	path := writeTemp(t, "this is {{{ not toml")
	cfg, err := Load(path)
	if err == nil {
		t.Fatal("expected error for corrupt config")
	}
	// Must return defaults, not panic.
	if cfg.Timezone != "America/Los_Angeles" {
		t.Errorf("expected defaults on corrupt, got %q", cfg.Timezone)
	}
}
