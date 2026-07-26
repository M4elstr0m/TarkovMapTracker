package utils

import (
	"embed"
	"log"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"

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
		info, _ := file.Info()

		if info.ModTime().Unix() > mostRecentFileTime {
			mostRecentFileTime = info.ModTime().Unix()
			mostRecentFile = file.Name()
		}
	}

	return mostRecentFile
}

func OpenURL(url string) {
	err := browser.OpenURL(url)
	if err != nil {
		log.Println(glu.Fatal()+"error opening browser:", err)
	}
}

func OpenExplorer(path string) error {
	var cmd *exec.Cmd = exec.Command("explorer", path)

	return cmd.Run()
}

func DeleteFile(path string) {
	if path == "" {
		log.Printf(glu.Warning(), "an empty path was given")
		return
	}

	err := os.Remove(path)
	if err != nil {
		// If the file doesn't exist, os.Remove returns an error.
		// We check if it's a "not found" error to ignore it.
		if !os.IsNotExist(err) {
			log.Printf(glu.Warning(), "error deleting file %s: %v", path, err)
		}
		return
	}

	log.Printf(glu.Info(), "file deleted successfully: %s", path)
}

func DeletePath(path string) {
	if path == "" {
		log.Printf(glu.Warning(), "an empty path was given")
		return
	}

	// RemoveAll handles both files and directories (recursively)
	// If the path doesn't exist, it returns nil (no error), so it's very "safe"
	err := os.RemoveAll(path)

	if err != nil {
		log.Printf(glu.Warning(), "error deleting %s: %v", path, err)
		return
	}

	log.Printf(glu.Info(), "path deleted successfully: %s", path)
}
