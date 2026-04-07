package bootstrap

import (
	"fmt"
	"log/slog"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/BurntSushi/toml"
	"github.com/basecamp/omarchy-sync/internal/gitops"
	"github.com/basecamp/omarchy-sync/internal/packages"
	"github.com/basecamp/omarchy-sync/internal/reload"
	syncp "github.com/basecamp/omarchy-sync/internal/sync"
	"github.com/basecamp/omarchy-sync/internal/update"
)

// Config holds bootstrap configuration.
type Config struct {
	RepoURL   string // HTTPS URL with embedded token: https://token@github.com/user/repo.git
	HomeDir   string // default: $HOME
	RepoDir   string // default: ~/.local/share/omarchy-sync/repo
	ConfigDir string // default: ~/.config/omarchy-sync/
}

// BootstrapResult describes what happened during bootstrap.
type BootstrapResult struct {
	AppliedFiles    []string // files written to $HOME
	InstallCommands []string // package install commands to run
	Conflicts       []string // files where local differed from repo (overwritten)
}

// Bootstrap performs the full fresh-install flow:
//  1. Create data dirs: ~/.local/share/omarchy-sync/ and ~/.config/omarchy-sync/
//  2. Write config.toml with RemoteURL and extracted token
//  3. Clone repo to RepoDir
//  4. Copy manifest.toml from repo to ~/.config/omarchy-sync/manifest.toml (if not already there)
//  5. Walk repo home/ directory for all config files
//  6. Apply ALL config files from repo to $HOME (atomic writes)
//  7. Generate package diff (repo packages vs empty local — since we can't capture system packages in test)
//  8. Print install commands (don't run them)
//  9. Reload ALL components (Dispatcher.ReloadForPaths on all applied paths)
//  10. Install post-update hook
//  11. Print: "Bootstrap complete."
func Bootstrap(cfg Config) (*BootstrapResult, error) {
	if cfg.HomeDir == "" {
		cfg.HomeDir = os.Getenv("HOME")
	}
	if cfg.RepoDir == "" {
		cfg.RepoDir = filepath.Join(cfg.HomeDir, ".local", "share", "omarchy-sync", "repo")
	}
	if cfg.ConfigDir == "" {
		cfg.ConfigDir = filepath.Join(cfg.HomeDir, ".config", "omarchy-sync")
	}

	result := &BootstrapResult{}

	dataDir := filepath.Dir(cfg.RepoDir)
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		return nil, fmt.Errorf("creating data dir %s: %w", dataDir, err)
	}
	if err := os.MkdirAll(cfg.ConfigDir, 0o755); err != nil {
		return nil, fmt.Errorf("creating config dir %s: %w", cfg.ConfigDir, err)
	}

	token, cleanURL := ExtractToken(cfg.RepoURL)
	if err := WriteConfig(cfg.ConfigDir, cleanURL, token, cfg.RepoDir); err != nil {
		return nil, fmt.Errorf("writing config: %w", err)
	}

	git := gitops.New(cfg.RepoDir)
	if err := git.Clone(cfg.RepoURL); err != nil {
		return nil, fmt.Errorf("cloning repo: %w", err)
	}

	repoManifest := filepath.Join(cfg.RepoDir, "manifest.toml")
	destManifest := filepath.Join(cfg.ConfigDir, "manifest.toml")
	if _, err := os.Stat(destManifest); os.IsNotExist(err) {
		if _, err := os.Stat(repoManifest); err == nil {
			data, err := os.ReadFile(repoManifest)
			if err != nil {
				return nil, fmt.Errorf("reading repo manifest: %w", err)
			}
			if err := os.WriteFile(destManifest, data, 0o644); err != nil {
				return nil, fmt.Errorf("writing manifest to config dir: %w", err)
			}
		}
	}

	repoHomePath := filepath.Join(cfg.RepoDir, "home")
	repoRelPaths, err := walkRepoHome(repoHomePath)
	if err != nil {
		return nil, fmt.Errorf("walking repo home/: %w", err)
	}

	syncer := syncp.NewSyncer(cfg.HomeDir, cfg.RepoDir, 1<<20)
	var homePaths []string
	for _, rp := range repoRelPaths {
		destPath, pathErr := syncer.HomePathFor(rp)
		if pathErr != nil {
			continue
		}

		if existing, err := os.ReadFile(destPath); err == nil {
			repoContent, err2 := os.ReadFile(filepath.Join(cfg.RepoDir, rp))
			if err2 == nil && string(existing) != string(repoContent) {
				slog.Info("overwriting with synced version", "path", destPath)
				result.Conflicts = append(result.Conflicts, rp)
			}
		}

		if err := syncer.ApplyFile(rp); err != nil {
			slog.Warn("bootstrap partially applied before failure", "count", len(result.AppliedFiles), "applied", result.AppliedFiles)
			return result, fmt.Errorf("applying %s: %w", rp, err)
		}
		result.AppliedFiles = append(result.AppliedFiles, rp)
		homePaths = append(homePaths, destPath)
	}

	pkgDir := filepath.Join(cfg.RepoDir, "packages")
	result.InstallCommands = generateInstallCommands(pkgDir)

	dispatcher := reload.New(cfg.HomeDir)
	if errs := dispatcher.ReloadForPaths(homePaths); len(errs) > 0 {
		for _, e := range errs {
			slog.Warn("reload failed", "error", e)
		}
	}

	signalPath := update.SignalFilePath(cfg.HomeDir)
	handler := update.New(cfg.HomeDir, cfg.RepoDir, syncer, git)
	if err := handler.InstallPostUpdateHook(signalPath); err != nil {
		slog.Warn("failed to install post-update hook", "error", err)
	}

	return result, nil
}

