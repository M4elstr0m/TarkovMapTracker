package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// Watcher polls the screenshots directory for new Tarkov screenshots. Polling
// (rather than fsnotify) works on local disks, SMB/NFS mounts, Wine prefixes
// and Windows without platform-specific code.
type Watcher struct {
	app         *App
	poll        time.Duration
	push        *Pusher
	lastDir     string
	lastKey     string
	lastInvalid string
	lastErr     string
}

func NewWatcher(app *App, poll time.Duration, push *Pusher) *Watcher {
	if poll <= 0 {
		poll = 250 * time.Millisecond
	}
	return &Watcher{app: app, poll: poll, push: push}
}

func (w *Watcher) Run(ctx context.Context) {
	ticker := time.NewTicker(w.poll)
	defer ticker.Stop()
	w.scan()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			w.scan()
		}
	}
}

func (w *Watcher) logErrOnce(msg string) {
	if msg == w.lastErr {
		return
	}
	w.lastErr = msg
	log.Print(msg)
}

func (w *Watcher) clearErr() {
	w.lastErr = ""
}

type fileCandidate struct {
	name string
	mod  time.Time
	size int64
}

func (w *Watcher) scan() {
	cfg := w.app.Config()
	cfgPath := cfg.ScreenshotsPath
	if strings.TrimSpace(cfgPath) == "" {
		w.lastDir, w.lastKey, w.lastInvalid = "", "", ""
		w.logErrOnce("screenshots folder not configured; set it in Settings, pass --watch, or push from Windows with --push")
		return
	}

	dir, err := resolveScreenshotsDir(cfgPath)
	if err != nil {
		w.lastDir, w.lastKey, w.lastInvalid = "", "", ""
		w.logErrOnce(fmt.Sprintf("screenshots folder %q unavailable: %v", cfgPath, err))
		return
	}
	if dir != w.lastDir {
		w.lastDir, w.lastKey, w.lastInvalid = dir, "", ""
		log.Printf("watching screenshots in %s", dir)
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		w.logErrOnce(fmt.Sprintf("read screenshots folder %q: %v", dir, err))
		return
	}

	cands := make([]fileCandidate, 0, len(entries))
	for _, ent := range entries {
		if ent.IsDir() || !strings.EqualFold(filepath.Ext(ent.Name()), ".png") {
			continue
		}
		info, err := ent.Info()
		if err != nil {
			continue
		}
		cands = append(cands, fileCandidate{name: ent.Name(), mod: info.ModTime(), size: info.Size()})
	}
	if len(cands) == 0 {
		w.clearErr()
		return
	}
	sort.Slice(cands, func(i, j int) bool {
		if !cands[i].mod.Equal(cands[j].mod) {
			return cands[i].mod.After(cands[j].mod)
		}
		return cands[i].name > cands[j].name
	})

	// Only a handful of the newest PNGs need to be inspected; a user may have
	// ordinary screenshots mixed into the same folder.
	limit := len(cands)
	if limit > 10 {
		limit = 10
	}
	for i := range limit {
		c := cands[i]
		key := fmt.Sprintf("%s|%d|%d", c.name, c.mod.UnixNano(), c.size)
		if key == w.lastKey {
			return
		}
		if i == 0 && key == w.lastInvalid {
			return
		}
		data, err := ParseScreenshotFilename(c.name)
		if err != nil {
			if i == 0 {
				w.lastInvalid = key
				log.Printf("ignoring non-screenshot PNG %q: %v", c.name, err)
			}
			continue
		}

		w.lastKey, w.lastInvalid = key, ""
		if err := w.app.ApplyScreenshot(data, ""); err != nil {
			log.Printf("apply screenshot %q: %v", c.name, err)
			return
		}
		w.clearErr()
		log.Printf("screenshot %s -> map=%s x=%.2f z=%.2f yaw=%.1f°", c.name, w.app.Config().CurrentMap, data.X, data.Z, data.YawDeg)
		if w.push != nil {
			w.push.Enqueue(c.name)
		}
		return
	}

	w.logErrOnce(fmt.Sprintf("no Tarkov screenshots found in %s", dir))
}

// resolveScreenshotsDir accepts either the Screenshots folder itself or its
// parent (Documents/Escape from Tarkov), which is what the upstream README uses.
func resolveScreenshotsDir(dir string) (string, error) {
	clean := filepath.Clean(dir)
	st, err := os.Stat(clean)
	if err != nil {
		return "", err
	}
	if !st.IsDir() {
		return "", fmt.Errorf("not a directory")
	}
	sub := filepath.Join(clean, "Screenshots")
	if st2, err := os.Stat(sub); err == nil && st2.IsDir() {
		return sub, nil
	}
	return clean, nil
}
