package gamelog

import (
	"path/filepath"

	"golang.org/x/sys/windows/registry"
)

const uninstallKeys string = `\Microsoft\Windows\CurrentVersion\Uninstall\`

func installDirs() []string {
	patterns := []string{}

	for _, drive := range "CDEFG" {
		root := string(drive) + `:\`
		patterns = append(patterns,
			root+`Battlestate Games\*`,
			root+`Program Files (x86)\Steam\steamapps\common\Escape from Tarkov`,
			root+`SteamLibrary\steamapps\common\Escape from Tarkov`,
		)
	}

	dirs := globDirs(patterns)

	var steamDirs []string
	for _, hive := range []registry.Key{registry.CURRENT_USER, registry.LOCAL_MACHINE} {
		for _, software := range []string{`SOFTWARE`, `SOFTWARE\WOW6432Node`} {
			for _, game := range []string{"EscapeFromTarkov", "Steam App " + steamAppID} {
				if location := registryString(hive, software+uninstallKeys+game, "InstallLocation"); location != "" {
					dirs = append(dirs, location)
				}
			}

			for _, value := range []string{"SteamPath", "InstallPath"} {
				if steamDir := registryString(hive, software+`\Valve\Steam`, value); steamDir != "" {
					steamDirs = append(steamDirs, filepath.Clean(steamDir))
				}
			}
		}
	}

	for _, library := range steamLibraries(steamDirs) {
		dirs = append(dirs, steamInstall(library))
	}

	return dirs
}

func registryString(hive registry.Key, path, name string) string {
	key, err := registry.OpenKey(hive, path, registry.QUERY_VALUE)
	if err != nil {
		return ""
	}
	defer key.Close()

	value, _, err := key.GetStringValue(name)
	if err != nil {
		return ""
	}

	return value
}
