package utils

import (
	"embed"
	"log"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"runtime"
	"strings"

	glu "github.com/M4elstr0m/go-logging-utils"
	"github.com/pkg/browser"
)

func GetHost() (*user.User, error) {
	user, err := user.Current()
	if err != nil {
		log.Println(glu.Warning(), err)
		return nil, err
	}

	return user, nil
}

func GetExecutablePath() string {
	path, err := os.Executable()
	if err != nil {
		log.Println(glu.Warning(), err)
		return ""
	}

	return filepath.Dir(path)
}

func NormalizePath(path string) string {
	path = filepath.FromSlash(path)

	return filepath.Clean(path)
}

func GetFilesNameInDir(path string) (filenames []string) {
	files, err := os.ReadDir(path)
	if err != nil { // fallback
		log.Printf(glu.Warning()+"failed to read path %v: %v", path, err)
		return filenames
	}

	for _, file := range files {
		filenames = append(filenames, file.Name())
	}

	return filenames
}

func GetFilesNameInEmbedFSDir(fs *embed.FS, path string) (filenames []string) {
	files, err := fs.ReadDir(path)
	if err != nil { // fallback
		log.Printf(glu.Warning()+"failed to read path %v: %v", path, err)
		return filenames
	}

	for _, file := range files {
		filenames = append(filenames, file.Name())
	}

	return filenames
}

func GetLastModifiedFile(path string) string {
	files, err := os.ReadDir(path)
	if err != nil { // fallback
		log.Printf(glu.Warning()+"failed to read path %v: %v", path, err)
		return ""
	}

	var mostRecentFile string
	var mostRecentFileTime int64

	for _, file := range files {
		info, err := file.Info()
		if err != nil {
			log.Println(glu.Warning()+"failed to read file info:", err)
			continue
		}

		if info.ModTime().Unix() > mostRecentFileTime {
			mostRecentFileTime = info.ModTime().Unix()
			mostRecentFile = file.Name()
		}
	}

	return mostRecentFile
}

func GetDefaultScreenshotsPath(homeDir string) string {
	var relativePath string = filepath.Join("Documents", "Escape from Tarkov", "Screenshots")
	var defaultPath string = filepath.Join(homeDir, relativePath)

	if runtime.GOOS != "linux" {
		return defaultPath
	}

	var patterns []string = []string{
		defaultPath,
		filepath.Join(homeDir, ".local", "share", "Steam", "steamapps", "compatdata", "*", "pfx", "drive_c", "users", "steamuser", relativePath),
		filepath.Join(homeDir, ".wine", "drive_c", "users", "*", relativePath),
	}

	for _, pattern := range patterns {
		matches, err := filepath.Glob(pattern)
		if err == nil && len(matches) > 0 {
			return matches[0]
		}
	}

	return defaultPath
}

// wails disables DMA-BUF whenever the nvidia module is loaded, which makes hybrid laptops render very slowly
func RestoreGPUFrameSharing() {
	const variable string = "WEBKIT_DISABLE_DMABUF_RENDERER"

	environ, err := os.ReadFile("/proc/self/environ")
	if err != nil || strings.Contains("\x00"+string(environ), "\x00"+variable+"=") { // set by the user
		return
	}

	bootFiles, err := filepath.Glob("/sys/class/drm/card*/device/boot_vga")
	if err != nil {
		return
	}

	for _, bootFile := range bootFiles {
		isBoot, err := os.ReadFile(bootFile)
		if err != nil || strings.TrimSpace(string(isBoot)) != "1" {
			continue
		}

		vendor, err := os.ReadFile(filepath.Join(filepath.Dir(bootFile), "vendor"))
		if err == nil && strings.TrimSpace(string(vendor)) != "0x10de" { // 0x10de is nvidia
			log.Println(glu.Info() + "nvidia is not the display GPU, keeping DMA-BUF rendering")
			os.Unsetenv(variable)
		}
	}
}

// WebKitGTK's accelerated compositing draws stale frames while the map is zoomed
func DisableWebKitCompositing() {
	const variable string = "WEBKIT_DISABLE_COMPOSITING_MODE"

	if _, isSet := os.LookupEnv(variable); !isSet {
		os.Setenv(variable, "1")
	}
}

func OpenURL(url string) {
	err := browser.OpenURL(url)
	if err != nil {
		log.Println(glu.Fatal()+"error opening browser:", err)
	}
}

func OpenExplorer(path string) error {
	var opener string

	switch runtime.GOOS {
	case "windows":
		opener = "explorer"
	case "darwin":
		opener = "open"
	default:
		opener = "xdg-open"
	}

	var cmd *exec.Cmd = exec.Command(opener, path)

	err := cmd.Start()
	if err != nil {
		log.Println(glu.Warning()+"error opening folder:", err)
		return err
	}

	go cmd.Wait()

	return nil
}

func BackupFile(path string) {
	var backupPath string = path + ".bak"

	err := os.Rename(path, backupPath)
	if err != nil {
		log.Printf(glu.Warning()+"failed to back up %s: %v", path, err)
		return
	}

	log.Printf(glu.Warning()+"unreadable file kept as %s", backupPath)
}

func DeleteFile(path string) {
	if path == "" {
		log.Println(glu.Warning() + "an empty path was given")
		return
	}

	err := os.Remove(path)
	if err != nil {
		// If the file doesn't exist, os.Remove returns an error.
		// We check if it's a "not found" error to ignore it.
		if !os.IsNotExist(err) {
			log.Printf(glu.Warning()+"error deleting file %s: %v", path, err)
		}
		return
	}

	log.Printf(glu.Info()+"file deleted successfully: %s", path)
}

func DeletePath(path string) {
	if path == "" {
		log.Println(glu.Warning() + "an empty path was given")
		return
	}

	// RemoveAll handles both files and directories (recursively)
	// If the path doesn't exist, it returns nil (no error), so it's very "safe"
	err := os.RemoveAll(path)

	if err != nil {
		log.Printf(glu.Warning()+"error deleting %s: %v", path, err)
		return
	}

	log.Printf(glu.Info()+"path deleted successfully: %s", path)
}
