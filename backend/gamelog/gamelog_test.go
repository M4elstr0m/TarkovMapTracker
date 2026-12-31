package gamelog

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func line(at, scene string) string {
	return at + ".000|1.4.0.0.49581|Info|application|scene preset path:maps/" + scene + ".bundle rcid:x.asset\r\n"
}

func appendTo(t *testing.T, path, text string) {
	t.Helper()
	os.MkdirAll(filepath.Dir(path), 0755)

	file, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	file.WriteString(text)
}

func TestFollower(t *testing.T) {
	logs := t.TempDir()
	older := filepath.Join(logs, "log_2026.12.27_9-02-11_1.0", "2026.12.27_9-02-11_1.0 application_000.log")
	newer := filepath.Join(logs, "log_2026.12.27_14-42-16_1.0", "2026.12.27_14-42-16_1.0 application_000.log")
	now := time.Date(2026, 12, 27, 18, 0, 0, 0, time.Local)

	appendTo(t, older, line("2026-12-27 09:10:00", "woods_preset"))
	appendTo(t, newer, line("2026-12-27 15:11:13", "factory_day_preset"))

	var follower Follower
	expect := func(want string) {
		t.Helper()
		raid, ok := follower.Next(logs, now)
		got := raid.Map
		if got != want || ok != (want != "") {
			t.Fatalf("got %q %v, want %q", got, ok, want)
		}
	}

	expect("") // the raid in the log is long over

	appendTo(t, newer, line("2026-12-27 18:00:01", "city_preset"))
	expect("streets")
	expect("")

	half := line("2026-12-27 18:30:00", "shopping_mall")
	appendTo(t, newer, half[:40])
	expect("")
	appendTo(t, newer, half[40:])
	expect("interchange")

	appendTo(t, newer, line("2026-12-27 18:40:00", "icebreaker"))
	if raid, ok := follower.Next(logs, now); !ok || raid.Map != "" {
		t.Fatalf("unsupported map: got %v %v", raid, ok)
	}

	next := filepath.Join(logs, "log_2026.12.28_8-00-00_1.0", "2026.12.28_8-00-00_1.0 application_000.log")
	appendTo(t, next, line("2026-12-28 08:01:00", "customs_preset")+line("2026-12-28 08:30:00", "woods_preset"))
	expect("woods")
}

func TestCatchUpRecentRaid(t *testing.T) {
	logs := t.TempDir()
	path := filepath.Join(logs, "log_2026.12.27_14-42-16_1.0", "application_000.log")
	appendTo(t, path, line("2026-12-27 15:11:13", "rezerv_base_preset"))

	var follower Follower
	got, ok := follower.Next(logs, time.Date(2026, 12, 27, 15, 30, 0, 0, time.Local))
	if !ok || got.Map != "reserve" {
		t.Fatalf("got %q %v", got, ok)
	}
}

func TestResolveFromInstallFolder(t *testing.T) {
	install := t.TempDir()
	logs := filepath.Join(install, "build", "Logs")
	os.MkdirAll(filepath.Join(logs, "log_2026.12.27_14-42-16_1.0"), 0755)

	for _, path := range []string{install, logs, filepath.Join(logs, "log_2026.12.27_14-42-16_1.0")} {
		if got := Resolve(path); got != logs {
			t.Fatalf("Resolve(%q) = %q", path, got)
		}
	}
	if got := Resolve(t.TempDir()); got != "" {
		t.Fatalf("empty folder resolved to %q", got)
	}
}

func TestSteamLibraries(t *testing.T) {
	steam, library := t.TempDir(), t.TempDir()
	quoted := strings.ReplaceAll(library, `\`, `\\`)
	appendTo(t, filepath.Join(steam, "steamapps", "libraryfolders.vdf"), "\"0\"\n{\n\t\"path\"\t\t\""+quoted+"\"\n}\n")
	appendTo(t, filepath.Join(library, "steamapps", "appmanifest_3932890.acf"), "\t\"installdir\"\t\t\"Escape From Tarkov\"\n")

	got := steamLibraries([]string{steam})
	if !slices.Equal(got, []string{steam, library}) {
		t.Fatalf("got %q", got)
	}

	want := filepath.Join(library, "steamapps", "common", "Escape From Tarkov")
	if path := steamInstall(library); path != want {
		t.Fatalf("got %q", path)
	}
}
