package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

const regularUIExe = "TarkovMapTracker.exe"

func regularUICandidates(exeDir, cwd string) []string {
	out := make([]string, 0, 4)
	seen := map[string]bool{}
	add := func(p string) {
		p = strings.TrimSpace(p)
		if p == "" {
			return
		}
		clean := filepath.Clean(p)
		if !seen[clean] {
			seen[clean] = true
			out = append(out, clean)
		}
	}
	if env := strings.TrimSpace(os.Getenv("TARKOV_MAP_TRACKER_EXE")); env != "" {
		add(env)
	}
	if exeDir != "" {
		add(filepath.Join(exeDir, regularUIExe))
		add(filepath.Join(exeDir, "..", regularUIExe))
	}
	if cwd != "" {
		add(filepath.Join(cwd, regularUIExe))
	}
	return out
}

func resolveRegularUI(candidates []string, selfPath string) (string, error) {
	var selfInfo os.FileInfo
	if selfPath != "" {
		selfInfo, _ = os.Stat(selfPath)
	}
	for _, candidate := range candidates {
		info, err := os.Stat(candidate)
		if err != nil || info.IsDir() {
			continue
		}
		if selfInfo != nil && os.SameFile(selfInfo, info) {
			continue
		}
		return candidate, nil
	}
	if runtime.GOOS != "windows" {
		return "", errors.New("regular UI is Windows-only and no TarkovMapTracker.exe was found; pass --browser to run the browser app")
	}
	return "", fmt.Errorf("TarkovMapTracker.exe not found next to this binary or in the current/parent folder; place the original TarkovMapTracker.exe beside this exe or pass --browser")
}

func launchRegularUI() error {
	if runtime.GOOS != "windows" {
		return errors.New("regular UI is Windows-only; pass --browser to run the browser app on this platform")
	}
	self, _ := os.Executable()
	cwd, _ := os.Getwd()
	path, err := resolveRegularUI(regularUICandidates(filepath.Dir(self), cwd), self)
	if err != nil {
		return err
	}
	cmd := exec.Command(path)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("launch %s: %w", path, err)
	}
	return nil
}

func browserOnlyFlagsSet() []string {
	var names []string
	flag.Visit(func(f *flag.Flag) {
		switch f.Name {
		case "listen", "watch", "map", "push", "logs", "no-logs", "token", "data-dir", "poll", "no-open", "no-server", "no-watch":
			names = append(names, "--"+f.Name)
		}
	})
	return names
}
