package packages

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

// PackageList holds the result of capturing installed packages
type PackageList struct {
	Pacman  []string // output of `pacman -Qqe` (explicit official packages)
	AUR     []string // output of `pacman -Qqem` (foreign/AUR packages)
	Flatpak []string // output of `flatpak list --app --columns=application` (if installed)
}

// Capture runs pacman/flatpak commands and returns current installed packages.
// Returns error only if pacman is not available (non-Arch system).
// Flatpak is optional — if not installed, Flatpak list is empty (no error).
func Capture() (*PackageList, error) {
	if _, err := exec.LookPath("pacman"); err != nil {
		return nil, fmt.Errorf("pacman not found: %w", err)
	}

	pacman, err := runCommand("pacman", "-Qqe")
	if err != nil {
		return nil, fmt.Errorf("pacman -Qqe failed: %w", err)
	}

	aur, err := runCommand("pacman", "-Qqem")
	if err != nil {
		return nil, fmt.Errorf("pacman -Qqem failed: %w", err)
	}

	var flatpak []string
	if _, err := exec.LookPath("flatpak"); err == nil {
		flatpak, _ = runCommand("flatpak", "list", "--app", "--columns=application")
	}

	return &PackageList{
		Pacman:  pacman,
		AUR:     aur,
		Flatpak: flatpak,
	}, nil
}

// CaptureFromFiles reads package lists from text files (for bootstrap/apply flow).
// pacmanFile, aurFile, flatpakFile are paths to the package list files.
func CaptureFromFiles(pacmanFile, aurFile, flatpakFile string) (*PackageList, error) {
	pacman, err := readPackageFile(pacmanFile)
	if err != nil {
		return nil, fmt.Errorf("reading pacman file: %w", err)
	}

	aur, err := readPackageFile(aurFile)
	if err != nil {
		return nil, fmt.Errorf("reading aur file: %w", err)
	}

	flatpak, err := readPackageFile(flatpakFile)
	if err != nil {
		return nil, fmt.Errorf("reading flatpak file: %w", err)
	}

	return &PackageList{
		Pacman:  pacman,
		AUR:     aur,
		Flatpak: flatpak,
	}, nil
}

// WriteToFiles writes the package lists to text files in the given directory.
// Creates packages/pacman-explicit.txt, packages/aur-explicit.txt, packages/flatpak.txt
func (p *PackageList) WriteToFiles(dir string) error {
	pkgDir := filepath.Join(dir, "packages")
	if err := os.MkdirAll(pkgDir, 0o755); err != nil {
		return fmt.Errorf("creating packages directory: %w", err)
	}

	files := map[string][]string{
		"pacman-explicit.txt": p.Pacman,
		"aur-explicit.txt":   p.AUR,
		"flatpak.txt":        p.Flatpak,
	}

	for name, pkgs := range files {
		path := filepath.Join(pkgDir, name)
		content := strings.Join(pkgs, "\n")
		if len(pkgs) > 0 {
			content += "\n"
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			return fmt.Errorf("writing %s: %w", name, err)
		}
	}

	return nil
}

func runCommand(name string, args ...string) ([]string, error) {
	cmd := exec.Command(name, args...)
	out, err := cmd.Output()
	if err != nil {
		return nil, err
	}
	return parseLines(string(out)), nil
}

func readPackageFile(path string) ([]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var lines []string
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line != "" {
			lines = append(lines, line)
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}

	sort.Strings(lines)
	return lines, nil
}

func parseLines(output string) []string {
	var lines []string
	for _, line := range strings.Split(output, "\n") {
		line = strings.TrimSpace(line)
		if line != "" {
			lines = append(lines, line)
		}
	}
	sort.Strings(lines)
	return lines
}
