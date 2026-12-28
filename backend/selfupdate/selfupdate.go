package selfupdate

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"

	"github.com/M4elstr0m/TarkovMapTracker/backend/utils"
	"github.com/M4elstr0m/TarkovMapTracker/backend/version"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/updater"
	"github.com/wailsapp/wails/v3/pkg/updater/providers/github"
)

var (
	mutex      sync.Mutex
	configured bool
)

/*Returns whether this copy of the app is able to replace itself*/
func IsSupported() bool {
	if runtime.GOOS != "windows" && runtime.GOOS != "linux" {
		return false
	}

	probe, err := os.CreateTemp(utils.GetExecutablePath(), ".update-*")
	if err != nil {
		return false
	}
	probe.Close()
	os.Remove(probe.Name())

	return true
}

/*Downloads the latest release and restarts into it*/
func Install() error {
	mutex.Lock()
	defer mutex.Unlock()

	app := application.Get()

	if !configured {
		if err := configure(app); err != nil {
			return err
		}
		configured = true
	}

	release, err := app.Updater.Check(context.Background())
	if err != nil {
		return err
	}
	if release == nil {
		return errors.New("no update found")
	}

	if err := app.Updater.DownloadAndInstall(context.Background()); err != nil {
		return err
	}

	return app.Updater.Restart(context.Background())
}

func configure(app *application.App) error {
	provider, err := github.New(github.Config{
		Repository:    version.RepoOwner + "/" + version.RepoName,
		ChecksumAsset: "SHA256SUMS",
		AssetMatcher:  matchAsset,
	})
	if err != nil {
		return err
	}

	return app.Updater.Init(updater.Config{
		CurrentVersion: strings.TrimPrefix(version.CurrentTag, "v"),
		Providers:      []updater.Provider{provider},
		Window:         updater.WindowNone,
	})
}

func matchAsset(req updater.CheckRequest, assets []github.ReleaseAsset) int {
	suffix := "-" + req.Platform + "-" + req.Arch + "-update.tar.gz"

	for i, asset := range assets {
		if strings.HasSuffix(filepath.Base(asset.Name), suffix) {
			return i
		}
	}

	return -1
}
