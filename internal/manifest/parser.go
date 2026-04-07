package manifest

import (
	"fmt"
	"os"

	"github.com/BurntSushi/toml"
)

type rawManifest struct {
	Settings   rawSettings            `toml:"settings"`
	Categories map[string]rawCategory `toml:"categories"`
}

type rawSettings struct {
	MaxFileSizeMB       int `toml:"max_file_size_mb"`
	DebounceMs          int `toml:"debounce_ms"`
	PollIntervalMinutes int `toml:"poll_interval_minutes"`
}

type rawCategory struct {
	Enabled     bool     `toml:"enabled"`
	Description string   `toml:"description"`
	Reload      string   `toml:"reload"`
	Paths       []string `toml:"paths"`
	Exclude     []string `toml:"exclude"`
}

func parseFile(path string) (*rawManifest, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading %s: %w", path, err)
	}

	var raw rawManifest
	if err := toml.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("decoding TOML: %w", err)
	}

	if raw.Categories == nil {
		raw.Categories = make(map[string]rawCategory)
	}

	return &raw, nil
}
