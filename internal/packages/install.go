package packages

import "fmt"

// InstallCommands returns shell commands to install missing official and AUR packages.
// Uses omarchy-pkg-add for official, omarchy-pkg-aur-add for AUR.
func InstallCommands(diff *PackageDiff) []string {
	var cmds []string
	for _, pkg := range diff.PacmanToInstall {
		cmds = append(cmds, fmt.Sprintf("omarchy-pkg-add %s", pkg))
	}
	for _, pkg := range diff.AURToInstall {
		cmds = append(cmds, fmt.Sprintf("omarchy-pkg-aur-add %s", pkg))
	}
	return cmds
}

// FlatpakInstallCommands returns flatpak install commands for missing apps.
func FlatpakInstallCommands(diff *PackageDiff) []string {
	var cmds []string
	for _, app := range diff.FlatpakToInstall {
		cmds = append(cmds, fmt.Sprintf("flatpak install -y %s", app))
	}
	return cmds
}
