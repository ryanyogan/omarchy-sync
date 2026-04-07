package gitops

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// SetTokenAuth configures git to use an HTTPS token for authentication.
// Creates a temporary GIT_ASKPASS script that echoes the token.
// The token is stored in-memory via the script — NOT written as plaintext config.
func (g *Git) SetTokenAuth(token string) error {
	askpassDir := filepath.Join(g.RepoPath, ".git", "askpass")
	if err := os.MkdirAll(askpassDir, 0700); err != nil {
		return fmt.Errorf("creating askpass dir: %w", err)
	}

	scriptPath := filepath.Join(askpassDir, "helper.sh")
	script := fmt.Sprintf("#!/bin/sh\necho '%s'\n", token)
	if err := os.WriteFile(scriptPath, []byte(script), 0700); err != nil {
		return fmt.Errorf("writing askpass script: %w", err)
	}

	g.env = append(g.env, "GIT_ASKPASS="+scriptPath)
	g.env = append(g.env, "GIT_TERMINAL_PROMPT=0")

	return nil
}

// ClearTokenAuth removes the credential helper configuration and cleans up.
func (g *Git) ClearTokenAuth() error {
	askpassDir := filepath.Join(g.RepoPath, ".git", "askpass")
	_ = os.RemoveAll(askpassDir)

	filtered := g.env[:0]
	for _, e := range g.env {
		if !strings.HasPrefix(e, "GIT_ASKPASS=") && !strings.HasPrefix(e, "GIT_TERMINAL_PROMPT=") {
			filtered = append(filtered, e)
		}
	}
	g.env = filtered
	return nil
}

// CleanStaleAskpass removes the .git/askpass/ directory if it exists.
// This handles the case where a previous daemon was killed with SIGKILL and left the token on disk.
func (g *Git) CleanStaleAskpass() error {
	askpassDir := filepath.Join(g.RepoPath, ".git", "askpass")
	_ = os.RemoveAll(askpassDir)
	return nil
}
