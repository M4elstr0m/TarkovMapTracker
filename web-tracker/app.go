package main

import (
	"bytes"
	"crypto/subtle"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"hash/fnv"
	"io"
	"io/fs"
	"log"
	"math"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"
)

const appVersion = "0.3.0"

const (
	maxHistory      = 9
	wailsClientFQN  = "github.com/M4elstr0m/TarkovMapTracker/backend/client.App."
	upstreamRepoURL = "https://github.com/M4elstr0m/TarkovMapTracker"
)

//go:embed assets web
var embeddedFS embed.FS

// ---------- upstream-compatible models ----------

type SystemWindow struct {
	W int `json:"w"`
	H int `json:"h"`
	X int `json:"x"`
	Y int `json:"y"`
}

type LastLocation struct {
	X        float64       `json:"x"`
	Y        float64       `json:"y"`
	Z        float64       `json:"z"`
	Qx       float64       `json:"qx"`
	Qy       float64       `json:"qy"`
	Qz       float64       `json:"qz"`
	Qw       float64       `json:"qw"`
	Time     time.Duration `json:"time"`
	Rotation bool          `json:"rotation"`
	Valid    bool          `json:"valid"`
}

// Config mirrors the JSON shape produced by the original backend's
// backend/config.Config, so the original frontend can be served unchanged.
type Config struct {
	AppUsageCount                                 uint                     `json:"app_usage_count"`
	SystemWindow                                  SystemWindow             `json:"system_window"`
	Username                                      string                   `json:"username"`
	ScreenshotsPath                               string                   `json:"screenshots_path"`
	CurrentMap                                    string                   `json:"current_map"`
	Locale                                        string                   `json:"locale"`
	AutoFindPlayer                                bool                     `json:"auto_find_player"`
	ZoomLevelMin                                  uint                     `json:"zoom_level_min"`
	ZoomLevelMax                                  uint                     `json:"zoom_level_max"`
	UserLastLocation                              LastLocation             `json:"user_last_location"`
	UserLastHistory                               [maxHistory]LastLocation `json:"user_last_history"`
	MapDisplayFilter_Player_SelfHistory           bool                     `json:"mapdisplayfilter_player_selfHistory"`
	MapDisplayFilter_Player_FriendlyPlayer        bool                     `json:"mapdisplayfilter_player_friendlyPlayer"`
	MapDisplayFilter_Player_FriendlyPlayerHistory bool                     `json:"mapdisplayfilter_player_friendlyPlayerHistory"`
	MapDisplayFilter_POI_ExtractPmc               bool                     `json:"mapdisplayfilter_poi_extractPmc"`
	MapDisplayFilter_POI_ExtractShared            bool                     `json:"mapdisplayfilter_poi_extractShared"`
	MapDisplayFilter_POI_ExtractScav              bool                     `json:"mapdisplayfilter_poi_extractScav"`
	MapDisplayFilter_POI_ExtractTransit           bool                     `json:"mapdisplayfilter_poi_extractTransit"`
	MapDisplayFilter_POI_SpawnPmc                 bool                     `json:"mapdisplayfilter_poi_spawnPmc"`
	MapDisplayFilter_POI_LootBankCashRegister     bool                     `json:"mapdisplayfilter_poi_lootBankCashRegister"`
	MapDisplayFilter_POI_LootBankSafe             bool                     `json:"mapdisplayfilter_poi_lootBankSafe"`
	MapDisplayFilter_POI_LootBuriedBarrelCache    bool                     `json:"mapdisplayfilter_poi_lootBuriedBarrelCache"`
	MapDisplayFilter_POI_LootCashRegister         bool                     `json:"mapdisplayfilter_poi_lootCashRegister"`
	MapDisplayFilter_POI_LootCivilianBody         bool                     `json:"mapdisplayfilter_poi_lootCivilianBody"`
	MapDisplayFilter_POI_LootDeadScav             bool                     `json:"mapdisplayfilter_poi_lootDeadScav"`
	MapDisplayFilter_POI_LootDrawer               bool                     `json:"mapdisplayfilter_poi_lootDrawer"`
	MapDisplayFilter_POI_LootDuffleBag            bool                     `json:"mapdisplayfilter_poi_lootDuffleBag"`
	MapDisplayFilter_POI_LootGrenadeBox           bool                     `json:"mapdisplayfilter_poi_lootGrenadeBox"`
	MapDisplayFilter_POI_LootGroundCache          bool                     `json:"mapdisplayfilter_poi_lootGroundCache"`
	MapDisplayFilter_POI_LootJacket               bool                     `json:"mapdisplayfilter_poi_lootJacket"`
	MapDisplayFilter_POI_LootLabTechnicianBody    bool                     `json:"mapdisplayfilter_poi_lootLabTechnicianBody"`
	MapDisplayFilter_POI_LootMedbagSmu06          bool                     `json:"mapdisplayfilter_poi_lootMedbagSmu06"`
	MapDisplayFilter_POI_LootMedcase              bool                     `json:"mapdisplayfilter_poi_lootMedcase"`
	MapDisplayFilter_POI_LootMedicalSupplyCrate   bool                     `json:"mapdisplayfilter_poi_lootMedicalSupplyCrate"`
	MapDisplayFilter_POI_LootPcBlock              bool                     `json:"mapdisplayfilter_poi_lootPcBlock"`
	MapDisplayFilter_POI_LootPlasticSuitcase      bool                     `json:"mapdisplayfilter_poi_lootPlasticSuitcase"`
	MapDisplayFilter_POI_LootPmcBody              bool                     `json:"mapdisplayfilter_poi_lootPmcBody"`
	MapDisplayFilter_POI_LootRationSupplyCrate    bool                     `json:"mapdisplayfilter_poi_lootRationSupplyCrate"`
	MapDisplayFilter_POI_LootSafe                 bool                     `json:"mapdisplayfilter_poi_lootSafe"`
	MapDisplayFilter_POI_LootScavBody             bool                     `json:"mapdisplayfilter_poi_lootScavBody"`
	MapDisplayFilter_POI_LootShturmansStash       bool                     `json:"mapdisplayfilter_poi_lootShturmansStash"`
	MapDisplayFilter_POI_LootTechnicalSupplyCrate bool                     `json:"mapdisplayfilter_poi_lootTechnicalSupplyCrate"`
	MapDisplayFilter_POI_LootToolbox              bool                     `json:"mapdisplayfilter_poi_lootToolbox"`
	MapDisplayFilter_POI_LootWeaponBox            bool                     `json:"mapdisplayfilter_poi_lootWeaponBox"`
	MapDisplayFilter_POI_LootWoodenAmmoBox        bool                     `json:"mapdisplayfilter_poi_lootWoodenAmmoBox"`
	MapDisplayFilter_POI_LootWoodenCrate          bool                     `json:"mapdisplayfilter_poi_lootWoodenCrate"`
	MapDisplayFilter_POI_BtrStop                  bool                     `json:"mapdisplayfilter_poi_btrStop"`
	MapDisplayFilter_POI_Custom                   bool                     `json:"mapdisplayfilter_poi_custom"`
}

