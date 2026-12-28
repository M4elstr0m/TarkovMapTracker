package main

import (
	_ "embed"
	"log"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"

	"github.com/M4elstr0m/TarkovMapTracker/backend/client"
	"github.com/M4elstr0m/TarkovMapTracker/backend/config"
	"github.com/M4elstr0m/TarkovMapTracker/backend/coordinates"
	"github.com/M4elstr0m/TarkovMapTracker/backend/datadir"
	dynamicpois "github.com/M4elstr0m/TarkovMapTracker/backend/dynamic-pois"
	"github.com/M4elstr0m/TarkovMapTracker/backend/embedded"
	"github.com/M4elstr0m/TarkovMapTracker/backend/player"
	"github.com/M4elstr0m/TarkovMapTracker/backend/screenshots"
	"github.com/M4elstr0m/TarkovMapTracker/backend/utils"
	"github.com/M4elstr0m/TarkovMapTracker/backend/version"
	"github.com/M4elstr0m/TarkovMapTracker/backend/watcher"
	glu "github.com/M4elstr0m/go-logging-utils"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
	"github.com/wailsapp/wails/v3/pkg/updater"
)

var (
	linuxAppID string           = "com.m4elstr0m.tarkovmaptracker"
	appName    string           = "Tarkov Map Tracker - " + version.CurrentTag + "  |  By M4elstr0m"
	appDesc    string           = "Track your live in-game location in Tarkov"
	appBgColor application.RGBA = application.NewRGB(24, 26, 27)
)

