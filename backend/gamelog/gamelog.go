package gamelog

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

const (
	sessionPrefix     string = "log_"
	sessionTimeLayout string = "2006.01.02_15-04-05"
	lineTimeLayout    string = "2006-01-02 15:04:05"

	// an older raid found while catching up is over, the map on display stays
	catchUpWindow time.Duration = time.Hour
)

var scenePreset = regexp.MustCompile(`(?m)^(\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2})[^\n]*\|scene preset path:maps/([A-Za-z0-9_]+)\.bundle`)

var mapsByScene = map[string]string{
	"customs_preset":         "customs",
	"factory_day_preset":     "factory",
	"factory_night_preset":   "factory",
	"sandbox_preset":         "groundzero",
	"sandbox_high_preset":    "groundzero",
	"sandbox_start_preset":   "groundzero",
	"shopping_mall":          "interchange",
	"laboratory_preset":      "labs",
	"laboratory_dark_preset": "labs",
	"labyrinth_preset":       "labyrinth",
	"lighthouse_preset":      "lighthouse",
	"rezerv_base_preset":     "reserve",
	"shoreline_preset":       "shoreline",
	"city_preset":            "streets",
	"terminal_preset":        "terminal",
	"woods_preset":           "woods",
}

// Follower reads what the game appends to its application log
type Follower struct {
	file     string
	offset   int64
	isCaught bool
}

type Raid struct {
	Map string // empty when the app has no such map
	At  time.Time
}

// Next returns the latest raid announced since the previous call
func (f *Follower) Next(logsDir string, now time.Time) (raid Raid, ok bool) {
	file := latestLog(logsDir)
	if file == "" {
		return Raid{}, false
	}

	if file != f.file {
		f.file, f.offset = file, 0
	}

	for _, match := range scenePreset.FindAllSubmatch(f.readLines(), -1) {
		at, err := time.ParseInLocation(lineTimeLayout, string(match[1]), now.Location())
		if err != nil || (!f.isCaught && now.Sub(at) > catchUpWindow) {
			continue
		}

		raid, ok = Raid{Map: mapsByScene[string(match[2])], At: at}, true
	}

	f.isCaught = true

	return raid, ok
}

// only whole lines are consumed, the game may be halfway through writing one
func (f *Follower) readLines() []byte {
	file, err := os.Open(f.file)
	if err != nil {
		return nil
	}
	defer file.Close()

	info, err := file.Stat()
	if err != nil {
		return nil
	}
	if info.Size() < f.offset {
		f.offset = 0
	}
	if info.Size() == f.offset {
		return nil
	}

	data, err := io.ReadAll(io.NewSectionReader(file, f.offset, info.Size()-f.offset))
	if err != nil {
		return nil
	}

	complete := data[:bytes.LastIndexByte(data, '\n')+1]
	f.offset += int64(len(complete))

	return complete
}

// latestSession returns the folder of the most recent game launch
func latestSession(logsDir string) (path string, startedAt time.Time) {
	entries, err := os.ReadDir(logsDir)
	if err != nil {
		return "", time.Time{}
	}

	for _, entry := range entries {
		name, found := strings.CutPrefix(entry.Name(), sessionPrefix)
		if !found || !entry.IsDir() || len(name) < len(sessionTimeLayout)-1 {
			continue
		}

		parts := strings.SplitN(name, "_", 3)
		if len(parts) < 2 {
			continue
		}

		at, err := time.Parse(sessionTimeLayout, parts[0]+"_"+parts[1])
		if err == nil && at.After(startedAt) {
			path, startedAt = filepath.Join(logsDir, entry.Name()), at
		}
	}

	return path, startedAt
}

func latestLog(logsDir string) string {
	session, _ := latestSession(logsDir)
	if session == "" {
		return ""
	}

	entries, err := os.ReadDir(session)
	if err != nil {
		return ""
	}

	var latest string
	for _, entry := range entries {
		name := entry.Name()
		if strings.Contains(name, "application") && strings.HasSuffix(name, ".log") {
			latest = filepath.Join(session, name) // entries are sorted, rotated files come last
		}
	}

	return latest
}
