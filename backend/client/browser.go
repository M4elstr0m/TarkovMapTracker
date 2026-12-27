package client

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"hash/fnv"
	"io"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/M4elstr0m/TarkovMapTracker/backend/config"
	"github.com/M4elstr0m/TarkovMapTracker/backend/embedded"
	"github.com/M4elstr0m/TarkovMapTracker/backend/eventbus"
	"github.com/M4elstr0m/TarkovMapTracker/backend/logwatcher"
	"github.com/M4elstr0m/TarkovMapTracker/backend/utils"
	glu "github.com/M4elstr0m/go-logging-utils"
)

const (
	browserDefaultAddr = "0.0.0.0:17321"
	browserClientFQN   = "github.com/M4elstr0m/TarkovMapTracker/backend/client.App."
)

type browserStateType struct {
	mu       sync.Mutex
	server   *http.Server
	listener net.Listener
	cancel   context.CancelFunc
	url      string
}

var browserState browserStateType

// StartBrowserServer starts the optional browser frontend server. It serves
// the same embedded frontend as the desktop window and bridges Wails bindings
// to this backend. Access is restricted to loopback and private LAN clients.
func StartBrowserServer(a *App) error {
	addr := strings.TrimSpace(os.Getenv("TMT_BROWSER_ADDR"))
	if addr == "" {
		addr = browserDefaultAddr
	}
	return startBrowserServer(a, addr, true)
}

func startBrowserServer(a *App, addr string, enableLogWatcher bool) error {
	if a == nil {
		a = &App{}
	}
	browserState.mu.Lock()
	defer browserState.mu.Unlock()
	if browserState.server != nil {
		return nil
	}
	if embedded.FSAssets == nil {
		return errors.New("embedded frontend assets are not initialised")
	}
	safeAddr, err := normalizeLocalListen(addr)
	if err != nil {
		return err
	}
	dist, err := fs.Sub(*embedded.FSAssets, "frontend/dist")
	if err != nil {
		return fmt.Errorf("embedded frontend: %w", err)
	}
	handler, err := newBrowserHandler(a, dist)
	if err != nil {
		return err
	}
	ln, err := net.Listen("tcp", safeAddr)
	if err != nil {
		return fmt.Errorf("listen %s: %w", safeAddr, err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	srv := &http.Server{
		Handler:           localOnly(handler),
		ReadHeaderTimeout: 5 * time.Second,
	}
	browserState.server = srv
	browserState.listener = ln
	browserState.cancel = cancel
	browserState.url = "http://" + browserHostPort(ln.Addr().String()) + "/"

	go func() {
		err := srv.Serve(ln)
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Println(glu.Warning()+"browser server stopped:", err)
		}
	}()

	if enableLogWatcher {
		lw := logwatcher.New(os.Getenv("TARKOV_LOGS_PATH"), 250*time.Millisecond, func(mapName string) {
			a.ChangeMap(mapName)
		})
		go lw.Run(ctx)
	}

	log.Printf(glu.Info()+"browser access enabled at %s (private LAN/localhost only)", browserState.url)
	return nil
}

// StopBrowserServer stops the browser frontend server and its game-log watcher.
func StopBrowserServer() {
	browserState.mu.Lock()
	srv := browserState.server
	cancel := browserState.cancel
	browserState.server = nil
	browserState.listener = nil
	browserState.cancel = nil
	browserState.url = ""
	browserState.mu.Unlock()

	if cancel != nil {
		cancel()
	}
	if srv != nil {
		_ = srv.Close()
		log.Println(glu.Info() + "browser access disabled")
	}
}

func browserServerURL() string {
	browserState.mu.Lock()
	defer browserState.mu.Unlock()
	return browserState.url
}

func isBrowserServerRunning() bool {
	browserState.mu.Lock()
	defer browserState.mu.Unlock()
	return browserState.server != nil
}

// SaveOptBrowserEnabled starts or stops the browser server and persists the
// setting. If the server cannot start, the setting is left unchanged.
func (a *App) SaveOptBrowserEnabled(value bool) error {
	if value {
		if err := StartBrowserServer(a); err != nil {
			return err
		}
	} else {
		StopBrowserServer()
	}

	config.Mutex.Lock()
	config.Current.BrowserEnabled = value
	saveErr := config.Current.Save()
	config.Mutex.Unlock()
	return saveErr
}

// OpenBrowserApp opens the running browser frontend in the system browser.
func (a *App) OpenBrowserApp() error {
	addr := browserServerURL()
	if addr == "" {
		return errors.New("browser access is disabled")
	}
	utils.OpenURL(addr)
	return nil
}

func browserHostPort(addr string) string {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return addr
	}
	if host == "" || host == "0.0.0.0" || host == "::" {
		host = "127.0.0.1"
	}
	return net.JoinHostPort(host, port)
}

