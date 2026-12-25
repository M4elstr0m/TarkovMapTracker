package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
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
	discovered string
	nextProbe  time.Time
}

func NewLogWatcher(app *App, root string, poll time.Duration, push *Pusher) *LogWatcher {
	if poll <= 0 {
		poll = 250 * time.Millisecond
	}
	return &LogWatcher{app: app, root: strings.TrimSpace(root), poll: poll, push: push}
}

// discoverLogsPath locates Tarkov's Logs folder the same way other companion
// tools do: environment override, Windows Uninstall registry InstallLocation,
// AppData/Documents, standard Battlestate install paths and fixed drives.
func discoverLogsPath() string {
	if env := strings.TrimSpace(os.Getenv("TARKOV_LOGS_PATH")); env != "" {
		if existingDir(env) {
			return env
		}
	}
	if runtime.GOOS != "windows" {
		return ""
	}
	candidates := make([]string, 0, 40)
	seen := map[string]bool{}
	add := func(p string) {
		p = strings.TrimSpace(p)
		if p == "" {
			return
		}
		key := strings.ToLower(filepath.Clean(p))
		if !seen[key] {
			seen[key] = true
			candidates = append(candidates, p)
		}
	}
	for _, install := range windowsInstallLocations() {
		add(filepath.Join(install, "Logs"))
		if folder, ok := existingLogsFolder(install); ok {
			add(folder)
		}
	}
	local := os.Getenv("LOCALAPPDATA")
	if local == "" {
		local, _ = os.UserCacheDir()
	}
	if local != "" {
		add(filepath.Join(local, "Battlestate Games", "EFT", "Logs"))
		add(filepath.Join(local, "Battlestate Games", "EscapeFromTarkov", "Logs"))
		add(filepath.Join(local, "Battlestate Games", "Escape from Tarkov", "Logs"))
	}
	home, _ := os.UserHomeDir()
	if home != "" {
		add(filepath.Join(home, "Documents", "Battlestate Games", "EscapeFromTarkov", "Logs"))
		add(filepath.Join(home, "Documents", "Battlestate Games", "Escape from Tarkov", "Logs"))
	}
	for _, root := range []string{
		`C:\Battlestate Games\Escape from Tarkov\Logs`,
		`C:\Battlestate Games\EscapeFromTarkov\Logs`,
		`C:\Battlestate Games\EFT\Logs`,
		`C:\Battlestate Games\Escape from Tarkov\build\Logs`,
		`C:\Games\Escape from Tarkov\Logs`,
		`C:\Games\EscapeFromTarkov\Logs`,
		`C:\Program Files\Battlestate Games\EscapeFromTarkov\Logs`,
		`C:\Program Files\Battlestate Games\Escape from Tarkov\Logs`,
		`C:\Program Files (x86)\Battlestate Games\EscapeFromTarkov\Logs`,
		`C:\Program Files (x86)\Battlestate Games\Escape from Tarkov\Logs`,
		`C:\Program Files (x86)\Steam\steamapps\common\Escape from Tarkov\Logs`,
		`C:\Program Files (x86)\Steam\steamapps\common\Escape from Tarkov\build\Logs`,
		`C:\Program Files (x86)\Steam\steamapps\common\EscapeFromTarkov\Logs`,
	} {
		add(root)
	}
	oneDrive := strings.TrimSpace(os.Getenv("OneDrive"))
	if oneDrive != "" {
		add(filepath.Join(oneDrive, "Documents", "Escape from Tarkov", "Logs"))
		add(filepath.Join(oneDrive, "Documents", "Battlestate Games", "EscapeFromTarkov", "Logs"))
	}
	for c := 'D'; c <= 'Z'; c++ {
		add(fmt.Sprintf(`%c:\Battlestate Games\Escape from Tarkov\Logs`, c))
		add(fmt.Sprintf(`%c:\Battlestate Games\EscapeFromTarkov\Logs`, c))
		add(fmt.Sprintf(`%c:\Battlestate Games\EFT\Logs`, c))
		add(fmt.Sprintf(`%c:\Escape from Tarkov\Logs`, c))
		add(fmt.Sprintf(`%c:\EFT\Logs`, c))
		add(fmt.Sprintf(`%c:\Games\Escape from Tarkov\Logs`, c))
		add(fmt.Sprintf(`%c:\Games\EscapeFromTarkov\Logs`, c))
		add(fmt.Sprintf(`%c:\SteamLibrary\steamapps\common\Escape from Tarkov\Logs`, c))
		add(fmt.Sprintf(`%c:\SteamLibrary\steamapps\common\Escape from Tarkov\build\Logs`, c))
		add(fmt.Sprintf(`%c:\Program Files (x86)\Steam\steamapps\common\Escape from Tarkov\Logs`, c))
	}
	for _, candidate := range candidates {
		if existingDir(candidate) {
			return candidate
		}
	}
	if running := runningGameLogsPath(); running != "" {
		return running
	}
	return ""
}

