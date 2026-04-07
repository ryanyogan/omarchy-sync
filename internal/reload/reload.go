package reload

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/basecamp/omarchy-sync/internal/domain"
)

type pathMapping struct {
	prefix    string
	component domain.Component
}

var pathPrefixToComponent = []pathMapping{
	{".config/hypr/", domain.ComponentHyprland},
	{".config/waybar/", domain.ComponentWaybar},
	{".config/walker/", domain.ComponentWalker},
	{".config/kitty/", domain.ComponentKitty},
	{".config/ghostty/", domain.ComponentGhostty},
	{".config/alacritty/", domain.ComponentAlacritty},
	{".config/tmux/", domain.ComponentTmux},
	{".config/btop/", domain.ComponentBtop},
	// mako excluded: symlink to theme, never synced
}

type Dispatcher struct {
	HomeDir string
}

var reloadComponentFunc = (*Dispatcher).reloadComponent

func New(homeDir string) *Dispatcher {
	return &Dispatcher{HomeDir: homeDir}
}

func (d *Dispatcher) ReloadForPathsWithHook(changedPaths []string, runHook bool) []error {
	componentSet := make(map[domain.Component]bool)
	componentFiles := make(map[domain.Component][]string)
	for _, p := range changedPaths {
		comp := d.ComponentForPath(p)
		componentSet[comp] = true
		componentFiles[comp] = append(componentFiles[comp], p)
	}

	var errs []error

	ordered := []domain.Component{domain.ComponentHyprland, domain.ComponentWaybar}
	for _, comp := range ordered {
		if componentSet[comp] {
			if err := reloadComponentFunc(d, comp, componentFiles[comp]); err != nil {
				errs = append(errs, err...)
			}
			delete(componentSet, comp)
		}
	}

	for comp := range componentSet {
		if err := reloadComponentFunc(d, comp, componentFiles[comp]); err != nil {
			errs = append(errs, err...)
		}
	}

	if runHook {
		hookPath := filepath.Join(d.HomeDir, ".config", "omarchy", "hooks", "post-sync")
		if info, err := os.Stat(hookPath); err == nil && !info.IsDir() && info.Mode()&0111 != 0 {
			args := append([]string{"post-sync"}, changedPaths...)
			if err := runCommand(hookPath, args...); err != nil {
				errs = append(errs, fmt.Errorf("post-sync hook: %w", err))
			}
		}
	}

	return errs
}

// ReloadForPaths deduplicates changed paths by component, executes reloads
// (Hyprland first as compositor), then runs the post-sync hook if it exists.
func (d *Dispatcher) ReloadForPaths(changedPaths []string) []error {
	componentSet := make(map[domain.Component]bool)
	componentFiles := make(map[domain.Component][]string)
	for _, p := range changedPaths {
		comp := d.ComponentForPath(p)
		componentSet[comp] = true
		componentFiles[comp] = append(componentFiles[comp], p)
	}

	var errs []error

	ordered := []domain.Component{domain.ComponentHyprland, domain.ComponentWaybar}
	for _, comp := range ordered {
		if componentSet[comp] {
			if err := d.reloadComponent(comp, componentFiles[comp]); err != nil {
				errs = append(errs, err...)
			}
			delete(componentSet, comp)
		}
	}

	for comp := range componentSet {
		if err := d.reloadComponent(comp, componentFiles[comp]); err != nil {
			errs = append(errs, err...)
		}
	}

	hookPath := filepath.Join(d.HomeDir, ".config", "omarchy", "hooks", "post-sync")
	if info, err := os.Stat(hookPath); err == nil && !info.IsDir() && info.Mode()&0111 != 0 {
		args := append([]string{"post-sync"}, changedPaths...)
		if err := runCommand(hookPath, args...); err != nil {
			errs = append(errs, fmt.Errorf("post-sync hook: %w", err))
		}
	}

	return errs
}

// ComponentForPath returns the Component for an absolute path.
// Returns ComponentShell (no reload needed) for unrecognized paths.
func (d *Dispatcher) ComponentForPath(absPath string) domain.Component {
	homePrefix := d.HomeDir
	if !strings.HasSuffix(homePrefix, "/") {
		homePrefix += "/"
	}

	if !strings.HasPrefix(absPath, homePrefix) {
		return domain.ComponentShell
	}

	relPath := strings.TrimPrefix(absPath, homePrefix)

	for _, m := range pathPrefixToComponent {
		if strings.HasPrefix(relPath, m.prefix) {
			return m.component
		}
	}

	return domain.ComponentShell
}

func (d *Dispatcher) reloadComponent(comp domain.Component, changedFiles []string) []error {
	switch comp {
	case domain.ComponentShell, domain.ComponentNeovim, domain.ComponentGit, domain.ComponentStarship:
		return nil
	}

	switch comp {
	case domain.ComponentAlacritty:
		return d.reloadAlacritty(changedFiles)
	case domain.ComponentKitty:
		return d.reloadSignal("kitty", "SIGUSR1")
	case domain.ComponentGhostty:
		return d.reloadSignal("ghostty", "SIGUSR2")
	case domain.ComponentBtop:
		return d.reloadSignal("btop", "SIGUSR2")
	}

	cmds, ok := domain.ReloadCommands[comp]
	if !ok {
		log.Printf("reload: no commands defined for component %s", comp)
		return nil
	}

	var errs []error
	for _, cmdStr := range cmds {
		if err := runShellCommand(cmdStr); err != nil {
			// pkill failing means process isn't running — not an error
			if strings.HasPrefix(cmdStr, "pkill") {
				log.Printf("reload: %s not running (pkill returned error), continuing", comp)
				continue
			}
			errs = append(errs, fmt.Errorf("reload %s: %q: %w", comp, cmdStr, err))
		}
	}
	return errs
}

func (d *Dispatcher) reloadAlacritty(changedFiles []string) []error {
	var errs []error
	for _, f := range changedFiles {
		if err := runCommand("touch", f); err != nil {
			errs = append(errs, fmt.Errorf("reload alacritty: touch %s: %w", f, err))
		}
	}
	return errs
}

func (d *Dispatcher) reloadSignal(processName, signal string) []error {
	if err := runShellCommand(fmt.Sprintf("pgrep %s > /dev/null 2>&1", processName)); err != nil {
		log.Printf("reload: %s not running, skipping signal", processName)
		return nil
	}

	if err := runCommand("killall", "-"+signal, processName); err != nil {
		// Race: process may exit between pgrep and killall
		log.Printf("reload: failed to signal %s: %v", processName, err)
		return nil
	}
	return nil
}

func runShellCommand(cmdStr string) error {
	cmd := exec.Command("sh", "-c", cmdStr)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func runCommand(name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}