// ---------- browser HTTP handler ----------

func newBrowserHandler(a *App, dist fs.FS) (http.Handler, error) {
	if _, err := fs.Stat(dist, "index.html"); err != nil {
		return nil, fmt.Errorf("embedded frontend index missing: %w", err)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /wails/events", a.handleBrowserEvents)
	mux.HandleFunc("POST /wails/runtime", a.handleBrowserRuntime)
	mux.HandleFunc("GET /{$}", a.handleBrowserIndex(dist))
	mux.HandleFunc("GET /index.html", a.handleBrowserIndex(dist))

	if assetsSub, err := fs.Sub(dist, "assets"); err == nil {
		mux.Handle("GET /assets/", http.StripPrefix("/assets/", withBrowserHeaders("public, max-age=86400", http.FileServerFS(assetsSub))))
	}
	mux.Handle("/", withBrowserHeaders("no-store", http.FileServerFS(dist)))

	return withBrowserHeaders("", withBrowserSecurity(mux)), nil
}

func withBrowserHeaders(cacheControl string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if cacheControl != "" {
			w.Header().Set("Cache-Control", cacheControl)
		}
		next.ServeHTTP(w, r)
	})
}

func withBrowserSecurity(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		next.ServeHTTP(w, r)
	})
}

func (a *App) handleBrowserIndex(dist fs.FS) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		index, err := fs.ReadFile(dist, "index.html")
		if err != nil {
			http.Error(w, "index missing", http.StatusInternalServerError)
			return
		}
		// The browser has no native WebView to inject the Wails environment,
		// so load the transport shim before the frontend module runs.
		shim := []byte(`<script src="/wails-shim.js"></script>`)
		index = bytes.Replace(index, []byte("</head>"), append(shim, []byte("</head>")...), 1)
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(index)
	}
}

// ---------- Wails v3 runtime bridge ----------

var browserMethodIDs = map[string]uint32{}

var browserMethodNames = []string{
	"AddCustomPOI", "ChangeCoordinatesCustomPOI", "ChangeDescriptionCustomPOI", "ChangeMap",
	"ChangeNameCustomPOI", "ClearLocationHistory", "FetchConfig", "FetchCurrentGlobalMapData",
	"FetchCurrentMapPOIs", "GetAllPlayersLocation", "GetCustomPOIInformations", "GetMapsObjects",
	"GetVersionInfo", "OpenBrowserApp", "OpenGitHubInBrowser", "OpenLogsFolder",
	"OpenScreenshotsFolder", "OpenURL", "PushConfig", "RemoveCustomPOI", "SaveConfig",
	"SaveCustomPOIs", "SaveOptBrowserEnabled", "SaveOptLocale", "SaveOptScreenshotsPath",
	"SaveOptUsername", "SetClearAllDataOnExit", "SetClearLogsOnExit", "SetDisplayFilter",
	"SetInternalMapDimensions", "ShutdownApp",
}

func init() {
	for _, name := range browserMethodNames {
		browserMethodIDs[name] = fnv32a(browserClientFQN + name)
	}
}

func fnv32a(s string) uint32 {
	h := fnv.New32a()
	_, _ = h.Write([]byte(s))
	return h.Sum32()
}

type browserRuntimeRequest struct {
	Object *int            `json:"object"`
	Method *int            `json:"method"`
	Args   json.RawMessage `json:"args"`
}

