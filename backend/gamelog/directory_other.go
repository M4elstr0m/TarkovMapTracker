//go:build !windows

package gamelog

import (
	"os"
	"path/filepath"
)

func installDirs() []string {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil
	}

	steamDirs := []string{
		filepath.Join(home, ".local", "share", "Steam"),
		filepath.Join(home, ".steam", "steam"),
		filepath.Join(home, ".var", "app", "com.valvesoftware.Steam", ".local", "share", "Steam"),
	}

	// Lutris and Faugus create their prefixes there by default
	prefixes := []string{
		filepath.Join(home, ".wine"),
		filepath.Join(home, "Games", "*"),
		filepath.Join(home, "Faugus", "*"),
	}
	var patterns []string

	for _, library := range steamLibraries(steamDirs) {
		patterns = append(patterns, steamInstall(library))
		prefixes = append(prefixes, filepath.Join(library, "steamapps", "compatdata", "*", "pfx"))
	}

	for _, prefix := range prefixes {
		patterns = append(patterns, filepath.Join(prefix, "drive_c", "Battlestate Games", "*"))
	}

	return globDirs(patterns)
}
