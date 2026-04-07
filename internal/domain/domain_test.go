package domain

import (
	"os"
	"testing"
)

func TestConfigHome(t *testing.T) {
	tests := []struct {
		name     string
		xdgValue string
		want     string
	}{
		{
			name:     "XDG_CONFIG_HOME set",
			xdgValue: "/custom/config",
			want:     "/custom/config",
		},
		{
			name:     "XDG_CONFIG_HOME unset",
			xdgValue: "",
			want:     os.Getenv("HOME") + "/.config",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			oldXDG := os.Getenv("XDG_CONFIG_HOME")
			defer os.Setenv("XDG_CONFIG_HOME", oldXDG)

			if tt.xdgValue == "" {
				os.Unsetenv("XDG_CONFIG_HOME")
			} else {
				os.Setenv("XDG_CONFIG_HOME", tt.xdgValue)
			}

			got := ConfigHome()
			if got != tt.want {
				t.Errorf("ConfigHome() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestDataHome(t *testing.T) {
	tests := []struct {
		name     string
		xdgValue string
		want     string
	}{
		{
			name:     "XDG_DATA_HOME set",
			xdgValue: "/custom/data",
			want:     "/custom/data",
		},
		{
			name:     "XDG_DATA_HOME unset",
			xdgValue: "",
			want:     os.Getenv("HOME") + "/.local/share",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			oldXDG := os.Getenv("XDG_DATA_HOME")
			defer os.Setenv("XDG_DATA_HOME", oldXDG)

			if tt.xdgValue == "" {
				os.Unsetenv("XDG_DATA_HOME")
			} else {
				os.Setenv("XDG_DATA_HOME", tt.xdgValue)
			}

			got := DataHome()
			if got != tt.want {
				t.Errorf("DataHome() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestExpandHome(t *testing.T) {
	tests := []struct {
		name string
		path string
		want string
	}{
		{
			name: "path with tilde",
			path: "~/.config/omarchy",
			want: os.Getenv("HOME") + "/.config/omarchy",
		},
		{
			name: "path without tilde",
			path: "/absolute/path",
			want: "/absolute/path",
		},
		{
			name: "relative path",
			path: "relative/path",
			want: "relative/path",
		},
		{
			name: "empty path",
			path: "",
			want: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ExpandHome(tt.path)
			if got != tt.want {
				t.Errorf("ExpandHome(%q) = %q, want %q", tt.path, got, tt.want)
			}
		})
	}
}

func TestComponentConstants(t *testing.T) {
	components := []Component{
		ComponentHyprland,
		ComponentWaybar,
		ComponentWalker,
		ComponentMako,
		ComponentKitty,
		ComponentGhostty,
		ComponentAlacritty,
		ComponentTmux,
		ComponentHypridle,
		ComponentHyprsunset,
		ComponentBtop,
		ComponentShell,
		ComponentNeovim,
		ComponentGit,
		ComponentStarship,
	}

	for _, c := range components {
		if c == "" {
			t.Errorf("Component constant is empty string")
		}
	}
}

func TestTempFilePatterns(t *testing.T) {
	expectedPatterns := []string{
		"*.swp", "*.swo", "*~", "*.tmp",
		"*.bak.*",
		".git",
		".DS_Store",
	}

	if len(TempFilePatterns) != len(expectedPatterns) {
		t.Errorf("TempFilePatterns has %d entries, want %d", len(TempFilePatterns), len(expectedPatterns))
	}

	for _, expected := range expectedPatterns {
		found := false
		for _, actual := range TempFilePatterns {
			if actual == expected {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("TempFilePatterns missing expected pattern: %q", expected)
		}
	}
}

func TestReloadCommands(t *testing.T) {
	expectedComponents := []Component{
		ComponentHyprland,
		ComponentWaybar,
		ComponentHypridle,
		ComponentHyprsunset,
		ComponentMako,
		ComponentTmux,
		ComponentWalker,
	}

	for _, comp := range expectedComponents {
		if cmds, ok := ReloadCommands[comp]; !ok {
			t.Errorf("ReloadCommands missing component: %s", comp)
		} else if len(cmds) == 0 {
			t.Errorf("ReloadCommands[%s] has no commands", comp)
		}
	}
}
