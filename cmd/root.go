package cmd

import (
	"fmt"
	"log/slog"
	"os"
	"path/filepath"

	"github.com/BurntSushi/toml"
	"github.com/basecamp/omarchy-sync/internal/domain"
	"github.com/spf13/cobra"
)

// Version is set at build time via ldflags.
var Version = "dev"

var (
	flagManifest string
	flagRepo     string
	flagHome     string
	flagVerbose  bool
)

// SyncConfig holds the loaded configuration for CLI commands.
type SyncConfig struct {
	RemoteURL    string `toml:"remote_url"`
	AuthToken    string `toml:"auth_token"`
	RepoPath     string `toml:"repo_path"`
	ManifestPath string `toml:"manifest_path"`
}

var rootCmd = &cobra.Command{
	Use:     "omarchy-sync",
	Short:   "Sync Omarchy desktop configuration across machines",
	Version: Version,
	Long: `omarchy-sync is a daemon and CLI for syncing Omarchy Linux desktop
configuration via git. It watches for changes, commits them, and
synchronizes across machines.`,
	PersistentPreRun: func(cmd *cobra.Command, args []string) {
		level := slog.LevelInfo
		if flagVerbose {
			level = slog.LevelDebug
		}
		handler := slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: level})
		slog.SetDefault(slog.New(handler))
	},
}

// Execute is the main entry point for the CLI.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().BoolVarP(&flagVerbose, "verbose", "v", false, "enable debug logging")
	rootCmd.PersistentFlags().StringVar(&flagManifest, "manifest", "", "path to manifest.toml")
	rootCmd.PersistentFlags().StringVar(&flagRepo, "repo", "", "path to sync repo")
	rootCmd.PersistentFlags().StringVar(&flagHome, "home", "", "home directory")

	rootCmd.AddCommand(initCmd)
	rootCmd.AddCommand(pushCmd)
	rootCmd.AddCommand(pullCmd)
	rootCmd.AddCommand(statusCmd)
	rootCmd.AddCommand(diffCmd)
	rootCmd.AddCommand(configCmd)
	rootCmd.AddCommand(daemonCmd)
	rootCmd.AddCommand(rmCmd)
	rootCmd.AddCommand(conflictsCmd)
	rootCmd.AddCommand(serviceCmd)
	rootCmd.AddCommand(completionCmd)
	rootCmd.AddCommand(logsCmd)
	rootCmd.AddCommand(tuiCmd)
}

// resolveHome returns the home directory (from flag or $HOME).
func resolveHome() string {
	if flagHome != "" {
		return flagHome
	}
	return os.Getenv("HOME")
}

// resolveRepoPath returns the repo path (from flag, config, or default).
func resolveRepoPath(cfg *SyncConfig) string {
	if flagRepo != "" {
		return flagRepo
	}
	if cfg != nil && cfg.RepoPath != "" {
		return cfg.RepoPath
	}
	return filepath.Join(resolveHome(), domain.DefaultRepoSubPath)
}

// resolveManifestPath returns the manifest path (from flag, config, or default).
func resolveManifestPath(cfg *SyncConfig) string {
	if flagManifest != "" {
		return flagManifest
	}
	if cfg != nil && cfg.ManifestPath != "" {
		return cfg.ManifestPath
	}
	// Look next to binary first, then config dir
	exe, err := os.Executable()
	if err == nil {
		beside := filepath.Join(filepath.Dir(exe), "manifest.toml")
		if _, err := os.Stat(beside); err == nil {
			return beside
		}
	}
	return filepath.Join(resolveHome(), ".config", "omarchy-sync", "manifest.toml")
}

// configFilePath returns the path to config.toml.
func configFilePath() string {
	return filepath.Join(resolveHome(), domain.ConfigSubPath)
}

// loadConfig reads config.toml and returns SyncConfig.
// Returns a helpful error if not initialized.
func loadConfig() (*SyncConfig, error) {
	cfgPath := configFilePath()
	var cfg SyncConfig
	if _, err := os.Stat(cfgPath); os.IsNotExist(err) {
		return nil, fmt.Errorf("not initialized: run 'omarchy-sync init <repo-url>' first (no config at %s)", cfgPath)
	}
	if _, err := toml.DecodeFile(cfgPath, &cfg); err != nil {
		return nil, fmt.Errorf("reading config %s: %w", cfgPath, err)
	}
	if cfg.RepoPath == "" {
		cfg.RepoPath = filepath.Join(resolveHome(), domain.DefaultRepoSubPath)
	}
	return &cfg, nil
}

// saveConfig writes SyncConfig to config.toml.
func saveConfig(cfg *SyncConfig) error {
	cfgPath := configFilePath()
	if err := os.MkdirAll(filepath.Dir(cfgPath), 0755); err != nil {
		return fmt.Errorf("creating config dir: %w", err)
	}
	f, err := os.Create(cfgPath)
	if err != nil {
		return fmt.Errorf("creating config file: %w", err)
	}
	defer f.Close()
	enc := toml.NewEncoder(f)
	return enc.Encode(cfg)
}
