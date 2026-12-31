package gamelog

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

const (
	steamAppID       string = "3932890"
	steamInstallName string = "Escape from Tarkov"
)

var (
	gameFolderLogs = []string{"", "Logs", filepath.Join("build", "Logs")}

	libraryPath = regexp.MustCompile(`"path"\s+"([^"]+)"`)
	installName = regexp.MustCompile(`"installdir"\s+"([^"]+)"`)
)

// Resolve accepts the logs folder as well as the folder the game is installed in
func Resolve(path string) string {
	if path == "" {
		return Detect()
	}

	path = filepath.Clean(path)
	// picking one session instead of the folder holding them is an easy mistake
	if strings.HasPrefix(filepath.Base(path), sessionPrefix) {
		path = filepath.Dir(path)
	}

	return mostRecent([]string{path})
}

// Detect looks for the game logs in the usual install locations
func Detect() string {
	return mostRecent(installDirs())
}

func mostRecent(installs []string) (logsDir string) {
	var latest time.Time

	for _, install := range installs {
		for _, sub := range gameFolderLogs {
			candidate := filepath.Join(install, sub)
			if _, startedAt := latestSession(candidate); startedAt.After(latest) {
				logsDir, latest = candidate, startedAt
			}
		}
	}

	return logsDir
}

func globDirs(patterns []string) (dirs []string) {
	for _, pattern := range patterns {
		matches, err := filepath.Glob(pattern)
		if err != nil {
			continue
		}

		for _, match := range matches {
			if info, err := os.Stat(match); err == nil && info.IsDir() {
				dirs = append(dirs, match)
			}
		}
	}

	return dirs
}

// games can sit in any library Steam knows of, often on another drive
func steamLibraries(steamDirs []string) (libraries []string) {
	for _, steamDir := range steamDirs {
		libraries = append(libraries, steamDir)

		list, err := os.ReadFile(filepath.Join(steamDir, "steamapps", "libraryfolders.vdf"))
		if err != nil {
			continue
		}

		for _, match := range libraryPath.FindAllSubmatch(list, -1) {
			libraries = append(libraries, strings.ReplaceAll(string(match[1]), `\\`, `\`))
		}
	}

	return libraries
}

func steamInstall(library string) string {
	name := steamInstallName

	manifest, err := os.ReadFile(filepath.Join(library, "steamapps", "appmanifest_"+steamAppID+".acf"))
	if err == nil {
		if match := installName.FindSubmatch(manifest); match != nil {
			name = string(match[1])
		}
	}

	return filepath.Join(library, "steamapps", "common", name)
}
