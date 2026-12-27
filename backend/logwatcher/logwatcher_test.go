package logwatcher

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestParseLogMapLine(t *testing.T) {
	cases := []struct {
		name string
		line string
		want string
		ok   bool
	}{
		{
			"pvP network create",
			`2026-12-16 09:46:20.412|1.3.5.1.49322|Debug|application|TRACE-NetworkGameCreate profileStatus: 'Profileid: 000000000000000000000001, Status: Busy, RaidMode: Online, Ip: 203.0.113.10, Port: 17005, Location: bigmap, Sid: xx, GameMode: deathmatch, shortId: ABC123'`,
			"customs", true,
		},
		{
			"location loaded interchange",
			`2026-12-16 09:46:20.412|Info|application|LocationLoaded Location: Interchange`,
			"interchange", true,
		},
		{
			"factory day alias",
			`TRACE-NetworkGameCreate Location: factory4_day, Sid: x`,
			"factory", true,
		},
		{
			"transit pve",
			`2026-12-16 09:46:20.412|Debug|application|[Transit] Flag:Common, RaidId:abc, Count:0, Locations:bigmap ->`,
			"customs", true,
		},
		{
			"transit multi last wins",
			`2026-12-16 09:46:20.412|Debug|application|[Transit] Flag:Common, RaidId:abc, Count:0, Locations:bigmap -> lighthouse`,
			"lighthouse", true,
		},
		{
			"transit with trailing fields",
			`2026-12-16 09:46:20.412|Debug|application|[Transit] Flag:Common, RaidId:abc, Count:0, Locations:bigmap -> shoreline, Extra: value`,
			"shoreline", true,
		},
		{
			"unknown map ignored",
			`TRACE-NetworkGameCreate Location: arena_unknown, Sid: x`,
			"", false,
		},
		{
			"generic Location line",
			`2026-12-16 09:46:20.412|Info|application|Something else Location: woods`,
			"woods", true,
		},
		{
			"non-map Location ignored",
			`2026-12-16 09:46:20.412|Info|application|Something else Location: unknown_place`,
			"", false,
		},
	}
	for _, tc := range cases {
		got, ok := parseLogMapLine(tc.line)
		if tc.ok != ok || got != tc.want {
			t.Errorf("%s: parseLogMapLine = (%q, %v); want (%q, %v)", tc.name, got, ok, tc.want, tc.ok)
		}
	}
}

func TestFindRotatedApplicationLogAndDiscovery(t *testing.T) {
	root := t.TempDir()
	logDir := filepath.Join(root, "log_2026.12.25_09-00-00_test")
	if err := os.MkdirAll(logDir, 0o755); err != nil {
		t.Fatal(err)
	}
	oldFile := filepath.Join(logDir, "application.log")
	newerFile := filepath.Join(logDir, "application_000.log")
	if err := os.WriteFile(oldFile, []byte("old\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(newerFile, []byte("new\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	oldTime := time.Now().Add(-time.Minute)
	if err := os.Chtimes(oldFile, oldTime, oldTime); err != nil {
		t.Fatal(err)
	}
	got, err := findApplicationLog(root)
	if err != nil {
		t.Fatalf("findApplicationLog: %v", err)
	}
	if got != newerFile {
		t.Fatalf("findApplicationLog = %q; want %q", got, newerFile)
	}
	t.Setenv("TARKOV_LOGS_PATH", root)
	if discovered := discoverLogsPath(); discovered != root {
		t.Fatalf("discoverLogsPath = %q; want %q", discovered, root)
	}
}

func TestLatestApplicationLogWithTarkovPrefix(t *testing.T) {
	dir := t.TempDir()
	appLog := filepath.Join(dir, "2026.12.25_7-47-45_1.3.5.1.49322 application_000.log")
	other := filepath.Join(dir, "2026.12.25_7-47-45_1.3.5.1.49322 files-checker_000.log")
	if err := os.WriteFile(appLog, []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(other, []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	got, ok := newestApplicationLog(dir)
	if !ok || got != appLog {
		t.Fatalf("newestApplicationLog = (%q, %v); want (%q, true)", got, ok, appLog)
	}
}

func TestFindApplicationLogPicksNewestSessionByTime(t *testing.T) {
	root := t.TempDir()
	// Tarkov folder timestamps are not zero-padded; lexicographic ordering would
	// put "7-47-45" after "10-00-00" on the same day.
	oldDir := filepath.Join(root, "log_2026.12.25_7-47-45_1.3.5.1.49322")
	newDir := filepath.Join(root, "log_2026.12.25_10-00-00_1.3.5.1.49322")
	for _, dir := range []string{oldDir, newDir} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	oldFile := filepath.Join(oldDir, "application.log")
	newFile := filepath.Join(newDir, "application.log")
	if err := os.WriteFile(oldFile, []byte("old\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(newFile, []byte("new\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	oldTime := time.Now().Add(-time.Minute)
	if err := os.Chtimes(oldFile, oldTime, oldTime); err != nil {
		t.Fatal(err)
	}
	got, err := findApplicationLog(root)
	if err != nil {
		t.Fatalf("findApplicationLog: %v", err)
	}
	if got != newFile {
		t.Fatalf("findApplicationLog = %q; want %q", got, newFile)
	}
	// Passing the exact session folder given in the Windows log report must work.
	got, err = findApplicationLog(oldDir)
	if err != nil {
		t.Fatalf("findApplicationLog(session): %v", err)
	}
	if got != oldFile {
		t.Fatalf("findApplicationLog(session) = %q; want %q", got, oldFile)
	}
}

func TestLogWatcherReportsMapChanges(t *testing.T) {
	root := t.TempDir()
	logDir := filepath.Join(root, "log_2026.12.25_07-00-00_0.16.8.1.38114")
	if err := os.MkdirAll(logDir, 0o755); err != nil {
		t.Fatal(err)
	}
	logPath := filepath.Join(logDir, "application.log")
	first := "2026-12-25 07:00:01.000|Debug|application|TRACE-NetworkGameCreate profileStatus: 'Status: Busy, Location: bigmap, shortId: ABC123'\n"
	if err := os.WriteFile(logPath, []byte(first), 0o644); err != nil {
		t.Fatal(err)
	}

	var changes []string
	lw := New(root, time.Millisecond, func(mapName string) {
		changes = append(changes, mapName)
	})
	lw.scan()
	if len(changes) != 1 || changes[0] != "customs" {
		t.Fatalf("after startup log scan changes = %v; want [customs]", changes)
	}

	second := "2026-12-25 07:01:01.000|Debug|application|[Transit] Flag:Common, RaidId:abc, Count:0, Locations:bigmap -> woods\n"
	f, err := os.OpenFile(logPath, os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.WriteString(second); err != nil {
		t.Fatal(err)
	}
	_ = f.Close()

	lw.scan()
	if len(changes) != 2 || changes[1] != "woods" {
		t.Fatalf("after appended transit line changes = %v; want [customs woods]", changes)
	}
}