type browserBindingCall struct {
	CallID   string            `json:"call-id"`
	MethodID uint32            `json:"methodID"`
	Args     []json.RawMessage `json:"args"`
}

func decodeBrowserArgs(raw []json.RawMessage, dst ...any) error {
	if len(raw) != len(dst) {
		return fmt.Errorf("expected %d arguments, got %d", len(dst), len(raw))
	}
	for i := range dst {
		if err := json.Unmarshal(raw[i], dst[i]); err != nil {
			return fmt.Errorf("argument %d: %w", i+1, err)
		}
	}
	return nil
}

func decodeBrowserCoords(raw json.RawMessage) ([2]float64, error) {
	var coords []float64
	if err := json.Unmarshal(raw, &coords); err != nil {
		return [2]float64{}, err
	}
	if len(coords) != 2 {
		return [2]float64{}, fmt.Errorf("expected 2 coordinates, got %d", len(coords))
	}
	return [2]float64{coords[0], coords[1]}, nil
}

func (a *App) handleBrowserRuntime(w http.ResponseWriter, r *http.Request) {
	body, err := readBrowserBody(r, 4<<20)
	if err != nil {
		respondBrowserError(w, http.StatusUnprocessableEntity, "TypeError", err.Error())
		return
	}
	var req browserRuntimeRequest
	if err := json.Unmarshal(body, &req); err != nil {
		respondBrowserError(w, http.StatusUnprocessableEntity, "TypeError", "invalid runtime request: "+err.Error())
		return
	}
	if req.Object == nil || req.Method == nil {
		respondBrowserError(w, http.StatusUnprocessableEntity, "TypeError", "missing object or method")
		return
	}
	// Call object 0, CallBinding method 0: a generated JS binding invocation.
	if *req.Object == 0 && *req.Method == 0 {
		a.handleBrowserBindingCall(w, req.Args)
		return
	}
	// Other runtime objects (events emit, clipboard, window, ...) are not
	// needed by TarkovMapTracker in a browser; acknowledge them.
	respondBrowserJSON(w, http.StatusOK, map[string]any{})
}

func (a *App) handleBrowserBindingCall(w http.ResponseWriter, rawArgs json.RawMessage) {
	var call browserBindingCall
	if err := json.Unmarshal(rawArgs, &call); err != nil {
		respondBrowserError(w, http.StatusUnprocessableEntity, "TypeError", "invalid call options: "+err.Error())
		return
	}
	result, err := a.dispatchBrowserBinding(call.MethodID, call.Args)
	if err != nil {
		respondBrowserError(w, http.StatusUnprocessableEntity, "RuntimeError", err.Error())
		return
	}
	if result == nil {
		respondBrowserJSON(w, http.StatusOK, map[string]any{})
		return
	}
	respondBrowserJSON(w, http.StatusOK, result)
}

