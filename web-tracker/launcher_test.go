package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestResolveListenAddr(t *testing.T) {
	if got := resolveListenAddr("", false); got != "127.0.0.1:17321" {
		t.Errorf("resolveListenAddr(empty, false) = %q; want 127.0.0.1:17321", got)
	}
	if got := resolveListenAddr("", true); got != "0.0.0.0:17321" {
		t.Errorf("resolveListenAddr(empty, true) = %q; want 0.0.0.0:17321", got)
	}
	if got := resolveListenAddr("127.0.0.1:9999", true); got != "127.0.0.1:9999" {
		t.Errorf("explicit listen was overridden: %q", got)
	}
}

func TestRegularUIResolution(t *testing.T) {
	dir := t.TempDir()
	parent := filepath.Dir(dir)
	_ = parent
	exeDir := filepath.Join(dir, "app")
	exe := filepath.Join(exeDir, regularUIExe)
	if err := os.MkdirAll(exeDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(exe, []byte("stub"), 0o755); err != nil {
		t.Fatal(err)
	}
	// Self-file must never be launched.
	if _, err := resolveRegularUI([]string{exe}, exe); err == nil {
		t.Fatal("resolveRegularUI accepted the wrapper binary as the regular UI")
	}
	got, err := resolveRegularUI([]string{exe}, filepath.Join(dir, "wrapper.exe"))
	if err != nil {
		t.Fatalf("resolveRegularUI: %v", err)
	}
	if got != exe {
		t.Fatalf("resolveRegularUI = %q; want %q", got, exe)
	}

	// Parent-folder lookup works for a binary built inside web-tracker/.
	repo := filepath.Join(dir, "repo")
	web := filepath.Join(repo, "web-tracker")
	if err := os.MkdirAll(web, 0o755); err != nil {
		t.Fatal(err)
	}
	rootExe := filepath.Join(repo, regularUIExe)
	if err := os.WriteFile(rootExe, []byte("stub"), 0o755); err != nil {
		t.Fatal(err)
	}
	candidates := regularUICandidates(web, dir)
	if len(candidates) == 0 {
		t.Fatal("no regular UI candidates")
	}
	found, err := resolveRegularUI(candidates, filepath.Join(web, "tmt.exe"))
	if err != nil {
		t.Fatalf("resolve parent regular UI: %v", err)
	}
	if found != rootExe {
		t.Fatalf("parent lookup = %q; want %q", found, rootExe)
	}
}

func TestLaunchRegularUIOnNonWindows(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("non-Windows test")
	}
	if err := launchRegularUI(); err == nil {
		t.Fatal("launchRegularUI succeeded on non-Windows; want error")
	}
}

func TestInitialEventsSnapshot(t *testing.T) {
	app, err := NewApp(t.TempDir(), "")
	if err != nil {
		t.Fatalf("NewApp: %v", err)
	}
	if err := app.bindChangeMap("woods"); err != nil {
		t.Fatal(err)
	}
	events := app.initialEvents()
	if len(events) < 2 {
		t.Fatalf("initialEvents returned %d events; want at least map and player events", len(events))
	}
	names := map[string]bool{}
	for _, raw := range events {
		var ev wailsEvent
		if err := json.Unmarshal(raw, &ev); err != nil {
			t.Fatalf("unmarshal event: %v", err)
		}
		names[ev.Name] = true
	}
	if !names["tmt:map:map-change"] || !names["tmt:map:player-change"] {
		t.Fatalf("initialEvents names = %v; want map-change and player-change", names)
	}
}
