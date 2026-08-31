// Package config loads the prayer-times kiosk configuration from a TOML
// file, falling back to sensible defaults when the file is missing or invalid.
package config

import (
	"fmt"
	"os"

	"github.com/BurntSushi/toml"
)

// Method identifies a supported adhan calculation method.
type Method string

// Supported calculation methods. Tehran and Turkey are implemented as custom
// parameter sets (adhango v0.1.0 lacks them natively; angles per adhan docs).
const (
	MethodNorthAmerica   Method = "north_america"
	MethodMoonsighting   Method = "moonsighting"
	MethodMuslimWorldLg  Method = "muslim_world_league"
	MethodEgyptian       Method = "egyptian"
	MethodKarachi        Method = "karachi"
	MethodUmmAlQura      Method = "umm_al_qura"
	MethodDubai          Method = "dubai"
	MethodQatar          Method = "qatar"
	MethodKuwait         Method = "kuwait"
	MethodSingapore      Method = "singapore"
	MethodTehran         Method = "tehran"
	MethodTurkey         Method = "turkey"
	MethodOther          Method = "other"
)

// Madhab for Asr calculation.
type Madhab string

const (
	MadhabShafi  Madhab = "shafi"
	MadhabHanafi Madhab = "hanafi"
)

// Config is the full kiosk configuration.
type Config struct {
	Latitude  float64 `toml:"latitude"`
	Longitude float64 `toml:"longitude"`
	Timezone  string  `toml:"timezone"`
	Method    Method  `toml:"method"`
	Madhab    Madhab  `toml:"madhab"`

	// UI timing (seconds).
	CountdownSeconds int `toml:"countdown_seconds"`
	ScheduleSeconds  int `toml:"schedule_seconds"`
}

// Default returns the Elk Grove, CA defaults (ISNA / Shafi).
func Default() Config {
	return Config{
		Latitude:         38.4088,
		Longitude:        -121.3716,
		Timezone:         "America/Los_Angeles",
		Method:           MethodNorthAmerica,
		Madhab:           MadhabShafi,
		CountdownSeconds: 30,
		ScheduleSeconds:  15,
	}
}

// Load reads the config file at path, merging over defaults. A missing or
// invalid file logs a warning and returns defaults (never crashes).
func Load(path string) (Config, error) {
	cfg := Default()

	raw, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return cfg, nil // no config yet — defaults
		}
		return cfg, fmt.Errorf("read config: %w", err)
	}

	if _, err := toml.Decode(string(raw), &cfg); err != nil {
		// Corrupt file: fall back to defaults, surface the error for logging.
		return Default(), fmt.Errorf("parse config %s: %w", path, err)
	}

	return cfg, nil
}
