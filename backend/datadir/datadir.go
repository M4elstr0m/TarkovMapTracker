package datadir

import (
	"os"
	"path/filepath"
	"runtime"

	"github.com/M4elstr0m/TarkovMapTracker/backend/utils"
)

const standaloneName string = "TarkovMapTracker-data"

/*Returns whether the running binary was put there by one of our installers*/
func isInstalled(executableDir, home string) bool {
	switch runtime.GOOS {
	case "windows":
		return exists(filepath.Join(executableDir, "uninstall.exe"))
	case "linux":
		dataHome := os.Getenv("XDG_DATA_HOME")
		if dataHome == "" {
			dataHome = filepath.Join(home, ".local", "share")
		}

		return executableDir == filepath.Join(home, ".local", "bin") &&
			exists(filepath.Join(dataHome, "TarkovMapTracker", "uninstall.sh"))
	default:
		// writing inside a macOS app bundle would break it
		return true
	}
}

/*Returns where a standalone copy keeps its files, if this is one and it can write there*/
func Standalone(home string) (string, bool) {
	executableDir := utils.GetExecutablePath()
	if executableDir == "" || isInstalled(executableDir, home) {
		return "", false
	}

	dir := filepath.Join(executableDir, standaloneName)
	if exists(dir) {
		return dir, true
	}
	if err := os.Mkdir(dir, 0755); err != nil {
		return "", false
	}

	return dir, true
}

/*Copies what an earlier version saved elsewhere, the original is left in place*/
func Import(from, to string) error {
	if exists(filepath.Join(to, "user")) || !exists(filepath.Join(from, "user")) {
		return nil
	}

	return os.CopyFS(filepath.Join(to, "user"), os.DirFS(filepath.Join(from, "user")))
}

func exists(path string) bool {
	_, err := os.Stat(path)

	return err == nil
}