type VersionInfo struct {
	IsLatest   bool   `json:"is_latest"`
	CurrentTag string `json:"current_tag"`
	LatestTag  string `json:"latest_tag"`
	Body       string `json:"body"`
}

type ReactCoord struct {
	X int     `json:"x"`
	Y int     `json:"y"`
	R float64 `json:"r"`
}

type ReactPOI struct {
	Type        string     `json:"type"`
	Name        string     `json:"name"`
	Description string     `json:"description"`
	Coordinates ReactCoord `json:"coordinates"`
}

type ReactPlayer struct {
	Username string       `json:"username"`
	X        float64      `json:"x"`
	Y        float64      `json:"y"`
	R        float64      `json:"r"`
	Valid    bool         `json:"valid"`
	IsSelf   bool         `json:"is_self"`
	History  []ReactCoord `json:"history"`
}

type CustomPOIInfo struct {
	Name        string     `json:"name"`
	Description string     `json:"description"`
	Coordinates [2]float64 `json:"coordinates"`
}

type POI struct {
	Type        string
	Name        string
	Description string
	X           float64
	Z           float64
}

type HistoryPoint struct {
	X float64
	Z float64
	R float64
}

type PlayerState struct {
	Valid          bool
	X, Y, Z        float64
	Qx, Qy, Qz, Qw float64
	Yaw            float64
	MarkerR        float64
	TimeHours      float64
	Time           string
	History        []HistoryPoint
}

type Pin struct {
	Map         string  `json:"map"`
	Name        string  `json:"name"`
	Description string  `json:"description,omitempty"`
	X           float64 `json:"x"`
	Z           float64 `json:"z"`
}

// ---------- app ----------

type App struct {
	mu              sync.RWMutex
	dataDir         string
	token           string
	cfg             Config
	maps            map[string]MapGlobal
	mapOrder        []string
	pois            map[string][]POI
	pins            []Pin
	width, height   float64
	player          PlayerState
	hub             *eventHub
	clearLogsOnExit bool
	clearAllOnExit  bool
	requestShutdown func()
}

func defaultScreenshotsPath() string {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return ""
	}
	p := filepath.Join(home, "Documents", "Escape from Tarkov", "Screenshots")
	if runtime.GOOS == "windows" {
		return p
	}
	if st, err := os.Stat(p); err == nil && st.IsDir() {
		return p
	}
	return ""
}

func setFilterField(cfg *Config, key string, value bool) bool {
	rv := reflect.ValueOf(cfg).Elem()
	rt := rv.Type()
	for i := 0; i < rt.NumField(); i++ {
		sf := rt.Field(i)
		tag := strings.Split(sf.Tag.Get("json"), ",")[0]
		if tag == key && sf.Type.Kind() == reflect.Bool {
			rv.Field(i).SetBool(value)
			return true
		}
	}
	return false
}

func setAllFilters(cfg *Config, value bool) {
	rv := reflect.ValueOf(cfg).Elem()
	rt := rv.Type()
	for i := 0; i < rt.NumField(); i++ {
		sf := rt.Field(i)
		tag := strings.Split(sf.Tag.Get("json"), ",")[0]
		if strings.HasPrefix(tag, "mapdisplayfilter_") && sf.Type.Kind() == reflect.Bool {
			rv.Field(i).SetBool(value)
		}
	}
}

func defaultConfig(mapOrder []string) Config {
	cfg := Config{
		AppUsageCount:   1,
		SystemWindow:    SystemWindow{W: 1037, H: 574, X: 275, Y: 75},
		Username:        "Anonymous",
		ScreenshotsPath: defaultScreenshotsPath(),
		CurrentMap:      mapOrder[0],
		Locale:          "en",
		AutoFindPlayer:  false,
		ZoomLevelMin:    1,
		ZoomLevelMax:    10,
	}
	setAllFilters(&cfg, true)
	return cfg
}

