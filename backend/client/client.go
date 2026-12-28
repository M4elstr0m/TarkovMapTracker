package client

import (
	"log"

	"github.com/M4elstr0m/TarkovMapTracker/backend/config"
	"github.com/M4elstr0m/TarkovMapTracker/backend/selfupdate"
	"github.com/M4elstr0m/TarkovMapTracker/backend/utils"
	"github.com/M4elstr0m/TarkovMapTracker/backend/version"
	glu "github.com/M4elstr0m/go-logging-utils"
	"github.com/wailsapp/wails/v3/pkg/application"
)

type App struct{}

type VersionInfo struct {
	IsLatest    bool   `json:"is_latest"`
	CurrentTag  string `json:"current_tag"`
	LatestTag   string `json:"latest_tag"`
	ReleaseBody string `json:"body"`
	CanUpdate   bool   `json:"can_update"`
}

func (a *App) GetVersionInfo() VersionInfo {
	r, err := version.GetLatestRelease()
	if err != nil {
		return VersionInfo{
			IsLatest:    false,
			CurrentTag:  version.CurrentTag,
			LatestTag:   "?",
			ReleaseBody: "Error fetching latest version data.",
		}
	}

	return VersionInfo{
		IsLatest:    version.IsLatestVersion(r),
		CurrentTag:  version.CurrentTag,
		LatestTag:   r.TagName,
		ReleaseBody: r.Body,
		CanUpdate:   selfupdate.IsSupported(),
	}
}

func (a *App) InstallUpdate() error {
	err := selfupdate.Install()
	if err != nil {
		log.Println(glu.Warning()+"update failed:", err)
	}

	return err
}

func (a *App) OpenGitHubInBrowser() {
	utils.OpenURL(version.RepoLink)
}

func (a *App) OpenURL(url string) {
	utils.OpenURL(url)
}

func (a *App) OpenScreenshotsFolder() {
	config.Mutex.Lock()
	var path string = config.Current.ScreenshotsPath
	config.Mutex.Unlock()

	utils.OpenExplorer(path)
}

func (a *App) OpenLogsFolder() {
	utils.OpenExplorer(config.AppDataFolder)
}

func (a *App) ShutdownApp() {
	app := application.Get()
	app.Quit()
}
