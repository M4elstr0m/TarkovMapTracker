package client

import (
	"log"
	"maps"

	"github.com/M4elstr0m/TarkovMapTracker/backend/config"
	"github.com/M4elstr0m/TarkovMapTracker/backend/gamelog"
	"github.com/M4elstr0m/TarkovMapTracker/backend/player"
	"github.com/M4elstr0m/TarkovMapTracker/backend/screenshots"
	"github.com/M4elstr0m/TarkovMapTracker/backend/utils"
	"github.com/M4elstr0m/TarkovMapTracker/backend/watcher"
	glu "github.com/M4elstr0m/go-logging-utils"
)

func (a *App) FetchConfig() *config.Config {
	config.Mutex.Lock()
	defer config.Mutex.Unlock()

	var current config.Config = *config.Current

	return &current
}

func (a *App) PushConfig(cfg *config.Config) {
	config.Mutex.Lock()
	defer config.Mutex.Unlock()

	// only the backend follows the raids, the frontend copy of them is stale
	cfg.RaidMap, cfg.RaidAt = config.Current.RaidMap, config.Current.RaidAt

	*config.Current = *cfg
}

func (a *App) SetDisplayFilter(displayFilter string, value bool) {
	config.Mutex.Lock()
	defer config.Mutex.Unlock()

	pointr, exists := config.CurrentMapDisplayFilters[displayFilter]
	if exists {
		*pointr = value
	} else {
		log.Println(glu.Warning() + "bad value hardcoded for SetDisplayFilter: " + displayFilter)
	}
}

// already filtered in React
func (a *App) SaveOptUsername(value string) {
	config.Mutex.Lock()
	defer config.Mutex.Unlock()

	config.Current.Username = value
	player.Self.Username = value
}

func (a *App) SaveOptLocale(value string) {
	config.Mutex.Lock()
	defer config.Mutex.Unlock()

	config.Current.Locale = value
}

func (a *App) SaveOptScreenshotsPath(value string) {
	var path string = utils.NormalizePath(value)

	config.Mutex.Lock()
	config.Current.ScreenshotsPath = path
	config.Mutex.Unlock()

	watcher.Service.Replace(path)
}

func (a *App) SetTrackedPOIs(mapName string, keys []string) {
	config.Mutex.Lock()
	defer config.Mutex.Unlock()

	// replaced rather than mutated, FetchConfig hands out the previous map
	var tracked map[string][]string = maps.Clone(config.Current.TrackedPOIs)
	if tracked == nil {
		tracked = map[string][]string{}
	}
	tracked[mapName] = keys

	config.Current.TrackedPOIs = tracked
	_ = config.Current.Save()
}

func (a *App) SetRoute(mapName string, route config.Config_Route) {
	config.Mutex.Lock()
	defer config.Mutex.Unlock()

	config.Current.SetRoute(mapName, route)
	_ = config.Current.Save()
}

func (a *App) DetectGameLogsPath() string {
	return gamelog.Detect()
}

func (a *App) DeleteScreenshots() int {
	config.Mutex.Lock()
	var path string = config.Current.ScreenshotsPath
	config.Mutex.Unlock()

	return screenshots.DeleteAll(path)
}

func (a *App) SaveConfig() {
	config.Mutex.Lock()
	defer config.Mutex.Unlock()

	_ = config.Current.Save()
}

func (a *App) SetClearLogsOnExit(v bool) {
	config.Mutex.Lock()
	defer config.Mutex.Unlock()

	config.MustClearLogsOnExit = v
}

func (a *App) SetClearAllDataOnExit(v bool) {
	config.Mutex.Lock()
	defer config.Mutex.Unlock()

	config.MustClearAllDataOnExit = v
}
