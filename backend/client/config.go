package client

import (
	"log"

	"github.com/M4elstr0m/TarkovMapTracker/backend/config"
	"github.com/M4elstr0m/TarkovMapTracker/backend/utils"
	"github.com/M4elstr0m/TarkovMapTracker/backend/watcher"
	glu "github.com/M4elstr0m/go-logging-utils"
)

func (a *App) FetchConfig() *config.Config {
	return config.Current
}

func (a *App) PushConfig(cfg *config.Config) {
	*config.Current = *cfg
}

func (a *App) SetDisplayFilter(displayFilter string, value bool) {
	pointr, exists := config.CurrentMapDisplayFilters[displayFilter]
	if exists {
		*pointr = value
	} else {
		log.Fatalln(glu.Fatal() + "bad value hardcoded for SetDisplayFilter: " + displayFilter)
	}
}

// already filtered in React
func (a *App) SaveOptUsername(value string) {
	config.Current.Username = value
}

func (a *App) SaveOptLocale(value string) {
	config.Current.Locale = value
}

func (a *App) SaveOptScreenshotsPath(value string) {
	config.Current.ScreenshotsPath = utils.NormalizePath(value)
	watcher.Service.Replace(config.Current.ScreenshotsPath)
}

func (a *App) SaveConfig() {
	_ = config.Current.Save()
}

func (a *App) SetClearLogsOnExit(v bool) {
	config.MustClearLogsOnExit = v
}

func (a *App) SetClearAllDataOnExit(v bool) {
	config.MustClearAllDataOnExit = v
}
