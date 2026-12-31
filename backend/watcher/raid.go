package watcher

import (
	"context"
	"log"
	"time"

	"github.com/M4elstr0m/TarkovMapTracker/backend/config"
	"github.com/M4elstr0m/TarkovMapTracker/backend/embedded"
	"github.com/M4elstr0m/TarkovMapTracker/backend/gamelog"

	glu "github.com/M4elstr0m/go-logging-utils"
	"github.com/wailsapp/wails/v3/pkg/application"
)

const (
	// the game keeps its log open, which file events don't report reliably
	logPollInterval time.Duration = 2 * time.Second
	logsDirLifetime time.Duration = 30 * time.Second
	// no raid lasts longer
	raidLength time.Duration = time.Hour
)

func followRaids(ctx context.Context) {
	var follower gamelog.Follower
	var logsDir, resolvedFrom string
	var resolvedAt time.Time

	ticker := time.NewTicker(logPollInterval)
	defer ticker.Stop()

	app := application.Get()
	for {
		select {
		case <-ctx.Done():
			return
		case now := <-ticker.C:
			config.Mutex.Lock()
			enabled, path := config.Current.AutoMap, config.Current.GameLogsPath
			config.Mutex.Unlock()

			if !enabled {
				follower, logsDir = gamelog.Follower{}, ""
				continue
			}

			if logsDir == "" || path != resolvedFrom || now.Sub(resolvedAt) > logsDirLifetime {
				found := gamelog.Resolve(path)
				if found != logsDir {
					follower = gamelog.Follower{}
					log.Println(glu.Info()+"following the game logs in:", found)
				}
				logsDir, resolvedFrom, resolvedAt = found, path, now
			}

			if raid, ok := follower.Next(logsDir, now); ok {
				startRaid(app, raid)
			}
		}
	}
}

// the raid the game is in tells the map better than the one on display
//
// config.Mutex must be held
func mapAt(at time.Time) string {
	isInRaid := at.Sub(time.Unix(config.Current.RaidAt, 0)) < raidLength

	if config.Current.AutoMap && isInRaid && config.Current.RaidMap != "" {
		return config.Current.RaidMap
	}

	return config.Current.CurrentMap
}

func startRaid(app *application.App, raid gamelog.Raid) {
	config.Mutex.Lock()
	defer config.Mutex.Unlock()

	if raid.At.Unix() <= config.Current.RaidAt {
		return
	}

	config.Current.RaidMap, config.Current.RaidAt = raid.Map, raid.At.Unix()

	_, isShown := embedded.MapsData[raid.Map]
	hasChanged := isShown && config.Current.CurrentMap != raid.Map
	if hasChanged {
		log.Println(glu.Info()+"raid starting, switching map to:", raid.Map)
		config.Current.CurrentMap = raid.Map
	}
	_ = config.Current.Save()

	if hasChanged {
		app.Event.EmitEvent(&application.CustomEvent{
			Name: "tmt:map:map-change",
			Data: raid.Map,
		})
		return
	}

	// same map, the positions on it just became outdated
	app.Event.EmitEvent(&application.CustomEvent{
		Name: "tmt:map:fetch-players",
	})
}
