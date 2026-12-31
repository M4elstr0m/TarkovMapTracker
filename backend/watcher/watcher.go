package watcher

import (
	"context"
	"log"
	"path/filepath"
	"slices"
	"time"

	"github.com/M4elstr0m/TarkovMapTracker/backend/config"
	"github.com/M4elstr0m/TarkovMapTracker/backend/player"
	"github.com/M4elstr0m/TarkovMapTracker/backend/screenshots"

	glu "github.com/M4elstr0m/go-logging-utils"
	"github.com/fsnotify/fsnotify"
	"github.com/wailsapp/wails/v3/pkg/application"
)

var Service *WatcherService = &WatcherService{}

type WatcherService struct {
	watcher *fsnotify.Watcher
}

func (s *WatcherService) listen() {
	log.Printf(glu.Info()+"watcher is listening in %v", s.watcher.WatchList())

	var lastEventName string

	app := application.Get()
	for {
		select {
		case event, ok := <-s.watcher.Events:
			if !ok {
				return
			}
			if (event.Has(fsnotify.Write) || event.Has(fsnotify.Create)) && event.Name != lastEventName {
				lastEventName = event.Name // path (so unique)

				log.Println(glu.Info()+"new screenshot detected: ", event.Name)

				var screenshotFilename string = filepath.Base(event.Name)

				playerCoordinates, err := screenshots.ExtractData(screenshotFilename)
				if err != nil {
					playerCoordinates.Valid = false
					log.Printf(glu.Warning()+"failed to extract data from screenshot %s: %v", screenshotFilename, err)
				}

				config.Mutex.Lock()

				var takenAt time.Time = time.Now()
				playerCoordinates.TakenAt = takenAt.Unix()
				playerCoordinates.Map = mapAt(takenAt)

				player.Self.UseData(playerCoordinates)

				if playerCoordinates.Valid {
					advanceRoute(app, playerCoordinates.Map, playerCoordinates.X, playerCoordinates.Z)
				}

				// playerCoordinates.Time.Hours() HEREEEEE send data with event to time display

				app.Event.EmitEvent(&application.CustomEvent{
					Name: "tmt:map:player-change",
					Data: player.ConvertAllPlayersLocations(),
				})

				config.Mutex.Unlock()
			}
		case err, ok := <-s.watcher.Errors:
			if !ok {
				return
			}
			log.Println(glu.Warning()+"watcher error:", err)
		}
	}
}

// config.Mutex must be held
func advanceRoute(app *application.App, mapName string, x, z float64) {
	var route config.Config_Route = config.Current.Routes[mapName]

	next, recalculated := route.Advance(x, z)
	if next.Reached == route.Reached {
		return
	}

	config.Current.SetRoute(mapName, next)
	_ = config.Current.Save()

	app.Event.EmitEvent(&application.CustomEvent{
		Name: "tmt:map:route-change",
		Data: map[string]any{"map": mapName, "route": next, "recalculated": recalculated},
	})
}

func (s *WatcherService) Replace(path string) {
	if s.watcher == nil { // safety check
		log.Println(glu.Warning() + "watcher not initialized yet")
		return
	}

	var watchList []string = s.watcher.WatchList()

	if !slices.Contains(watchList, path) {
		for _, p := range watchList { // only one path scanned at a time
			_ = s.watcher.Remove(p)
		}

		err := s.watcher.Add(path)
		if err != nil {
			log.Println(glu.Warning()+"failed to change watcher path:", err)
		}
	} // else dont do anything (don't add nor remove)
}

func (s *WatcherService) ServiceStartup(ctx context.Context, options application.ServiceOptions) error {
	log.Println(glu.Info() + "initializing watcher")
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		log.Println(glu.Warning()+"failed to start watcher:", err)
		return err
	}
	s.watcher = watcher

	if config.Current.ScreenshotsPath != "" {
		s.Replace(config.Current.ScreenshotsPath)
	}

	go s.listen()
	go followRaids(ctx)

	return nil
}

func (s *WatcherService) ServiceShutdown() error {
	log.Println(glu.Info() + "closing watcher")
	if s.watcher != nil {
		s.watcher.Close()
	}

	return nil
}
