package packages

import "sort"

// PackageDiff holds packages that need to be installed.
type PackageDiff struct {
	PacmanToInstall  []string
	AURToInstall     []string
	FlatpakToInstall []string
}

// Diff computes packages in remote but NOT in local (additions only, no removals).
func Diff(local, remote *PackageList) *PackageDiff {
	return &PackageDiff{
		PacmanToInstall:  setDiff(remote.Pacman, local.Pacman),
		AURToInstall:     setDiff(remote.AUR, local.AUR),
		FlatpakToInstall: setDiff(remote.Flatpak, local.Flatpak),
	}
}

// IsEmpty returns true if there's nothing to install.
func (d *PackageDiff) IsEmpty() bool {
	return len(d.PacmanToInstall) == 0 &&
		len(d.AURToInstall) == 0 &&
		len(d.FlatpakToInstall) == 0
}

// Merge performs set-union of two PackageLists, deduplicated and sorted.
func Merge(a, b *PackageList) *PackageList {
	return &PackageList{
		Pacman:  setUnion(a.Pacman, b.Pacman),
		AUR:     setUnion(a.AUR, b.AUR),
		Flatpak: setUnion(a.Flatpak, b.Flatpak),
	}
}

func setDiff(superset, subset []string) []string {
	have := make(map[string]bool, len(subset))
	for _, s := range subset {
		have[s] = true
	}

	var diff []string
	for _, s := range superset {
		if !have[s] {
			diff = append(diff, s)
		}
	}
	sort.Strings(diff)
	return diff
}

func setUnion(a, b []string) []string {
	seen := make(map[string]bool, len(a)+len(b))
	for _, s := range a {
		seen[s] = true
	}
	for _, s := range b {
		seen[s] = true
	}

	union := make([]string, 0, len(seen))
	for s := range seen {
		union = append(union, s)
	}
	sort.Strings(union)
	return union
}