func NewApp(dataDir, token string) (*App, error) {
	if dataDir == "" {
		return nil, errors.New("empty data directory")
	}
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		return nil, fmt.Errorf("create data dir: %w", err)
	}

	maps, mapOrder, err := loadMaps()
	if err != nil {
		return nil, err
	}
	pois, err := loadPOIs()
	if err != nil {
		return nil, err
	}

	cfg := defaultConfig(mapOrder)
	configPath := filepath.Join(dataDir, "config.json")
	if b, err := os.ReadFile(configPath); err == nil {
		if err := json.Unmarshal(b, &cfg); err != nil {
			log.Printf("config: ignoring invalid %s: %v", configPath, err)
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		log.Printf("config: read %s: %v", configPath, err)
	}
	if _, ok := maps[cfg.CurrentMap]; !ok {
		cfg.CurrentMap = mapOrder[0]
	}
	cfg.ScreenshotsPath = normalizeUserPath(cfg.ScreenshotsPath)
	if cfg.ZoomLevelMin == 0 {
		cfg.ZoomLevelMin = 1
	}
	if cfg.ZoomLevelMax <= cfg.ZoomLevelMin {
		cfg.ZoomLevelMax = cfg.ZoomLevelMin + 9
	}
	if cfg.Locale == "" {
		cfg.Locale = "en"
	}

	app := &App{
		dataDir:  dataDir,
		token:    token,
		cfg:      cfg,
		maps:     maps,
		mapOrder: mapOrder,
		pois:     pois,
		hub:      newEventHub(),
	}

	pinsPath := filepath.Join(dataDir, "pins.json")
	if b, err := os.ReadFile(pinsPath); err == nil {
		var pins []Pin
		if err := json.Unmarshal(b, &pins); err != nil {
			log.Printf("pins: ignoring invalid %s: %v", pinsPath, err)
		} else {
			for _, p := range pins {
				if _, ok := maps[p.Map]; ok && strings.TrimSpace(p.Name) != "" && isFinite(p.X) && isFinite(p.Z) {
					app.pins = append(app.pins, p)
				}
			}
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		log.Printf("pins: read %s: %v", pinsPath, err)
	}

	app.syncPlayerLocked()
	if err := app.saveConfig(); err != nil {
		log.Printf("config: save: %v", err)
	}
	return app, nil
}

func loadMaps() (map[string]MapGlobal, []string, error) {
	b, err := embeddedFS.ReadFile("assets/maps/global.json")
	if err != nil {
		return nil, nil, fmt.Errorf("read embedded map metadata: %w", err)
	}
	raw := map[string]MapGlobal{}
	if err := json.Unmarshal(b, &raw); err != nil {
		return nil, nil, fmt.Errorf("parse embedded map metadata: %w", err)
	}
	maps := make(map[string]MapGlobal, len(raw))
	for key, m := range raw {
		if m.Name == "" {
			m.Name = key
		}
		if m.DisplayName == "" {
			m.DisplayName = strings.ToUpper(m.Name[:1]) + m.Name[1:]
		}
		if !m.ValidRotation() || m.XRange() <= 0 || m.ZRange() <= 0 {
			return nil, nil, fmt.Errorf("invalid map metadata for %q", key)
		}
		maps[key] = m
	}
	if len(maps) == 0 {
		return nil, nil, errors.New("no maps embedded")
	}
	order := make([]string, 0, len(maps))
	for k := range maps {
		order = append(order, k)
	}
	sort.Slice(order, func(i, j int) bool {
		return maps[order[i]].Name < maps[order[j]].Name
	})
	return maps, order, nil
}

type rawPOI struct {
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Coordinates []float64 `json:"coordinates"`
}

func loadPOIs() (map[string][]POI, error) {
	entries, err := fs.ReadDir(embeddedFS, "assets/pois")
	if err != nil {
		return nil, fmt.Errorf("read embedded POIs: %w", err)
	}
	pois := map[string][]POI{}
	for _, ent := range entries {
		if ent.IsDir() || !strings.HasSuffix(strings.ToLower(ent.Name()), ".json") {
			continue
		}
		typ := strings.TrimSuffix(ent.Name(), filepath.Ext(ent.Name()))
		b, err := embeddedFS.ReadFile("assets/pois/" + ent.Name())
		if err != nil {
			return nil, fmt.Errorf("read embedded POI file %s: %w", ent.Name(), err)
		}
		byMap := map[string][]rawPOI{}
		if err := json.Unmarshal(b, &byMap); err != nil {
			return nil, fmt.Errorf("parse embedded POI file %s: %w", ent.Name(), err)
		}
		for mapName, items := range byMap {
			for _, it := range items {
				if len(it.Coordinates) < 2 || !isFinite(it.Coordinates[0]) || !isFinite(it.Coordinates[1]) {
					continue
				}
				pois[mapName] = append(pois[mapName], POI{
					Type:        typ,
					Name:        it.Name,
					Description: it.Description,
					X:           it.Coordinates[0],
					Z:           it.Coordinates[1],
				})
			}
		}
	}
	return pois, nil
}

func isFinite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

func normalizeUserPath(p string) string {
	p = strings.TrimSpace(p)
	p = strings.Trim(p, `"'`)
	if p == "" {
		return ""
	}
	if p == "~" {
		if home, err := os.UserHomeDir(); err == nil {
			return home
		}
	}
	if strings.HasPrefix(p, "~/") || strings.HasPrefix(p, `~\`) {
		if home, err := os.UserHomeDir(); err == nil {
			return filepath.Join(home, p[2:])
		}
	}
	return filepath.Clean(p)
}

func (a *App) configPath() string { return filepath.Join(a.dataDir, "config.json") }
func (a *App) pinsPath() string   { return filepath.Join(a.dataDir, "pins.json") }

func (a *App) saveConfig() error {
	a.mu.RLock()
	cfg := a.cfg
	a.mu.RUnlock()
	return writeJSONAtomic(a.configPath(), cfg)
}

func (a *App) saveConfigLocked() error {
	return writeJSONAtomic(a.configPath(), a.cfg)
}

func (a *App) savePinsLocked() error {
	pins := a.pins
	if pins == nil {
		pins = []Pin{}
	}
	return writeJSONAtomic(a.pinsPath(), pins)
}

func writeJSONAtomic(path string, v any) error {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	b = append(b, '\n')
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}

func (a *App) Config() Config {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.cfg
}

// ---------- coordinate conversion / player state ----------

func (a *App) effectiveDimsLocked(meta MapGlobal) (float64, float64) {
	if a.width > 0 && a.height > 0 {
		return a.width, a.height
	}
	h := 1000.0
	w := h * meta.Aspect()
	if w <= 0 || math.IsNaN(w) || math.IsInf(w, 0) {
		w = 1000
	}
	return w, h
}

func (a *App) toPixelLocked(x, z float64, meta MapGlobal) (int, int) {
	w, h := a.effectiveDimsLocked(meta)
	px, py, ok := meta.WorldToLocal(x, z, w, h)
	if !ok {
		return 0, 0
	}
	return int(math.Round(px)), int(math.Round(py))
}

func (a *App) syncPlayerLocked() {
	meta, ok := a.maps[a.cfg.CurrentMap]
	if !ok {
		a.player = PlayerState{History: []HistoryPoint{}}
		return
	}
	loc := a.cfg.UserLastLocation
	if !loc.Valid {
		a.player = PlayerState{History: []HistoryPoint{}}
		return
	}
	yaw := YawDegrees(loc.Qx, loc.Qy, loc.Qz, loc.Qw)
	timeHours := float64(loc.Time) / float64(time.Hour)
	hist := make([]HistoryPoint, 0, maxHistory)
	// UserLastHistory[0] is the most recent previous location; history for
	// rendering is kept oldest -> newest.
	for i := maxHistory - 1; i >= 0; i-- {
		h := a.cfg.UserLastHistory[i]
		if !h.Valid {
			continue
		}
		hy := YawDegrees(h.Qx, h.Qy, h.Qz, h.Qw)
		hist = append(hist, HistoryPoint{X: h.X, Z: h.Z, R: meta.MarkerRotation(hy)})
	}
	a.player = PlayerState{
		Valid:     true,
		X:         loc.X,
		Y:         loc.Y,
		Z:         loc.Z,
		Qx:        loc.Qx,
		Qy:        loc.Qy,
		Qz:        loc.Qz,
		Qw:        loc.Qw,
		Yaw:       yaw,
		MarkerR:   meta.MarkerRotation(yaw),
		TimeHours: timeHours,
		Time:      formatGameTime(timeHours),
		History:   hist,
	}
}

func (a *App) playersLocked() []ReactPlayer {
	out := make([]ReactPlayer, 0, 1)
	if !a.player.Valid {
		return out
	}
	meta, ok := a.maps[a.cfg.CurrentMap]
	if !ok {
		return out
	}
	w, h := a.effectiveDimsLocked(meta)
	px, py, ok := meta.WorldToLocal(a.player.X, a.player.Z, w, h)
	if !ok {
		return out
	}
	history := make([]ReactCoord, 0, len(a.player.History))
	for i := len(a.player.History) - 1; i >= 0; i-- {
		hp := a.player.History[i]
		hx, hy, ok := meta.WorldToLocal(hp.X, hp.Z, w, h)
		if !ok {
			continue
		}
		history = append(history, ReactCoord{
			X: int(math.Round(hx)),
			Y: int(math.Round(hy)),
			R: hp.R,
		})
	}
	out = append(out, ReactPlayer{
		Username: a.cfg.Username,
		X:        px,
		Y:        py,
		R:        a.player.MarkerR,
		Valid:    true,
		IsSelf:   true,
		History:  history,
	})
	return out
}

func (a *App) currentMapPOIsLocked() map[string][]ReactPOI {
	out := map[string][]ReactPOI{}
	meta, ok := a.maps[a.cfg.CurrentMap]
	if !ok {
		return out
	}
	w, h := a.effectiveDimsLocked(meta)
	for _, p := range a.pois[a.cfg.CurrentMap] {
		px, py, ok := meta.WorldToLocal(p.X, p.Z, w, h)
		if !ok {
			continue
		}
		out[p.Type] = append(out[p.Type], ReactPOI{
			Type:        p.Type,
			Name:        p.Name,
			Description: p.Description,
			Coordinates: ReactCoord{X: int(math.Round(px)), Y: int(math.Round(py)), R: 0},
		})
	}
	for _, p := range a.pins {
		if p.Map != a.cfg.CurrentMap {
			continue
		}
		px, py, ok := meta.WorldToLocal(p.X, p.Z, w, h)
		if !ok {
			continue
		}
		out["custom"] = append(out["custom"], ReactPOI{
			Type:        "custom",
			Name:        p.Name,
			Description: p.Description,
			Coordinates: ReactCoord{X: int(math.Round(px)), Y: int(math.Round(py)), R: 0},
		})
	}
	return out
}

func (a *App) setCurrentMapLocked(name string) {
	a.cfg.CurrentMap = name
	a.cfg.UserLastLocation = LastLocation{}
	a.cfg.UserLastHistory = [maxHistory]LastLocation{}
	a.player = PlayerState{History: []HistoryPoint{}}
}

// ApplyScreenshot applies a parsed screenshot from the watcher or /api/ingest.
func (a *App) ApplyScreenshot(d ScreenshotData, mapOverride string) error {
	a.mu.Lock()
	mapChanged := false
	if mapOverride != "" {
		if _, ok := a.maps[mapOverride]; !ok {
			a.mu.Unlock()
			return fmt.Errorf("unknown map %q", mapOverride)
		}
		if mapOverride != a.cfg.CurrentMap {
			a.setCurrentMapLocked(mapOverride)
			mapChanged = true
		}
	}
	meta, ok := a.maps[a.cfg.CurrentMap]
	if !ok {
		a.mu.Unlock()
		return fmt.Errorf("unknown current map %q", a.cfg.CurrentMap)
	}
	if !meta.ValidRotation() {
		a.mu.Unlock()
		return fmt.Errorf("map %q has unsupported rotation %d", meta.Name, meta.CoordinatesRotation)
	}

	old := a.cfg.UserLastLocation
	if old.Valid {
		copy(a.cfg.UserLastHistory[1:], a.cfg.UserLastHistory[:maxHistory-1])
		a.cfg.UserLastHistory[0] = old
	}
	a.cfg.UserLastLocation = LastLocation{
		X:        d.X,
		Y:        d.Y,
		Z:        d.Z,
		Qx:       d.Qx,
		Qy:       d.Qy,
		Qz:       d.Qz,
		Qw:       d.Qw,
		Time:     time.Duration(d.TimeHours * float64(time.Hour)),
		Rotation: true,
		Valid:    true,
	}
	a.syncPlayerLocked()
	players := a.playersLocked()
	mapName := a.cfg.CurrentMap
	timeStr := ""
	if d.HasTime {
		timeStr = formatGameTime(d.TimeHours)
	}
	if err := a.saveConfigLocked(); err != nil {
		log.Printf("config: save after screenshot: %v", err)
	}
	a.mu.Unlock()

	if mapChanged {
		a.Emit("tmt:map:map-change", mapName)
	}
	a.Emit("tmt:map:player-change", players)
	a.Emit("tmt:map:time-change", timeStr)
	return nil
}

// ---------- binding implementations ----------

func (a *App) bindFetchConfig() (Config, error) {
	return a.Config(), nil
}

func (a *App) bindFetchCurrentGlobalMapData() (MapGlobal, error) {
	a.mu.RLock()
	defer a.mu.RUnlock()
	m, ok := a.maps[a.cfg.CurrentMap]
	if !ok {
		return MapGlobal{}, fmt.Errorf("unknown current map %q", a.cfg.CurrentMap)
	}
	return m, nil
}

func (a *App) bindFetchCurrentMapPOIs() (map[string][]ReactPOI, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.currentMapPOIsLocked(), nil
}

func (a *App) bindGetAllPlayersLocation() ([]ReactPlayer, error) {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.playersLocked(), nil
}

func (a *App) bindGetMapsObjects() ([]MapGlobal, error) {
	a.mu.RLock()
	defer a.mu.RUnlock()
	out := make([]MapGlobal, 0, len(a.mapOrder))
	for _, name := range a.mapOrder {
		out = append(out, a.maps[name])
	}
	return out, nil
}

func (a *App) bindGetVersionInfo() (VersionInfo, error) {
	tag := "v3.0.3-browser-" + appVersion
	return VersionInfo{IsLatest: true, CurrentTag: tag, LatestTag: tag, Body: ""}, nil
}

func (a *App) bindSetInternalMapDimensions(width, height float64) error {
	if isFinite(width) && isFinite(height) && width > 0 && height > 0 {
		a.mu.Lock()
		a.width, a.height = width, height
		a.mu.Unlock()
	}
	return nil
}

func (a *App) bindChangeMap(name string) error {
	name = strings.TrimSpace(name)
	a.mu.Lock()
	if _, ok := a.maps[name]; !ok {
		a.mu.Unlock()
		return fmt.Errorf("unknown map %q", name)
	}
	changed := a.cfg.CurrentMap != name
	if changed {
		a.setCurrentMapLocked(name)
		if err := a.saveConfigLocked(); err != nil {
			log.Printf("config: save after map change: %v", err)
		}
	}
	a.mu.Unlock()
	if changed {
		a.Emit("tmt:map:map-change", name)
	}
	return nil
}

func (a *App) bindSetDisplayFilter(key string, value bool) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if !setFilterField(&a.cfg, key, value) {
		return fmt.Errorf("unknown display filter %q", key)
	}
	if err := a.saveConfigLocked(); err != nil {
		return err
	}
	return nil
}

func (a *App) bindPushConfig(in Config) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.cfg.Username = strings.TrimSpace(in.Username)
	a.cfg.ScreenshotsPath = normalizeUserPath(in.ScreenshotsPath)
	a.cfg.Locale = in.Locale
	a.cfg.AutoFindPlayer = in.AutoFindPlayer
	if err := a.saveConfigLocked(); err != nil {
		return err
	}
	return nil
}

func (a *App) bindSaveOptUsername(v string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.cfg.Username = strings.TrimSpace(v)
	return a.saveConfigLocked()
}

func (a *App) bindSaveOptLocale(v string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.cfg.Locale = strings.TrimSpace(v)
	return a.saveConfigLocked()
}

func (a *App) bindSaveOptScreenshotsPath(v string) error {
	p := normalizeUserPath(v)
	a.mu.Lock()
	defer a.mu.Unlock()
	a.cfg.ScreenshotsPath = p
	log.Printf("screenshots folder set to %q", p)
	return a.saveConfigLocked()
}

func (a *App) bindSaveConfig() error {
	if err := a.saveConfig(); err != nil {
		return err
	}
	log.Printf("configuration saved")
	return nil
}

func (a *App) bindSetClearLogsOnExit(v bool) error {
	a.mu.Lock()
	a.clearLogsOnExit = v
	a.mu.Unlock()
	return nil
}

func (a *App) bindSetClearAllDataOnExit(v bool) error {
	a.mu.Lock()
	a.clearAllOnExit = v
	a.mu.Unlock()
	return nil
}

// ---------- custom POIs ----------

func (a *App) findPinLocked(name string) int {
	name = strings.TrimSpace(name)
	for i := range a.pins {
		if a.pins[i].Map == a.cfg.CurrentMap && a.pins[i].Name == name {
			return i
		}
	}
	return -1
}

func (a *App) bindGetCustomPOIInformations(name string) (CustomPOIInfo, error) {
	a.mu.RLock()
	defer a.mu.RUnlock()
	idx := a.findPinLocked(name)
	if idx < 0 {
		return CustomPOIInfo{}, fmt.Errorf("custom POI %q not found", name)
	}
	p := a.pins[idx]
	return CustomPOIInfo{Name: p.Name, Description: p.Description, Coordinates: [2]float64{p.X, p.Z}}, nil
}

func (a *App) bindAddCustomPOI(name, description string, coords []float64) error {
	name = strings.TrimSpace(name)
	description = strings.TrimSpace(description)
	if name == "" {
		return errors.New("pin name cannot be empty")
	}
	if len(coords) < 2 || !isFinite(coords[0]) || !isFinite(coords[1]) {
		return errors.New("pin coordinates are invalid")
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if idx := a.findPinLocked(name); idx >= 0 {
		a.pins[idx].Description = description
		a.pins[idx].X, a.pins[idx].Z = coords[0], coords[1]
	} else {
		a.pins = append(a.pins, Pin{Map: a.cfg.CurrentMap, Name: name, Description: description, X: coords[0], Z: coords[1]})
	}
	return a.savePinsLocked()
}

func (a *App) bindRemoveCustomPOI(name string) error {
	a.mu.Lock()
	idx := a.findPinLocked(name)
	if idx < 0 {
		a.mu.Unlock()
		return fmt.Errorf("custom POI %q not found", name)
	}
	a.pins = append(a.pins[:idx], a.pins[idx+1:]...)
	if err := a.savePinsLocked(); err != nil {
		a.mu.Unlock()
		return err
	}
	a.mu.Unlock()
	a.Emit("tmt:map:fetch-pois", nil)
	return nil
}

func (a *App) bindChangeNameCustomPOI(oldName, newName string) error {
	oldName, newName = strings.TrimSpace(oldName), strings.TrimSpace(newName)
	if newName == "" {
		return errors.New("pin name cannot be empty")
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	idx := a.findPinLocked(oldName)
	if idx < 0 {
		return fmt.Errorf("custom POI %q not found", oldName)
	}
	if oldName == newName {
		return nil
	}
	if other := a.findPinLocked(newName); other >= 0 && other != idx {
		return fmt.Errorf("custom POI %q already exists", newName)
	}
	a.pins[idx].Name = newName
	return a.savePinsLocked()
}

func (a *App) bindChangeDescriptionCustomPOI(name, description string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	idx := a.findPinLocked(name)
	if idx < 0 {
		return fmt.Errorf("custom POI %q not found", name)
	}
	a.pins[idx].Description = strings.TrimSpace(description)
	return a.savePinsLocked()
}

func (a *App) bindChangeCoordinatesCustomPOI(name string, coords []float64) error {
	if len(coords) < 2 || !isFinite(coords[0]) || !isFinite(coords[1]) {
		return errors.New("pin coordinates are invalid")
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	idx := a.findPinLocked(name)
	if idx < 0 {
		return fmt.Errorf("custom POI %q not found", name)
	}
	a.pins[idx].X, a.pins[idx].Z = coords[0], coords[1]
	return a.savePinsLocked()
}

func (a *App) bindSaveCustomPOIs() error {
	a.mu.Lock()
	err := a.savePinsLocked()
	a.mu.Unlock()
	if err != nil {
		return err
	}
	a.Emit("tmt:map:fetch-pois", nil)
	return nil
}

// ---------- OS integration bindings ----------

func (a *App) bindOpenURL(rawURL string) error {
	u := strings.TrimSpace(rawURL)
	lower := strings.ToLower(u)
	if !strings.HasPrefix(lower, "http://") && !strings.HasPrefix(lower, "https://") && !strings.HasPrefix(lower, "mailto:") {
		return fmt.Errorf("invalid URL %q", rawURL)
	}
	if err := openURL(u); err != nil {
		log.Printf("open URL %s: %v", u, err)
	}
	return nil
}

func (a *App) bindOpenGitHubInBrowser() error {
	if err := openURL(upstreamRepoURL); err != nil {
		log.Printf("open GitHub: %v", err)
	}
	return nil
}

func (a *App) bindOpenScreenshotsFolder() error {
	p := a.Config().ScreenshotsPath
	if p == "" {
		log.Printf("open screenshots folder: not configured")
		return nil
	}
	if err := openFolder(p); err != nil {
		log.Printf("open screenshots folder %q: %v", p, err)
	}
	return nil
}

func (a *App) bindOpenLogsFolder() error {
	dir := filepath.Join(a.dataDir, "logs")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		log.Printf("create logs folder: %v", err)
	}
	if err := openFolder(dir); err != nil {
		log.Printf("open logs folder %q: %v", dir, err)
	}
	return nil
}

func (a *App) bindShutdownApp() error {
	a.mu.RLock()
	fn := a.requestShutdown
	a.mu.RUnlock()
	if fn != nil {
		go fn()
	}
	return nil
}

func (a *App) SetShutdownFunc(fn func()) {
	a.mu.Lock()
	a.requestShutdown = fn
	a.mu.Unlock()
}

func (a *App) ExitCleanup() {
	a.mu.RLock()
	clearLogs, clearAll := a.clearLogsOnExit, a.clearAllOnExit
	dataDir := a.dataDir
	a.mu.RUnlock()
	logsDir := filepath.Join(dataDir, "logs")
	if clearLogs || clearAll {
		_ = os.RemoveAll(logsDir)
	}
	if clearAll {
		_ = os.Remove(filepath.Join(dataDir, "config.json"))
		_ = os.Remove(filepath.Join(dataDir, "pins.json"))
	}
}

func openURL(target string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", target)
	case "darwin":
		cmd = exec.Command("open", target)
	default:
		cmd = exec.Command("xdg-open", target)
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	go func() { _ = cmd.Wait() }()
	return nil
}

func openFolder(target string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("explorer.exe", target)
	case "darwin":
		cmd = exec.Command("open", target)
	default:
		cmd = exec.Command("xdg-open", target)
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	go func() { _ = cmd.Wait() }()
	return nil
}

// ---------- events ----------

type eventHub struct {
	mu      sync.Mutex
	clients map[chan []byte]struct{}
}

func newEventHub() *eventHub {
	return &eventHub{clients: map[chan []byte]struct{}{}}
}

func (h *eventHub) subscribe() chan []byte {
	ch := make(chan []byte, 16)
	h.mu.Lock()
	h.clients[ch] = struct{}{}
	h.mu.Unlock()
	return ch
}

func (h *eventHub) unsubscribe(ch chan []byte) {
	h.mu.Lock()
	delete(h.clients, ch)
	h.mu.Unlock()
}

func (h *eventHub) broadcast(msg []byte) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for ch := range h.clients {
		select {
		case ch <- msg:
		default:
			// Slow client: drop oldest and keep the latest event.
			select {
			case <-ch:
			default:
			}
			select {
			case ch <- msg:
			default:
			}
		}
	}
}

type wailsEvent struct {
	Name string `json:"name"`
	Data any    `json:"data"`
}

func eventJSON(name string, data any) []byte {
	msg, err := json.Marshal(wailsEvent{Name: name, Data: data})
	if err != nil {
		log.Printf("event %s: marshal: %v", name, err)
		return nil
	}
	return msg
}

func (a *App) Emit(name string, data any) {
	if msg := eventJSON(name, data); msg != nil {
		a.hub.broadcast(msg)
	}
}

// initialEvents returns a state snapshot so a reconnecting browser catches up
// on map/player changes that happened while its SSE connection was down.
func (a *App) initialEvents() [][]byte {
	cfg := a.Config()
	out := make([][]byte, 0, 3)
	if cfg.CurrentMap != "" {
		if msg := eventJSON("tmt:map:map-change", cfg.CurrentMap); msg != nil {
			out = append(out, msg)
		}
	}
	if players, err := a.bindGetAllPlayersLocation(); err == nil {
		if msg := eventJSON("tmt:map:player-change", players); msg != nil {
			out = append(out, msg)
		}
	}
	if cfg.UserLastLocation.Valid {
		if msg := eventJSON("tmt:map:time-change", formatGameTime(cfg.UserLastLocation.Time.Hours())); msg != nil {
			out = append(out, msg)
		}
	}
	return out
}

// ---------- Wails v3 browser runtime shim ----------

var wailsMethodIDs = map[string]uint32{}

var wailsMethodNames = []string{
	"FetchConfig", "FetchCurrentGlobalMapData", "FetchCurrentMapPOIs", "GetAllPlayersLocation",
	"GetCustomPOIInformations", "GetMapsObjects", "GetVersionInfo", "OpenGitHubInBrowser",
	"OpenLogsFolder", "OpenScreenshotsFolder", "OpenURL", "PushConfig", "RemoveCustomPOI",
	"SaveConfig", "SaveCustomPOIs", "SaveOptLocale", "SaveOptScreenshotsPath", "SaveOptUsername",
	"SetClearLogsOnExit", "SetClearAllDataOnExit", "SetDisplayFilter", "SetInternalMapDimensions",
	"ShutdownApp", "ChangeMap", "ChangeNameCustomPOI", "ChangeDescriptionCustomPOI",
	"ChangeCoordinatesCustomPOI", "AddCustomPOI",
}

func init() {
	for _, name := range wailsMethodNames {
		wailsMethodIDs[name] = fnv32a(wailsClientFQN + name)
	}
}

func fnv32a(s string) uint32 {
	h := fnv.New32a()
	_, _ = h.Write([]byte(s))
	return h.Sum32()
}

type runtimeRequest struct {
	Object *int            `json:"object"`
	Method *int            `json:"method"`
	Args   json.RawMessage `json:"args"`
}

type bindingCall struct {
	CallID   string            `json:"call-id"`
	MethodID uint32            `json:"methodID"`
	ArgList  []json.RawMessage `json:"args"`
}

func decodeBindingArgs(raw []json.RawMessage, dst ...any) error {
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

func (a *App) handleWailsRuntime(w http.ResponseWriter, r *http.Request) {
	body, err := readLimited(r, 4<<20)
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnprocessableEntity)
		return
	}
	var req runtimeRequest
	if err := json.Unmarshal(body, &req); err != nil {
		http.Error(w, "invalid runtime request: "+err.Error(), http.StatusUnprocessableEntity)
		return
	}
	if req.Object == nil || req.Method == nil {
		http.Error(w, "missing object or method", http.StatusUnprocessableEntity)
		return
	}
	// Call object 0, CallBinding method 0: a generated JS binding invocation.
	if *req.Object == 0 && *req.Method == 0 {
		a.handleWailsCall(w, req.Args)
		return
	}
	// Other runtime objects (Events, CancelCall, clipboard, window, ...) are
	// not needed by TarkovMapTracker in a browser; acknowledge them.
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write([]byte("{}"))
}

func (a *App) handleWailsCall(w http.ResponseWriter, rawArgs json.RawMessage) {
	var call bindingCall
	if err := json.Unmarshal(rawArgs, &call); err != nil {
		http.Error(w, "invalid call options: "+err.Error(), http.StatusUnprocessableEntity)
		return
	}
	result, err := a.dispatchBinding(call.MethodID, call.ArgList)
	if err != nil {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusUnprocessableEntity)
		_, _ = io.WriteString(w, err.Error())
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if result == nil {
		_, _ = w.Write([]byte("{}"))
		return
	}
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(result); err != nil {
		log.Printf("encode binding result: %v", err)
	}
}

func (a *App) dispatchBinding(id uint32, args []json.RawMessage) (any, error) {
	switch id {
	case wailsMethodIDs["FetchConfig"]:
		return a.bindFetchConfig()
	case wailsMethodIDs["FetchCurrentGlobalMapData"]:
		return a.bindFetchCurrentGlobalMapData()
	case wailsMethodIDs["FetchCurrentMapPOIs"]:
		return a.bindFetchCurrentMapPOIs()
	case wailsMethodIDs["GetAllPlayersLocation"]:
		return a.bindGetAllPlayersLocation()
	case wailsMethodIDs["GetMapsObjects"]:
		return a.bindGetMapsObjects()
	case wailsMethodIDs["GetVersionInfo"]:
		return a.bindGetVersionInfo()
	case wailsMethodIDs["SetInternalMapDimensions"]:
		var width, height float64
		if err := decodeBindingArgs(args, &width, &height); err != nil {
			return nil, err
		}
		return nil, a.bindSetInternalMapDimensions(width, height)
	case wailsMethodIDs["ChangeMap"]:
		var name string
		if err := decodeBindingArgs(args, &name); err != nil {
			return nil, err
		}
		return nil, a.bindChangeMap(name)
	case wailsMethodIDs["SetDisplayFilter"]:
		var key string
		var value bool
		if err := decodeBindingArgs(args, &key, &value); err != nil {
			return nil, err
		}
		return nil, a.bindSetDisplayFilter(key, value)
	case wailsMethodIDs["PushConfig"]:
		var cfg Config
		if err := decodeBindingArgs(args, &cfg); err != nil {
			return nil, err
		}
		return nil, a.bindPushConfig(cfg)
	case wailsMethodIDs["SaveOptUsername"]:
		var v string
		if err := decodeBindingArgs(args, &v); err != nil {
			return nil, err
		}
		return nil, a.bindSaveOptUsername(v)
	case wailsMethodIDs["SaveOptLocale"]:
		var v string
		if err := decodeBindingArgs(args, &v); err != nil {
			return nil, err
		}
		return nil, a.bindSaveOptLocale(v)
	case wailsMethodIDs["SaveOptScreenshotsPath"]:
		var v string
		if err := decodeBindingArgs(args, &v); err != nil {
			return nil, err
		}
		return nil, a.bindSaveOptScreenshotsPath(v)
	case wailsMethodIDs["SaveConfig"]:
		return nil, a.bindSaveConfig()
	case wailsMethodIDs["SetClearLogsOnExit"]:
		var v bool
		if err := decodeBindingArgs(args, &v); err != nil {
			return nil, err
		}
		return nil, a.bindSetClearLogsOnExit(v)
	case wailsMethodIDs["SetClearAllDataOnExit"]:
		var v bool
		if err := decodeBindingArgs(args, &v); err != nil {
			return nil, err
		}
		return nil, a.bindSetClearAllDataOnExit(v)
	case wailsMethodIDs["GetCustomPOIInformations"]:
		var name string
		if err := decodeBindingArgs(args, &name); err != nil {
			return nil, err
		}
		return a.bindGetCustomPOIInformations(name)
	case wailsMethodIDs["AddCustomPOI"]:
		var name, description string
		var coords []float64
		if err := decodeBindingArgs(args, &name, &description, &coords); err != nil {
			return nil, err
		}
		return nil, a.bindAddCustomPOI(name, description, coords)
	case wailsMethodIDs["RemoveCustomPOI"]:
		var name string
		if err := decodeBindingArgs(args, &name); err != nil {
			return nil, err
		}
		return nil, a.bindRemoveCustomPOI(name)
	case wailsMethodIDs["ChangeNameCustomPOI"]:
		var oldName, newName string
		if err := decodeBindingArgs(args, &oldName, &newName); err != nil {
			return nil, err
		}
		return nil, a.bindChangeNameCustomPOI(oldName, newName)
	case wailsMethodIDs["ChangeDescriptionCustomPOI"]:
		var name, description string
		if err := decodeBindingArgs(args, &name, &description); err != nil {
			return nil, err
		}
		return nil, a.bindChangeDescriptionCustomPOI(name, description)
	case wailsMethodIDs["ChangeCoordinatesCustomPOI"]:
		var name string
		var coords []float64
		if err := decodeBindingArgs(args, &name, &coords); err != nil {
			return nil, err
		}
		return nil, a.bindChangeCoordinatesCustomPOI(name, coords)
	case wailsMethodIDs["SaveCustomPOIs"]:
		return nil, a.bindSaveCustomPOIs()
	case wailsMethodIDs["OpenURL"]:
		var u string
		if err := decodeBindingArgs(args, &u); err != nil {
			return nil, err
		}
		return nil, a.bindOpenURL(u)
	case wailsMethodIDs["OpenGitHubInBrowser"]:
		return nil, a.bindOpenGitHubInBrowser()
	case wailsMethodIDs["OpenScreenshotsFolder"]:
		return nil, a.bindOpenScreenshotsFolder()
	case wailsMethodIDs["OpenLogsFolder"]:
		return nil, a.bindOpenLogsFolder()
	case wailsMethodIDs["ShutdownApp"]:
		return nil, a.bindShutdownApp()
	default:
		return nil, fmt.Errorf("unknown bound method id %d", id)
	}
}

func (a *App) handleWailsEvents(w http.ResponseWriter, r *http.Request) {
	fl, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming unsupported", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache, no-transform")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")
	ch := a.hub.subscribe()
	defer a.hub.unsubscribe(ch)
	_, _ = io.WriteString(w, "retry: 1000\n\n: connected\n\n")
	for _, msg := range a.initialEvents() {
		_, _ = fmt.Fprintf(w, "data: %s\n\n", msg)
	}
	fl.Flush()
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()
	heartbeat := []byte(`{"name":"tmt:keepalive","data":null}`)
	for {
		select {
		case msg := <-ch:
			_, _ = fmt.Fprintf(w, "data: %s\n\n", msg)
			fl.Flush()
		case <-ticker.C:
			_, _ = fmt.Fprintf(w, "data: %s\n\n", heartbeat)
			fl.Flush()
		case <-r.Context().Done():
			return
		}
	}
}

// ---------- ingest & static ----------

type ingestRequest struct {
	Filename string   `json:"filename"`
	Map      string   `json:"map"`
	X        *float64 `json:"x"`
	Y        *float64 `json:"y"`
	Z        *float64 `json:"z"`
	Qx       *float64 `json:"qx"`
	Qy       *float64 `json:"qy"`
	Qz       *float64 `json:"qz"`
	Qw       *float64 `json:"qw"`
	Time     *float64 `json:"time"`
}

func (a *App) handleIngest(w http.ResponseWriter, r *http.Request) {
	if !a.checkIngestToken(r) {
		respondError(w, http.StatusUnauthorized, "invalid or missing ingest token")
		return
	}
	body, err := readLimited(r, 64<<10)
	if err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}
	body = bytes.TrimSpace(body)
	if len(body) == 0 {
		respondError(w, http.StatusBadRequest, "empty request body")
		return
	}
	var req ingestRequest
	if body[0] == '{' || body[0] == '[' {
		if err := json.Unmarshal(body, &req); err != nil {
			respondError(w, http.StatusBadRequest, "invalid JSON: "+err.Error())
			return
		}
	} else {
		req.Filename = string(body)
	}

	mapOverride := strings.TrimSpace(req.Map)
	if strings.TrimSpace(req.Filename) == "" && mapOverride != "" &&
		req.X == nil && req.Y == nil && req.Z == nil &&
		req.Qx == nil && req.Qy == nil && req.Qz == nil && req.Qw == nil {
		if err := a.bindChangeMap(mapOverride); err != nil {
			respondError(w, http.StatusBadRequest, err.Error())
			return
		}
		respondJSON(w, http.StatusAccepted, map[string]any{"ok": true, "map": mapOverride})
		return
	}

	var data ScreenshotData
	if strings.TrimSpace(req.Filename) != "" {
		d, err := ParseScreenshotFilename(req.Filename)
		if err != nil {
			respondError(w, http.StatusBadRequest, err.Error())
			return
		}
		data = d
	} else {
		if req.X == nil || req.Y == nil || req.Z == nil || req.Qx == nil || req.Qy == nil || req.Qz == nil || req.Qw == nil {
			respondError(w, http.StatusBadRequest, "filename or x/y/z/qx/qy/qz/qw required")
			return
		}
		if !isFinite(*req.X) || !isFinite(*req.Y) || !isFinite(*req.Z) || !isFinite(*req.Qx) || !isFinite(*req.Qy) || !isFinite(*req.Qz) || !isFinite(*req.Qw) {
			respondError(w, http.StatusBadRequest, "non-finite coordinate")
			return
		}
		data = ScreenshotData{
			X: *req.X, Y: *req.Y, Z: *req.Z,
			Qx: *req.Qx, Qy: *req.Qy, Qz: *req.Qz, Qw: *req.Qw,
			Filename: "api",
		}
		if req.Time != nil {
			if !isFinite(*req.Time) {
				respondError(w, http.StatusBadRequest, "non-finite time")
				return
			}
			data.TimeHours = *req.Time
			data.HasTime = true
		}
		data.YawDeg = YawDegrees(data.Qx, data.Qy, data.Qz, data.Qw)
	}
	if err := a.ApplyScreenshot(data, mapOverride); err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}
	respondJSON(w, http.StatusAccepted, map[string]any{"ok": true})
}

func (a *App) checkIngestToken(r *http.Request) bool {
	if a.token == "" {
		return true
	}
	got := r.Header.Get("X-TMT-Token")
	if got == "" {
		got = r.URL.Query().Get("token")
	}
	return subtle.ConstantTimeCompare([]byte(got), []byte(a.token)) == 1
}

func (a *App) handleIndex(w http.ResponseWriter, r *http.Request) {
	index, err := embeddedFS.ReadFile("web/index.html")
	if err != nil {
		http.Error(w, "index missing", http.StatusInternalServerError)
		return
	}
	// Inject the browser transport shim before the deferred module script. All
	// other frontend assets are served byte-for-byte as embedded in the app.
	shim := []byte(`<script src="/wails-shim.js"></script>`)
	index = bytes.Replace(index, []byte("</head>"), append(shim, []byte("</head>")...), 1)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(index)
}

func (a *App) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = w.Write([]byte("ok\n"))
	})
	mux.HandleFunc("POST /wails/runtime", a.handleWailsRuntime)
	mux.HandleFunc("GET /wails/events", a.handleWailsEvents)
	mux.HandleFunc("POST /api/ingest", a.handleIngest)
	mux.HandleFunc("GET /{$}", a.handleIndex)
	mux.HandleFunc("GET /index.html", a.handleIndex)

	webSub, err := fs.Sub(embeddedFS, "web")
	if err != nil {
		panic(err)
	}
	assetsSub, err := fs.Sub(embeddedFS, "web/assets")
	if err != nil {
		panic(err)
	}
	mux.Handle("GET /assets/", http.StripPrefix("/assets/", withHeaders(http.FileServerFS(assetsSub), map[string]string{
		"Cache-Control": "public, max-age=86400",
	})))
	mux.Handle("/", withHeaders(http.FileServerFS(webSub), map[string]string{
		"Cache-Control": "no-store",
	}))
	return withHeaders(mux, map[string]string{
		"X-Content-Type-Options": "nosniff",
		"Referrer-Policy":        "no-referrer",
	})
}

func withHeaders(next http.Handler, headers map[string]string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		for k, v := range headers {
			w.Header().Set(k, v)
		}
		next.ServeHTTP(w, r)
	})
}

func respondJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(v)
}

func respondError(w http.ResponseWriter, code int, msg string) {
	respondJSON(w, code, map[string]string{"error": msg})
}

func readLimited(r *http.Request, limit int64) ([]byte, error) {
	b, err := io.ReadAll(io.LimitReader(r.Body, limit+1))
	if err != nil {
		return nil, fmt.Errorf("read body: %w", err)
	}
	if int64(len(b)) > limit {
		return nil, fmt.Errorf("request body exceeds %d bytes", limit)
	}
	return b, nil
}
