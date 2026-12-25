package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"time"
)

func main() {
	log.SetFlags(log.LstdFlags | log.Lmsgprefix)
	log.SetPrefix("[tmt] ")

	var (
		browserMode = flag.Bool("browser", false, "enable browser/LAN app (without it, launch the regular TarkovMapTracker.exe UI); defaults to listen 0.0.0.0:17321 and game-log map auto-detection")
		listenAddr  = flag.String("listen", "", "HTTP listen address with --browser: wildcard, loopback or private LAN IP (default 0.0.0.0:17321; app rejects public clients)")
		watchPath   = flag.String("watch", "", "screenshots directory (overrides saved config; accepts the parent 'Escape from Tarkov' folder too)")
		mapName     = flag.String("map", "", "initial map name (overrides saved config)")
		pushTarget  = flag.String("push", "", "forward new screenshot/map updates to a loopback or private LAN target, e.g. http://192.168.1.50:17321")
		logsPath    = flag.String("logs", os.Getenv("TARKOV_LOGS_PATH"), "Tarkov Logs directory or application.log for automatic map detection (used with --browser; auto-detected on Windows)")
		noLogs      = flag.Bool("no-logs", false, "disable automatic map detection from Tarkov game logs (with --browser)")
		token       = flag.String("token", os.Getenv("TMT_TOKEN"), "shared secret for /api/ingest (X-TMT-Token header or ?token=)")
		dataDirFlag = flag.String("data-dir", "", "config/pins directory (default: user config dir/tarkov-map-tracker)")
		poll        = flag.Duration("poll", 250*time.Millisecond, "screenshot/log poll interval")
		noOpen      = flag.Bool("no-open", false, "do not open the browser on startup")
		noServer    = flag.Bool("no-server", false, "watcher only; requires --push")
		noWatch     = flag.Bool("no-watch", false, "server only; do not watch the screenshots folder")
		showVersion = flag.Bool("version", false, "print version and exit")
	)
	flag.Parse()

	if *showVersion {
		fmt.Printf("tarkov-map-tracker %s\n", appVersion)
		return
	}

	if !*browserMode {
		if extra := browserOnlyFlagsSet(); len(extra) > 0 {
			log.Fatalf("browser mode options %s require --browser (default mode launches the regular TarkovMapTracker UI)", strings.Join(extra, ", "))
		}
		if err := launchRegularUI(); err != nil {
			log.Fatalf("regular UI: %v", err)
		}
		return
	}

	dataDir, err := resolveDataDir(*dataDirFlag)
	if err != nil {
		log.Fatalf("data directory: %v", err)
	}
	app, err := NewApp(dataDir, *token)
	if err != nil {
		log.Fatalf("initialise: %v", err)
	}

	if strings.TrimSpace(*watchPath) != "" {
		if err := app.bindSaveOptScreenshotsPath(*watchPath); err != nil {
			log.Fatalf("apply --watch: %v", err)
		}
	}
	if strings.TrimSpace(*mapName) != "" {
		if err := app.bindChangeMap(strings.TrimSpace(*mapName)); err != nil {
			log.Fatalf("apply --map: %v", err)
		}
	}

	var pusher *Pusher
	if strings.TrimSpace(*pushTarget) != "" {
		p, err := NewPusher(*pushTarget, *token)
		if err != nil {
			log.Fatalf("push: %v", err)
		}
		pusher = p
	}
	if *noServer && pusher == nil {
		log.Fatal("--no-server requires --push to forward updates")
	}

	ctx, stop := signal.NotifyContext(context.Background(), shutdownSignals()...)
	defer stop()
	app.SetShutdownFunc(stop)

	if !*noWatch {
		go NewWatcher(app, *poll, pusher).Run(ctx)
	}
	logDetection := *browserMode && !*noLogs
	if logDetection {
		go NewLogWatcher(app, *logsPath, *poll, pusher).Run(ctx)
	}
	if pusher != nil {
		go pusher.Run(ctx)
	}

	cfg := app.Config()
	var srv *http.Server
	if !*noServer {
		effectiveListen := resolveListenAddr(*listenAddr, *browserMode)
		safeListen, err := normalizeLocalListen(effectiveListen)
		if err != nil {
			log.Fatalf("listen: %v", err)
		}
		ln, err := net.Listen("tcp", safeListen)
		if err != nil {
			log.Fatalf("listen %s: %v", safeListen, err)
		}
		browserURL := "http://" + browserHostPort(ln.Addr().String()) + "/"
		srv = &http.Server{
			Handler:           localOnly(app.Handler()),
			ReadHeaderTimeout: 5 * time.Second,
		}
		go func() {
			if err := srv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
				log.Printf("http server: %v", err)
				stop()
			}
		}()
		log.Printf("Tarkov Map Tracker %s (upstream UI) listening on %s", appVersion, browserURL)
		log.Printf("mode: browser/LAN (--browser)")
		log.Printf("network exposure: listen=%s; HTTP requests restricted to localhost/private LAN (no UPnP/NAT-PMP/port forwarding)", ln.Addr().String())
		log.Printf("data directory: %s", dataDir)
		if *noWatch {
			log.Printf("screenshot watching disabled (--no-watch)")
		} else if cfg.ScreenshotsPath != "" {
			log.Printf("watching screenshots: %s (map %s)", cfg.ScreenshotsPath, cfg.CurrentMap)
		} else {
			log.Printf("screenshots folder not configured; set it in Settings, pass --watch, or push from Windows with --push")
		}
		if *noLogs {
			log.Printf("game-log map auto-detection disabled (--no-logs)")
		}
		if pusher != nil {
			log.Printf("forwarding new screenshots/map updates to %s", pusher.target)
		}
		if !*noOpen {
			go func() {
				select {
				case <-time.After(300 * time.Millisecond):
					if ctx.Err() != nil {
						return
					}
					if err := openURL(browserURL); err != nil {
						log.Printf("open browser: %v", err)
					}
				case <-ctx.Done():
				}
			}()
		}
	} else {
		log.Printf("Tarkov Map Tracker %s watcher only (no HTTP server)", appVersion)
		if cfg.ScreenshotsPath != "" {
			log.Printf("watching screenshots: %s (map %s)", cfg.ScreenshotsPath, cfg.CurrentMap)
		} else {
			log.Printf("screenshots folder not configured; pass --watch")
		}
		if *noLogs {
			log.Printf("game-log map auto-detection disabled (--no-logs)")
		}
		if pusher != nil {
			log.Printf("forwarding new screenshots/map updates to %s", pusher.target)
		}
	}

	<-ctx.Done()
	log.Printf("shutting down")
	if srv != nil {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdownCtx)
	}
	app.ExitCleanup()
}

func resolveListenAddr(flagValue string, browserMode bool) string {
	if v := strings.TrimSpace(flagValue); v != "" {
		return v
	}
	if browserMode {
		return "0.0.0.0:17321"
	}
	return "127.0.0.1:17321"
}

func resolveDataDir(v string) (string, error) {
	if strings.TrimSpace(v) != "" {
		return filepath.Abs(v)
	}
	if base, err := os.UserConfigDir(); err == nil && base != "" {
		return filepath.Join(base, "tarkov-map-tracker"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".tarkov-map-tracker"), nil
}

func browserHostPort(addr string) string {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return addr
	}
	switch host {
	case "", "0.0.0.0", "::", "[::]":
		host = "127.0.0.1"
	}
	return net.JoinHostPort(host, port)
}