// runningGameLogsPath derives the Logs folder from the running game process
// when the game was installed to a non-standard drive/folder.
func runningGameLogsPath() string {
	if runtime.GOOS != "windows" {
		return ""
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	raw, err := exec.CommandContext(ctx, "powershell", "-NoProfile", "-NonInteractive", "-WindowStyle", "Hidden", "-Command",
		`(Get-Process -Name EscapeFromTarkov -ErrorAction SilentlyContinue | Select-Object -First 1).Path`).Output()
	if err != nil {
		return ""
	}
	exe := strings.TrimSpace(string(raw))
	if exe == "" {
		return ""
	}
	base := filepath.Dir(exe)
	for _, rel := range []string{"Logs", filepath.Join("build", "Logs"), filepath.Join("..", "Logs")} {
		candidate := filepath.Clean(filepath.Join(base, rel))
		if existingDir(candidate) {
			return candidate
		}
	}
	return ""
}

func existingDir(path string) bool {
	fi, err := os.Stat(strings.TrimSpace(path))
	return err == nil && fi.IsDir()
}

func existingLogsFolder(install string) (string, bool) {
	install = strings.TrimSpace(install)
	if install == "" {
		return "", false
	}
	candidate := filepath.Join(install, "Logs")
	if existingDir(candidate) {
		return candidate, true
	}
	return "", false
}

func windowsInstallLocations() []string {
	if runtime.GOOS != "windows" {
		return nil
	}
	keys := []string{
		`HKLM\SOFTWARE\WOW6432Node\Microsoft\Windows\CurrentVersion\Uninstall\EscapeFromTarkov`,
		`HKLM\SOFTWARE\Microsoft\Windows\CurrentVersion\Uninstall\EscapeFromTarkov`,
	}
	out := make([]string, 0, 2)
	for _, key := range keys {
		raw, err := exec.Command("reg", "query", key, "/v", "InstallLocation").Output()
		if err != nil {
			continue
		}
		for _, line := range strings.Split(string(raw), "\n") {
			idx := strings.Index(line, "REG_SZ")
			if idx < 0 {
				continue
			}
			val := strings.TrimSpace(line[idx+len("REG_SZ"):])
			val = strings.Trim(val, `"`)
			if val != "" {
				out = append(out, val)
			}
		}
	}
	return out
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

func (l *LogWatcher) logsRoot() string {
	if l.root != "" {
		return l.root
	}
	if l.discovered != "" {
		return l.discovered
	}
	if time.Now().Before(l.nextProbe) {
		return ""
	}
	l.nextProbe = time.Now().Add(2 * time.Second)
	l.discovered = discoverLogsPath()
	return l.discovered
}

func (l *LogWatcher) scan() {
	root := l.logsRoot()
	if root == "" {
		l.status("map auto-detection: Tarkov Logs folder not found yet (checked registry, AppData, Documents, Battlestate/Steam paths; use --logs or TARKOV_LOGS_PATH to override)")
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
	if file, _, ok := latestApplicationLog(root); ok {
		return file, nil
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		return "", err
	}
	var best string
	var bestMod time.Time
	for _, ent := range entries {
		if !ent.IsDir() {
			continue
		}
		file, mod, ok := latestApplicationLog(filepath.Join(root, ent.Name()))
		if !ok {
			continue
		}
		if best == "" || mod.After(bestMod) {
			best, bestMod = file, mod
		}
	}
	if best != "" {
		return best, nil
	}
	return "", fmt.Errorf("no application*.log found")
}

func newestApplicationLog(dir string) (string, bool) {
	file, _, ok := latestApplicationLog(dir)
	return file, ok
}

func latestApplicationLog(dir string) (string, time.Time, bool) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", time.Time{}, false
	}
	var best string
	var bestMod time.Time
	for _, ent := range entries {
		if ent.IsDir() {
			continue
		}
		name := strings.ToLower(ent.Name())
		if !strings.HasPrefix(name, "application") || !strings.HasSuffix(name, ".log") {
			continue
		}
		info, err := ent.Info()
		if err != nil {
			continue
		}
		full := filepath.Join(dir, ent.Name())
		if best == "" || info.ModTime().After(bestMod) {
			best, bestMod = full, info.ModTime()
		}
	}
	return best, bestMod, best != ""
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
	const tailBytes = 4 << 20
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
// Like other companion tools, any Location: value in application.log is
// considered; map aliases constrain false positives to known location IDs.
func parseLogMapLine(line string) (string, bool) {
	if m := logLocationRe.FindStringSubmatch(line); len(m) > 1 {
		if key, ok := resolveLogMap(m[1]); ok {
			return key, true
		}
	}
	if strings.Contains(line, "Locations:") {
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
