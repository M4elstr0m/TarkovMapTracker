//go:build ignore

package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
)

func main() {
	if len(os.Args) < 3 {
		fmt.Fprintln(os.Stderr, "usage: go run build/package-portable.go <appName> <binDir>")
		os.Exit(1)
	}
	appName := os.Args[1]
	binDir := os.Args[2]

	versionGoData, err := os.ReadFile("backend/version/version.go")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	tagRe := regexp.MustCompile(`CurrentTag string = "([^"]+)"`)
	match := tagRe.FindSubmatch(versionGoData)
	if match == nil {
		fmt.Fprintln(os.Stderr, "could not find CurrentTag in backend/version/version.go")
		os.Exit(1)
	}
	version := string(match[1])

	exePath := filepath.Join(binDir, appName+".exe")
	if _, err := os.Stat(exePath); err != nil {
		fmt.Fprintln(os.Stderr, "built exe not found at", exePath, ":", err)
		os.Exit(1)
	}

	outDir := filepath.Join(binDir, appName+"-"+version)
	if err := os.RemoveAll(outDir); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if err := os.MkdirAll(outDir, 0755); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	if err := os.Rename(exePath, filepath.Join(outDir, appName+".exe")); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	templateDir := filepath.Join(binDir, "template")
	if _, err := os.Stat(templateDir); err == nil {
		if err := copyDir(templateDir, outDir); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}

	fmt.Println("packaged", outDir)
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()

	_, err = io.Copy(out, in)
	return err
}

func copyDir(src, dst string) error {
	return filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		if rel == "." {
			return nil
		}
		target := filepath.Join(dst, rel)
		if info.IsDir() {
			return os.MkdirAll(target, 0755)
		}
		return copyFile(path, target)
	})
}
