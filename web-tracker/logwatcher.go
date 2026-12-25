package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"time"
)

// LogWatcher tails Tarkov's application.log and switches the active map when
// the game reports a raid location. Tarkov writes the internal location ID on
// TRACE-NetworkGameCreate, LocationLoaded, and (for newer PvE raids) the
// [Transit] Locations line.
type LogWatcher struct {
	app        *App
	root       string
	poll       time.Duration
	push       *Pusher
	lastFile   string
	offset     int64
	partial    string
	lastMap    string
	lastStatus string
}

func NewLogWatcher(app *App, root string, poll time.Duration, push *Pusher) *LogWatcher {
	if poll <= 0 {
		poll = 250 * time.Millisecond
	}
	return &LogWatcher{app: app, root: strings.TrimSpace(root), poll: poll, push: push}
}

func defaultLogsPath() string {
	if runtime.GOOS != "windows" {
		return ""
	}
	cache, err := os.UserCacheDir()
	if err != nil || cache == "" {
		return ""
	}
	return filepath.Join(cache, "Battlestate Games", "EFT", "Logs")
}

func (l *LogWatcher) Run(ctx context.Context) {
	ticker := time.NewTicker(l.poll)
	defer ticker.Stop()
	l.scan()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			l.scan()
		}
	}
}

func (l *LogWatcher) status(msg string) {
	if msg == l.lastStatus {
		return
	}
	l.lastStatus = msg
	if msg != "" {
		log.Print(msg)
	}
}

func (l *LogWatcher) scan() {
	root := l.root
	if root == "" {
		root = defaultLogsPath()
	}
	if root == "" {
		l.status("map auto-detection: no Tarkov Logs path configured (use --logs or TARKOV_LOGS_PATH; automatic discovery is Windows-only)")
		return
	}
	file, err := findApplicationLog(root)
	if err != nil {
		l.lastFile, l.offset, l.partial = "", 0, ""
		l.status(fmt.Sprintf("map auto-detection: waiting for Tarkov logs in %s: %v", root, err))
		return
	}
	if file != l.lastFile {
		l.lastFile = file
		l.offset = 0
		l.partial = ""
		l.status(fmt.Sprintf("map auto-detection: watching %s", file))
		l.tailFile(file)
		return
	}
	l.readNew(file)
}

func findApplicationLog(root string) (string, error) {
	st, err := os.Stat(root)
	if err != nil {
		return "", err
	}
	if !st.IsDir() {
		return root, nil
	}
	direct := filepath.Join(root, "application.log")
	if fi, err := os.Stat(direct); err == nil && !fi.IsDir() {
		return direct, nil
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		return "", err
	}
	dirs := make([]os.DirEntry, 0, len(entries))
	for _, ent := range entries {
		if ent.IsDir() {
			dirs = append(dirs, ent)
		}
	}
	sort.SliceStable(dirs, func(i, j int) bool {
		// Tarkov log folder names start with log_YYYY.MM.DD_HH-MM-SS and sort
		// chronologically as strings; fall back to mod time on ties.
		if dirs[i].Name() != dirs[j].Name() {
			return dirs[i].Name() > dirs[j].Name()
		}
		ai, _ := dirs[i].Info()
		aj, _ := dirs[j].Info()
		return ai.ModTime().After(aj.ModTime())
	})
	for _, ent := range dirs {
		candidate := filepath.Join(root, ent.Name(), "application.log")
		if fi, err := os.Stat(candidate); err == nil && !fi.IsDir() {
			return candidate, nil
		}
	}
	return "", fmt.Errorf("no application.log found")
}

func (l *LogWatcher) tailFile(path string) {
	f, err := os.Open(path)
	if err != nil {
		l.status(fmt.Sprintf("map auto-detection: open %s: %v", path, err))
		return
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return
	}
	const tailBytes = 256 << 10
	start := info.Size() - tailBytes
	if start < 0 {
		start = 0
	}
	if _, err := f.Seek(start, io.SeekStart); err != nil {
		return
	}
	data, err := io.ReadAll(io.LimitReader(f, tailBytes+1))
	if err != nil {
		return
	}
	l.offset = start + int64(len(data))
	if start > 0 {
		if idx := strings.IndexByte(string(data), '\n'); idx >= 0 {
			data = data[idx+1:]
		} else {
			data = nil
		}
	}
	l.processLines(string(data), false)
}

