package utils

import (
	"fmt"
	"path/filepath"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"github.com/M4elstr0m/devTarkovMapTracker/internal/version"
	"github.com/pkg/browser"
)

func NormalizePath(path string) string {
	path = strings.ReplaceAll(path, "\\", "/")

	return filepath.Clean(path)
}

func Max(num1, num2 float32) float32 {
	if num1 > num2 {
		return num1
	}
	return num2
}

func Min(num1, num2 float32) float32 {
	if num1 < num2 {
		return num1
	}
	return num2
}

func CustomSpacer(w float32, h float32) *canvas.Rectangle {
	invisibleSpacer := canvas.NewRectangle(nil)
	invisibleSpacer.SetMinSize(fyne.NewSize(w, h))
	return invisibleSpacer
}

func OpenGithub() {
	url := version.RepoLink
	err := browser.OpenURL(url)
	if err != nil {
		fmt.Println("Error opening browser:", err)
	}
}
