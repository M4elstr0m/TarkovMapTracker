//go:build !windows

package datadir

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/M4elstr0m/TarkovMapTracker/backend/version"
)

// written by scripts/linux-installer.sh
const desktopEntry string = "com.m4elstr0m.tarkovmaptracker.desktop"

const versionKey string = "X-AppVersion="

func writeEntryVersion(home string) error {
	if runtime.GOOS != "linux" {
		return nil
	}

	path := filepath.Join(dataHome(home), "applications", desktopEntry)
	content, err := os.ReadFile(path)
	if err != nil {
		return err
	}

	lines := []string{}
	for _, line := range strings.Split(strings.TrimRight(string(content), "\n"), "\n") {
		if !strings.HasPrefix(line, versionKey) {
			lines = append(lines, line)
		}
	}
	lines = append(lines, versionKey+strings.TrimPrefix(version.CurrentTag, "v"))

	updated := strings.Join(lines, "\n") + "\n"
	if updated == string(content) {
		return nil
	}

	return os.WriteFile(path, []byte(updated), 0644)
}