// main function serves as the application's entry point. It initializes the application, creates a window,
// and starts a goroutine that emits a time-based event every second. It subsequently runs the application and
// logs any error that might occur.
func main() {
	// the updater restarts this binary to swap the new one in, nothing else must run then
	updater.HandleHelperMode()

	if runtime.GOOS == "linux" {
		utils.DisableWebKitCompositing()
	}

	user, err := utils.GetHost()
	if err != nil {
		log.Println(glu.Warning()+"failed to get current user:", err)
		config.AppDataFolder = filepath.Join(utils.GetExecutablePath(), "data")
		config.AppDataFolderIsFallback = true
	} else {
		config.AppDataFolder = filepath.Join(user.HomeDir, "Documents", "TarkovMapTracker", "data")
	}

	if err == nil {
		if err := datadir.RefreshEntry(user.HomeDir); err != nil {
			log.Println(glu.Warning()+"failed to refresh the installed entry:", err)
		}
	}

	var standaloneFolder string
	restoreEnvironment := func() {}
	if err == nil {
		if dir, ok := datadir.Standalone(user.HomeDir); ok {
			if err := datadir.Import(config.AppDataFolder, dir); err != nil {
				log.Println(glu.Warning()+"failed to import the previous settings:", err)
			}
			config.AppDataFolder, standaloneFolder = dir, dir
			restoreEnvironment = datadir.RedirectWebKit(dir)
		}
	}

	_ = config.Current.Load()
	_ = config.Current.Save()

	config.LogFilePath = filepath.Join(config.AppDataFolder, "app.log")
	file, err := os.OpenFile(config.LogFilePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		log.Fatal(glu.Fatal(), err)
	}
	defer func() {
		file.WriteString("\n--> END OF SESSION <--\n\n")
		file.Close()

		if config.MustClearAllDataOnExit && !config.AppDataFolderIsFallback {
			utils.DeletePath(config.AppDataFolder)
		} else {
			if config.MustClearLogsOnExit {
				utils.DeleteFile(config.LogFilePath)
			}
		}
	}()

	log.SetOutput(file)

	embedded.FSAssets = &assets
	embedded.FSMapsData = &mapsData

	embedded.FetchStaticMapsData() // embedded.MapsData is now filled (see dynamicpois.Load() call)

	if _, ok := embedded.MapsData[config.Current.CurrentMap]; !ok {
		log.Println(glu.Warning()+"unknown map in config file, defaulting:", config.Current.CurrentMap)
		config.Current.CurrentMap = config.DefaultOptCurrentMap
	}

	player.Self.Username = config.Current.Username

	config.Current.AppUsageCount++

	var wasLastLocationValid bool

	if config.Current.AppUsageCount > 1 {
		// check if the last location registered was valid
		{
			var lastLocation coordinates.Coordinates = coordinates.UserLastLocationToCoordinates(config.Current.UserLastLocation)

			if lastLocation.Valid {
				player.Self.CurrentLocation = lastLocation
				wasLastLocationValid = true
			}
		}

		// if the last location was valid lets process the saved history
		if wasLastLocationValid {
			for i := range config.Current.UserLastHistory {
				player.Self.HistoryLocation[i] = coordinates.UserLastLocationToCoordinates(config.Current.UserLastHistory[i])
			}
		}
	}

	_ = dynamicpois.Load()     // load dynamic pois into mem
	dynamicpois.SyncEmbedded() // add custom Pois to the "embedded" data

	if !wasLastLocationValid || (config.Current.AppUsageCount <= 1) {
		// first location on first usage
		log.Println(glu.Warning() + "fetching last data")
		var screenshotFilename string = utils.GetLastModifiedFile(config.Current.ScreenshotsPath)

		playerCoordinates, err := screenshots.ExtractData(screenshotFilename)
		if err != nil {
			playerCoordinates.Valid = false
			log.Printf(glu.Warning()+"failed to extract data from screenshot %s: %v", screenshotFilename, err)
		}

		player.Self.UseData(playerCoordinates)
		// end of it
	}

	defer func() {
		log.Println(glu.Info() + "initiating shutdown sequence")

		config.Mutex.Lock()
		defer config.Mutex.Unlock()

		// save last player location and history
		var wasLastLocationValid bool
		{
			var currentCoords config.Config_UserLastLocation = coordinates.CoordinatesToUserLastLocation(player.Self.CurrentLocation)

			if currentCoords.Valid {
				config.Current.UserLastLocation = currentCoords
				wasLastLocationValid = true
			}
		}

		// if the last location was valid lets process the saved history
		if wasLastLocationValid {
			for i := range config.Current.UserLastHistory {
				config.Current.UserLastHistory[i] = coordinates.CoordinatesToUserLastLocation(player.Self.HistoryLocation[i])
			}
		}
		// end of it

		_ = config.Current.Save()
		_ = dynamicpois.Save()
	}()

	// Create a new Wails application by providing the necessary options.
	// Variables 'Name' and 'Description' are for application metadata.
	// 'Assets' configures the asset server with the 'FS' variable pointing to the frontend files.
	// 'Bind' is a list of Go struct instances. The frontend has access to the methods of these instances.
	// 'Mac' options tailor the application when running an macOS.
	app := application.New(application.Options{
		Name:        appName,
		Description: appDesc,
		Services: []application.Service{
			application.NewService(&client.App{}),
			application.NewService(watcher.Service),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Linux: application.LinuxOptions{
			ApplicationID: linuxAppID,
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
		LogLevel: slog.LevelError, // log level
		Windows: application.WindowsOptions{
			WebviewUserDataPath: webviewPath(standaloneFolder),
		},
	})

	app.Event.OnApplicationEvent(events.Common.ApplicationStarted, func(*application.ApplicationEvent) {
		restoreEnvironment()
	})

	var backgroundType application.BackgroundType = application.BackgroundTypeSolid
	if runtime.GOOS == "linux" { // wails only applies BackgroundColour on linux when the type is not solid
		backgroundType = application.BackgroundTypeTranslucent
	}

	// Create a new window with the necessary options.
	// 'Title' is the title of the window.
	// 'Mac' options tailor the window when running on macOS.
	// 'BackgroundColour' is the background colour of the window.
	// 'URL' is the URL that will be loaded into the webview.
	mainWindow := app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title: appName,
		Mac: application.MacWindow{
			InvisibleTitleBarHeight: 50,
			Backdrop:                application.MacBackdropTranslucent,
			TitleBar:                application.MacTitleBarHiddenInset,
		},
		BackgroundType:   backgroundType,
		BackgroundColour: appBgColor,
		URL:              "/",

		InitialPosition: application.WindowXY,
		Width:           config.Current.SystemWindow.W,
		Height:          config.Current.SystemWindow.H,
		X:               config.Current.SystemWindow.X,
		Y:               config.Current.SystemWindow.Y,
	})

	// used to remember window's size
	mainWindow.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
		w, h := mainWindow.Size()
		x, y := mainWindow.Position()

		config.Mutex.Lock()
		defer config.Mutex.Unlock()

		config.Current.SystemWindow = config.Config_SystemWindow{W: w, H: h, X: x, Y: y}
	})

	// Run the application. This blocks until the application has been exited.
	err = app.Run()

	// If an error occurred while running the application, log it and exit.
	if err != nil {
		log.Fatal(glu.Fatal(), err)
	}
}

// empty keeps the default location of WebView2
func webviewPath(standaloneFolder string) string {
	if standaloneFolder == "" {
		return ""
	}

	return filepath.Join(standaloneFolder, "webview")
}
