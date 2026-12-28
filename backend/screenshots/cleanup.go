package screenshots

import (
	"log"
	"os"
	"path/filepath"
	"regexp"

	glu "github.com/M4elstr0m/go-logging-utils"
)

// deleting is permanent, so only files named the way Tarkov names them qualify
var tarkovScreenshot = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}\[\d{2}-\d{2}\].*\.png$`)

func DeleteAll(path string) (deleted int) {
	files, err := os.ReadDir(path)
	if err != nil {
		log.Println(glu.Warning()+"failed to read screenshots folder:", err)
		return 0
	}

	for _, file := range files {
		if !file.Type().IsRegular() || !tarkovScreenshot.MatchString(file.Name()) {
			continue
		}

		if err := os.Remove(filepath.Join(path, file.Name())); err != nil {
			log.Println(glu.Warning()+"failed to delete screenshot:", err)
			continue
		}
		deleted++
	}

	log.Printf(glu.Info()+"deleted %d screenshots", deleted)

	return deleted
}
