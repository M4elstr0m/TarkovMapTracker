package datadir

import (
	"strings"

	"github.com/M4elstr0m/TarkovMapTracker/backend/version"
	"golang.org/x/sys/windows/registry"
)

// written by build/windows/nsis/project.nsi
const uninstallKey string = `Software\Microsoft\Windows\CurrentVersion\Uninstall\M4elstr0mTarkov Map Tracker`

func writeEntryVersion(string) error {
	key, err := registry.OpenKey(registry.CURRENT_USER, uninstallKey, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer key.Close()

	return key.SetStringValue("DisplayVersion", strings.TrimPrefix(version.CurrentTag, "v"))
}
