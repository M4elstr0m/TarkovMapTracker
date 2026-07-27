//go:build ignore

package main

import (
	"fmt"
	"os"
	"regexp"
	"strings"
)

func main() {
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
	version := strings.TrimPrefix(string(match[1]), "v")

	infoPath := "build/windows/info.json"
	infoData, err := os.ReadFile(infoPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	fileVersionRe := regexp.MustCompile(`("file_version":\s*")[^"]*(")`)
	productVersionRe := regexp.MustCompile(`("ProductVersion":\s*")[^"]*(")`)

	updated := fileVersionRe.ReplaceAll(infoData, []byte(`${1}`+version+`${2}`))
	updated = productVersionRe.ReplaceAll(updated, []byte(`${1}`+version+`${2}`))

	if string(updated) == string(infoData) {
		fmt.Println("build/windows/info.json already up to date (" + version + ")")
		return
	}

	if err := os.WriteFile(infoPath, updated, 0644); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	fmt.Println("synced build/windows/info.json version ->", version)
}