func (l *LogWatcher) readNew(path string) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return
	}
	size := info.Size()
	if size < l.offset {
		// Log was truncated or rotated in place.
		l.offset = 0
		l.partial = ""
		l.tailFile(path)
		return
	}
	if size == l.offset {
		return
	}
	if _, err := f.Seek(l.offset, io.SeekStart); err != nil {
		return
	}
	data, err := io.ReadAll(io.LimitReader(f, 4<<20))
	if err != nil || len(data) == 0 {
		return
	}
	l.offset += int64(len(data))
	l.processLines(string(data), true)
}

func (l *LogWatcher) processLines(data string, keepPartial bool) {
	buf := l.partial + data
	lines := strings.Split(buf, "\n")
	if keepPartial && len(lines) > 0 {
		l.partial = lines[len(lines)-1]
		lines = lines[:len(lines)-1]
	} else {
		l.partial = ""
	}
	for _, line := range lines {
		l.handleLine(strings.TrimSpace(line))
	}
}

func (l *LogWatcher) handleLine(line string) {
	if line == "" {
		return
	}
	mapKey, ok := parseLogMapLine(line)
	if !ok || mapKey == l.lastMap {
		return
	}
	l.lastMap = mapKey
	if l.app.Config().CurrentMap != mapKey {
		if err := l.app.bindChangeMap(mapKey); err != nil {
			log.Printf("map auto-detection: apply %q: %v", mapKey, err)
			return
		}
	}
	log.Printf("map auto-detected from game log: %s", mapKey)
	if l.push != nil {
		l.push.EnqueueMap(mapKey)
	}
}

var (
	logLocationRe = regexp.MustCompile(`(?i)Location:\s*([A-Za-z0-9_.\-]+)`)
	logTransitRe  = regexp.MustCompile(`(?i)Locations:\s*([^\r\n]*)`)
)

var logMapAliases = map[string]string{
	"bigmap":         "customs",
	"customs":        "customs",
	"factory":        "factory",
	"factory_day":    "factory",
	"factory_night":  "factory",
	"factory4_day":   "factory",
	"factory4_night": "factory",
	"groundzero":     "groundzero",
	"ground-zero":    "groundzero",
	"sandbox":        "groundzero",
	"sandbox_high":   "groundzero",
	"interchange":    "interchange",
	"shopping_mall":  "interchange",
	"laboratory":     "labs",
	"the-lab":        "labs",
	"labs":           "labs",
	"labyrinth":      "labyrinth",
	"lighthouse":     "lighthouse",
	"rezervbase":     "reserve",
	"rezerv_base":    "reserve",
	"reserve":        "reserve",
	"shoreline":      "shoreline",
	"tarkovstreets":  "streets",
	"streets":        "streets",
	"city":           "streets",
	"terminal":       "terminal",
	"woods":          "woods",
}

func resolveLogMap(raw string) (string, bool) {
	raw = strings.ToLower(strings.TrimSpace(strings.Trim(raw, "',.;\"")))
	if raw == "" {
		return "", false
	}
	key, ok := logMapAliases[raw]
	return key, ok
}

// parseLogMapLine extracts a Tarkov map key from one application.log line.
func parseLogMapLine(line string) (string, bool) {
	if strings.Contains(line, "TRACE-NetworkGameCreate") || strings.Contains(line, "LocationLoaded") {
		if m := logLocationRe.FindStringSubmatch(line); len(m) > 1 {
			if key, ok := resolveLogMap(m[1]); ok {
				return key, true
			}
		}
	}
	if strings.Contains(line, "[Transit]") && strings.Contains(line, "Locations:") {
		if m := logTransitRe.FindStringSubmatch(line); len(m) > 1 {
			last := ""
			for _, part := range strings.Split(m[1], "->") {
				fields := strings.Fields(part)
				if len(fields) == 0 {
					continue
				}
				token := strings.Trim(fields[0], "',.;\"")
				if token != "" {
					last = token
				}
			}
			if key, ok := resolveLogMap(last); ok {
				return key, true
			}
		}
	}
	return "", false
}
