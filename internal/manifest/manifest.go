package manifest

import (
	"fmt"
	"strings"
)

// Manifest represents the full parsed and resolved sync manifest.
type Manifest struct {
	Settings   Settings
	Categories map[string]*Category
}

// Settings holds global settings from manifest.toml [settings] section.
type Settings struct {
	MaxFileSizeMB       int
	DebounceMs          int
	PollIntervalMinutes int
}

// Category represents one sync category (e.g., "hyprland", "shell").
type Category struct {
	Name        string
	Enabled     bool
	Description string
	Reload      string   // component name string, e.g. "hyprland"
	Paths       []string // resolved absolute paths (after glob+XDG expansion)
	Exclude     []string // resolved absolute paths to exclude
}

// Load parses the manifest file at path and returns a resolved Manifest.
func Load(manifestPath string) (*Manifest, error) {
	raw, err := parseFile(manifestPath)
	if err != nil {
		return nil, fmt.Errorf("parsing manifest: %w", err)
	}

	m := &Manifest{
		Settings: Settings{
			MaxFileSizeMB:       raw.Settings.MaxFileSizeMB,
			DebounceMs:          raw.Settings.DebounceMs,
			PollIntervalMinutes: raw.Settings.PollIntervalMinutes,
		},
		Categories: make(map[string]*Category, len(raw.Categories)),
	}

	seen := make(map[string]string) // abs path -> category name (for duplicate detection)

	for name, rc := range raw.Categories {
		cat := &Category{
			Name:        name,
			Enabled:     rc.Enabled,
			Description: rc.Description,
			Reload:      rc.Reload,
		}

		// Resolve paths
		resolved, err := resolvePaths(rc.Paths)
		if err != nil {
			return nil, fmt.Errorf("category %q paths: %w", name, err)
		}
		cat.Paths = resolved

		// Resolve excludes
		excludeResolved, err := resolvePaths(rc.Exclude)
		if err != nil {
			return nil, fmt.Errorf("category %q excludes: %w", name, err)
		}
		cat.Exclude = excludeResolved

		// Filter symlinks and temp files from resolved paths
		cat.Paths = filterExcludedSymlinks(cat.Paths)
		cat.Paths = filterTempFiles(cat.Paths)

		// Apply category-level excludes
		cat.Paths = applyExclusions(cat.Paths, cat.Exclude)

		// Check for duplicate paths across categories (only for enabled)
		if cat.Enabled {
			for _, p := range cat.Paths {
				if other, exists := seen[p]; exists {
					return nil, fmt.Errorf("duplicate path %q in categories %q and %q", p, other, name)
				}
				seen[p] = name
			}
		}

		m.Categories[name] = cat
	}

	return m, nil
}

// AllPaths returns all resolved paths across enabled categories, with exclusions applied.
func (m *Manifest) AllPaths() []string {
	var all []string
	for _, cat := range m.Categories {
		if !cat.Enabled {
			continue
		}
		all = append(all, cat.Paths...)
	}
	return all
}

// CategoryForPath returns the category name for a given absolute path (or "" if not found).
func (m *Manifest) CategoryForPath(absPath string) string {
	for _, cat := range m.Categories {
		if !cat.Enabled {
			continue
		}
		for _, p := range cat.Paths {
			if p == absPath {
				return cat.Name
			}
		}
	}
	return ""
}

// ReloadComponentForPath returns the reload component string for a path.
func (m *Manifest) ReloadComponentForPath(absPath string) string {
	name := m.CategoryForPath(absPath)
	if name == "" {
		return ""
	}
	if cat, ok := m.Categories[name]; ok {
		return cat.Reload
	}
	return ""
}

// applyExclusions removes paths that match any exclude pattern.
func applyExclusions(paths, excludes []string) []string {
	if len(excludes) == 0 {
		return paths
	}
	excludeSet := make(map[string]bool, len(excludes))
	for _, e := range excludes {
		excludeSet[e] = true
	}

	var filtered []string
	for _, p := range paths {
		if excludeSet[p] {
			continue
		}
		// Also check if path is under an excluded directory
		excluded := false
		for _, e := range excludes {
			if strings.HasSuffix(e, "/") && strings.HasPrefix(p, e) {
				excluded = true
				break
			}
		}
		if !excluded {
			filtered = append(filtered, p)
		}
	}
	return filtered
}