func (a *App) dispatchBrowserBinding(id uint32, args []json.RawMessage) (any, error) {
	switch id {
	case browserMethodIDs["FetchConfig"]:
		return a.FetchConfig(), nil
	case browserMethodIDs["FetchCurrentGlobalMapData"]:
		return a.FetchCurrentGlobalMapData(), nil
	case browserMethodIDs["FetchCurrentMapPOIs"]:
		return a.FetchCurrentMapPOIs(), nil
	case browserMethodIDs["GetAllPlayersLocation"]:
		return a.GetAllPlayersLocation(), nil
	case browserMethodIDs["GetMapsObjects"]:
		return a.GetMapsObjects(), nil
	case browserMethodIDs["GetVersionInfo"]:
		return a.GetVersionInfo(), nil
	case browserMethodIDs["SetInternalMapDimensions"]:
		var width, height int
		if err := decodeBrowserArgs(args, &width, &height); err != nil {
			return nil, err
		}
		a.SetInternalMapDimensions(width, height)
		return nil, nil
	case browserMethodIDs["ChangeMap"]:
		var name string
		if err := decodeBrowserArgs(args, &name); err != nil {
			return nil, err
		}
		a.ChangeMap(name)
		return nil, nil
	case browserMethodIDs["ClearLocationHistory"]:
		if len(args) != 0 {
			return nil, fmt.Errorf("expected 0 arguments, got %d", len(args))
		}
		a.ClearLocationHistory()
		return nil, nil
	case browserMethodIDs["SetDisplayFilter"]:
		var key string
		var value bool
		if err := decodeBrowserArgs(args, &key, &value); err != nil {
			return nil, err
		}
		a.SetDisplayFilter(key, value)
		return nil, nil
	case browserMethodIDs["PushConfig"]:
		var cfg config.Config
		if err := decodeBrowserArgs(args, &cfg); err != nil {
			return nil, err
		}
		a.PushConfig(&cfg)
		return nil, nil
	case browserMethodIDs["SaveOptUsername"]:
		var v string
		if err := decodeBrowserArgs(args, &v); err != nil {
			return nil, err
		}
		a.SaveOptUsername(v)
		return nil, nil
	case browserMethodIDs["SaveOptLocale"]:
		var v string
		if err := decodeBrowserArgs(args, &v); err != nil {
			return nil, err
		}
		a.SaveOptLocale(v)
		return nil, nil
	case browserMethodIDs["SaveOptScreenshotsPath"]:
		var v string
		if err := decodeBrowserArgs(args, &v); err != nil {
			return nil, err
		}
		a.SaveOptScreenshotsPath(v)
		return nil, nil
	case browserMethodIDs["SaveOptBrowserEnabled"]:
		var v bool
		if err := decodeBrowserArgs(args, &v); err != nil {
			return nil, err
		}
		if err := a.SaveOptBrowserEnabled(v); err != nil {
			return nil, err
		}
		return nil, nil
	case browserMethodIDs["SaveConfig"]:
		a.SaveConfig()
		return nil, nil
	case browserMethodIDs["SetClearLogsOnExit"]:
		var v bool
		if err := decodeBrowserArgs(args, &v); err != nil {
			return nil, err
		}
		a.SetClearLogsOnExit(v)
		return nil, nil
	case browserMethodIDs["SetClearAllDataOnExit"]:
		var v bool
		if err := decodeBrowserArgs(args, &v); err != nil {
			return nil, err
		}
		a.SetClearAllDataOnExit(v)
		return nil, nil
	case browserMethodIDs["GetCustomPOIInformations"]:
		var name string
		if err := decodeBrowserArgs(args, &name); err != nil {
			return nil, err
		}
		return a.GetCustomPOIInformations(name), nil
	case browserMethodIDs["AddCustomPOI"]:
		if len(args) != 3 {
			return nil, fmt.Errorf("expected 3 arguments, got %d", len(args))
		}
		var name, description string
		if err := decodeBrowserArgs(args[:2], &name, &description); err != nil {
			return nil, err
		}
		coords, err := decodeBrowserCoords(args[2])
		if err != nil {
			return nil, fmt.Errorf("argument 3: %w", err)
		}
		a.AddCustomPOI(name, description, coords)
		return nil, nil
	case browserMethodIDs["RemoveCustomPOI"]:
		var name string
		if err := decodeBrowserArgs(args, &name); err != nil {
			return nil, err
		}
		a.RemoveCustomPOI(name)
		return nil, nil
	case browserMethodIDs["ChangeNameCustomPOI"]:
		var oldName, newName string
		if err := decodeBrowserArgs(args, &oldName, &newName); err != nil {
			return nil, err
		}
		a.ChangeNameCustomPOI(oldName, newName)
		return nil, nil
	case browserMethodIDs["ChangeDescriptionCustomPOI"]:
		var name, description string
		if err := decodeBrowserArgs(args, &name, &description); err != nil {
			return nil, err
		}
		a.ChangeDescriptionCustomPOI(name, description)
		return nil, nil
	case browserMethodIDs["ChangeCoordinatesCustomPOI"]:
		if len(args) != 2 {
			return nil, fmt.Errorf("expected 2 arguments, got %d", len(args))
		}
		var name string
		if err := decodeBrowserArgs(args[:1], &name); err != nil {
			return nil, err
		}
		coords, err := decodeBrowserCoords(args[1])
		if err != nil {
			return nil, fmt.Errorf("argument 2: %w", err)
		}
		a.ChangeCoordinatesCustomPOI(name, coords)
		return nil, nil
	case browserMethodIDs["SaveCustomPOIs"]:
		a.SaveCustomPOIs()
		return nil, nil
	case browserMethodIDs["OpenURL"]:
		var u string
		if err := decodeBrowserArgs(args, &u); err != nil {
			return nil, err
		}
		a.OpenURL(u)
		return nil, nil
	case browserMethodIDs["OpenGitHubInBrowser"]:
		a.OpenGitHubInBrowser()
		return nil, nil
	case browserMethodIDs["OpenScreenshotsFolder"]:
		a.OpenScreenshotsFolder()
		return nil, nil
	case browserMethodIDs["OpenLogsFolder"]:
		a.OpenLogsFolder()
		return nil, nil
	case browserMethodIDs["OpenBrowserApp"]:
		if err := a.OpenBrowserApp(); err != nil {
			return nil, err
		}
		return nil, nil
	case browserMethodIDs["ShutdownApp"]:
		a.ShutdownApp()
		return nil, nil
	default:
		return nil, fmt.Errorf("unknown bound method id %d", id)
	}
}

