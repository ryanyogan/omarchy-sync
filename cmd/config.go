package cmd

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
)

var configCmd = &cobra.Command{
	Use:   "config",
	Short: "Manage configuration",
}

var configShowCmd = &cobra.Command{
	Use:   "show",
	Short: "Show all configuration",
	RunE:  runConfigShow,
}

var configGetCmd = &cobra.Command{
	Use:   "get <key>",
	Short: "Get a config value",
	Args:  cobra.ExactArgs(1),
	RunE:  runConfigGet,
}

var configSetCmd = &cobra.Command{
	Use:   "set <key> <value>",
	Short: "Set a config value",
	Args:  cobra.ExactArgs(2),
	RunE:  runConfigSet,
}

var configPathCmd = &cobra.Command{
	Use:   "path",
	Short: "Print path to config file",
	RunE:  runConfigPath,
}

func init() {
	configCmd.AddCommand(configShowCmd)
	configCmd.AddCommand(configGetCmd)
	configCmd.AddCommand(configSetCmd)
	configCmd.AddCommand(configPathCmd)
}

func runConfigShow(cmd *cobra.Command, args []string) error {
	cfg, err := loadConfig()
	if err != nil {
		return err
	}
	out := cmd.OutOrStdout()
	fmt.Fprintf(out, "remote_url = %q\n", cfg.RemoteURL)
	fmt.Fprintf(out, "repo_path = %q\n", cfg.RepoPath)
	fmt.Fprintf(out, "manifest_path = %q\n", cfg.ManifestPath)
	if cfg.AuthToken != "" {
		fmt.Fprintf(out, "auth_token = %q\n", maskToken(cfg.AuthToken))
	} else {
		fmt.Fprintf(out, "auth_token = \"\"\n")
	}
	return nil
}

func runConfigGet(cmd *cobra.Command, args []string) error {
	cfg, err := loadConfig()
	if err != nil {
		return err
	}
	val, err := getConfigValue(cfg, args[0])
	if err != nil {
		return err
	}
	fmt.Fprintln(cmd.OutOrStdout(), val)
	return nil
}

func runConfigSet(cmd *cobra.Command, args []string) error {
	cfg, err := loadConfig()
	if err != nil {
		return err
	}
	if err := setConfigValue(cfg, args[0], args[1]); err != nil {
		return err
	}
	return saveConfig(cfg)
}

func runConfigPath(cmd *cobra.Command, args []string) error {
	fmt.Fprintln(cmd.OutOrStdout(), configFilePath())
	return nil
}

func getConfigValue(cfg *SyncConfig, key string) (string, error) {
	switch key {
	case "remote_url":
		return cfg.RemoteURL, nil
	case "auth_token":
		return maskToken(cfg.AuthToken), nil
	case "repo_path":
		return cfg.RepoPath, nil
	case "manifest_path":
		return cfg.ManifestPath, nil
	default:
		return "", fmt.Errorf("unknown config key: %s (valid: remote_url, auth_token, repo_path, manifest_path)", key)
	}
}

func setConfigValue(cfg *SyncConfig, key, value string) error {
	switch key {
	case "remote_url":
		cfg.RemoteURL = value
	case "auth_token":
		cfg.AuthToken = value
	case "repo_path":
		cfg.RepoPath = value
	case "manifest_path":
		cfg.ManifestPath = value
	default:
		return fmt.Errorf("unknown config key: %s (valid: remote_url, auth_token, repo_path, manifest_path)", key)
	}
	return nil
}

func maskToken(token string) string {
	if len(token) <= 8 {
		return strings.Repeat("*", len(token))
	}
	return token[:4] + strings.Repeat("*", len(token)-8) + token[len(token)-4:]
}