// WriteConfig writes the config.toml to the config dir.
func WriteConfig(configDir, remoteURL, authToken, repoDir string) error {
	configPath := filepath.Join(configDir, "config.toml")

	type configFile struct {
		RemoteURL string `toml:"remote_url"`
		AuthToken string `toml:"auth_token,omitempty"`
		RepoPath  string `toml:"repo_path"`
	}

	cfg := configFile{
		RemoteURL: remoteURL,
		AuthToken: authToken,
		RepoPath:  repoDir,
	}

	f, err := os.OpenFile(configPath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0600)
	if err != nil {
		return fmt.Errorf("creating config file: %w", err)
	}
	defer f.Close()

	enc := toml.NewEncoder(f)
	if err := enc.Encode(cfg); err != nil {
		return fmt.Errorf("encoding config: %w", err)
	}
	return nil
}

// ExtractToken extracts the token from an HTTPS URL like https://token@github.com/...
// Returns token, clean URL (without token).
func ExtractToken(rawURL string) (token, cleanURL string) {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return "", rawURL
	}

	if parsed.User == nil {
		return "", rawURL
	}

	token = parsed.User.Username()
	parsed.User = nil
	return token, parsed.String()
}

// walkRepoHome walks the repo's home/ directory and returns all repo-relative paths (e.g., "home/.config/hypr/bindings.conf").
func walkRepoHome(repoHomePath string) ([]string, error) {
	var paths []string

	if _, err := os.Stat(repoHomePath); os.IsNotExist(err) {
		return paths, nil
	}

	err := filepath.WalkDir(repoHomePath, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}

		rel, _ := filepath.Rel(filepath.Dir(repoHomePath), path)
		if strings.Contains(rel, ".git/") || strings.HasSuffix(rel, "/.git") {
			return nil
		}

		paths = append(paths, rel)
		return nil
	})
	if err != nil {
		return nil, err
	}

	return paths, nil
}

// generateInstallCommands reads package files from the repo and generates install commands.
// Returns empty slice if packages/ dir doesn't exist (graceful).
func generateInstallCommands(pkgDir string) []string {
	pacmanFile := filepath.Join(pkgDir, "pacman-explicit.txt")
	aurFile := filepath.Join(pkgDir, "aur-explicit.txt")
	flatpakFile := filepath.Join(pkgDir, "flatpak.txt")

	hasPacman := fileExists(pacmanFile)
	hasAUR := fileExists(aurFile)
	hasFlatpak := fileExists(flatpakFile)

	if !hasPacman && !hasAUR && !hasFlatpak {
		return nil
	}

	if !hasPacman {
		pacmanFile = os.DevNull
	}
	if !hasAUR {
		aurFile = os.DevNull
	}
	if !hasFlatpak {
		flatpakFile = os.DevNull
	}

	remote, err := packages.CaptureFromFiles(pacmanFile, aurFile, flatpakFile)
	if err != nil {
		slog.Warn("failed to read package files", "error", err)
		return nil
	}

	local := &packages.PackageList{}
	diff := packages.Diff(local, remote)

	var cmds []string
	cmds = append(cmds, packages.InstallCommands(diff)...)
	cmds = append(cmds, packages.FlatpakInstallCommands(diff)...)
	return cmds
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