func (a *App) handleBrowserEvents(w http.ResponseWriter, r *http.Request) {
	fl, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming unsupported", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache, no-transform")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")

	events, unsubscribe := eventbus.Subscribe()
	defer unsubscribe()

	_, _ = io.WriteString(w, "retry: 1000\n\n: connected\n\n")
	for _, msg := range a.browserSnapshotEvents() {
		_, _ = fmt.Fprintf(w, "data: %s\n\n", msg)
	}
	fl.Flush()

	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()
	heartbeat := []byte(`{"name":"tmt:keepalive","data":null}`)
	for {
		select {
		case <-r.Context().Done():
			return
		case msg, ok := <-events:
			if !ok {
				return
			}
			_, _ = fmt.Fprintf(w, "data: %s\n\n", msg)
			fl.Flush()
		case <-ticker.C:
			_, _ = fmt.Fprintf(w, "data: %s\n\n", heartbeat)
			fl.Flush()
		}
	}
}

// browserSnapshotEvents returns the current map/player/time state so a
// reconnecting browser catches up after missed events.
func (a *App) browserSnapshotEvents() [][]byte {
	config.Mutex.Lock()
	currentMap := config.Current.CurrentMap
	timeString := formatBrowserTime(config.Current.UserLastLocation.Time)
	config.Mutex.Unlock()

	events := make([][]byte, 0, 3)
	appendEvent := func(name string, data any) {
		if msg, err := json.Marshal(eventbus.Event{Name: name, Data: data}); err == nil {
			events = append(events, msg)
		}
	}
	if currentMap != "" {
		appendEvent("tmt:map:map-change", currentMap)
	}
	appendEvent("tmt:map:player-change", a.GetAllPlayersLocation())
	if timeString != "" {
		appendEvent("tmt:map:time-change", timeString)
	}
	return events
}

func formatBrowserTime(d time.Duration) string {
	if d == 0 {
		return ""
	}
	hours := int(d.Hours())
	minutes := int(d.Minutes()) % 60
	return fmt.Sprintf("%02d:%02d", hours, minutes)
}

func readBrowserBody(r *http.Request, limit int64) ([]byte, error) {
	b, err := io.ReadAll(io.LimitReader(r.Body, limit+1))
	if err != nil {
		return nil, fmt.Errorf("read body: %w", err)
	}
	if int64(len(b)) > limit {
		return nil, fmt.Errorf("request body exceeds %d bytes", limit)
	}
	return b, nil
}

func respondBrowserJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(v)
}

func respondBrowserError(w http.ResponseWriter, code int, kind, message string) {
	respondBrowserJSON(w, code, map[string]string{"kind": kind, "message": message})
}
