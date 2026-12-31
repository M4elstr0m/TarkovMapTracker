package config

import (
	"encoding/json"
	"log"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"time"

	"github.com/M4elstr0m/TarkovMapTracker/backend/utils"
	glu "github.com/M4elstr0m/go-logging-utils"
)

var AppDataFolder string // should be initialized in main.init()
var AppDataFolderIsFallback bool
var LogFilePath string
var MustClearLogsOnExit bool
var MustClearAllDataOnExit bool

var Mutex sync.Mutex

var Current *Config = &Config{}
var CurrentMapDisplayFilters map[string]*bool = Current.GenerateCurrentMapDisplayFiltersDict()

type ConfigOpt string

var (
	// System settings
	DefaultOptAppUsageCount uint                = 0
	DefaultOptSystemWindow  Config_SystemWindow = Config_SystemWindow{
		W: 1037,
		H: 574,
		X: 275,
		Y: 75,
	}

	// User related settings
	DefaultOptUsername string = "Anonymous"
	// // NO DefaultOptScreenshotsPath
	DefaultOptCurrentMap string = "customs"

	DefaultOptLocale string = "en"

	DefaultOptAutoFindPlayer bool = false

	DefaultOptZoomLevelMin uint = 1
	DefaultOptZoomLevelMax uint = 30
	// no setting exposes it, so this stored value can only be the former default
	formerZoomLevelMax uint = 10

	DefaultOptIconScale uint = 100

	DefaultOptShowEdgeNames bool = true
	DefaultOptShowAllNames  bool = false
	DefaultOptShowDistances bool = true
	DefaultOptAutoFloor     bool = true
	DefaultOptAutoRotate    bool = false
	DefaultOptAutoMap       bool = true
	// // NO DefaultOptGameLogsPath, empty means detected

	// Map Display Filters
	DefaultOptMapDisplayFilter bool = true
)

const (
	// System settings
	OptAppUsageCount ConfigOpt = "AppUsageCount"
	OptSystemWindow  ConfigOpt = "SystemWindow"

	// User related settings
	OptUsername        ConfigOpt = "Username"
	OptScreenshotsPath ConfigOpt = "ScreenshotsPath"

	OptCurrentMap ConfigOpt = "CurrentMap"

	OptLocale ConfigOpt = "Locale"

	OptAutoFindPlayer ConfigOpt = "AutoFindPlayer"

	OptZoomLevelMin ConfigOpt = "ZoomLevelMin"
	OptZoomLevelMax ConfigOpt = "ZoomLevelMax"

	OptIconScale ConfigOpt = "IconScale"

	OptShowEdgeNames ConfigOpt = "ShowEdgeNames"
	OptShowAllNames  ConfigOpt = "ShowAllNames"
	OptShowDistances ConfigOpt = "ShowDistances"
	OptAutoFloor     ConfigOpt = "AutoFloor"
	OptAutoRotate    ConfigOpt = "AutoRotate"
	OptAutoMap       ConfigOpt = "AutoMap"
	OptGameLogsPath  ConfigOpt = "GameLogsPath"

	OptTrackedPOIs ConfigOpt = "TrackedPOIs"

	OptRoutes ConfigOpt = "Routes"

	OptUserLastLocation ConfigOpt = "UserLastLocation"
	OptUserLastHistory  ConfigOpt = "UserLastHistory"

	// Map Display Filters
	OptMapDisplayFilter ConfigOpt = "MapDisplayFilter"
)

type Config_SystemWindow struct {
	W int `json:"w"`
	H int `json:"h"`
	X int `json:"x"`
	Y int `json:"y"`
}

// Created to prevent import cycle
//
// Please refer to `coordinates.Coordinates`
type Config_UserLastLocation struct {
	X float64 `json:"x"` // X in-game coordinates
	Y float64 `json:"y"` // Y in-game coordinates
	Z float64 `json:"z"` // Z in-game coordinates

	Qx float64 `json:"qx"` // Quaternion on X
	Qy float64 `json:"qy"` // Quaternion on Y
	Qz float64 `json:"qz"` // Quaternion on Z
	Qw float64 `json:"qw"` // Quaternion on W

	Time time.Duration `json:"time"` // In-game time

	Rotation bool `json:"rotation"` // If rotation matters for this object
	Valid    bool `json:"valid"`    // Is the data safe to use

	Map     string `json:"map"`      // empty when unknown
	TakenAt int64  `json:"taken_at"` // unix seconds
}

type Config struct {
	// System settings (internal modifications)
	AppUsageCount uint                `json:"app_usage_count"`
	SystemWindow  Config_SystemWindow `json:"system_window"`

	// User related settings (user modifications)

	// // Settings panel
	Username        string `json:"username"`
	ScreenshotsPath string `json:"screenshots_path"`

	// // Others
	CurrentMap string `json:"current_map"`

	Locale string `json:"locale"`

	AutoFindPlayer bool `json:"auto_find_player"`

	ZoomLevelMin uint `json:"zoom_level_min"`
	ZoomLevelMax uint `json:"zoom_level_max"`

	IconScale uint `json:"icon_scale"`

	ShowEdgeNames bool `json:"show_edge_names"`
	ShowAllNames  bool `json:"show_all_names"`
	ShowDistances bool `json:"show_distances"`
	AutoFloor     bool `json:"auto_floor"`
	AutoRotate    bool `json:"auto_rotate"`
	AutoMap       bool `json:"auto_map"`

	GameLogsPath string `json:"game_logs_path"`

	TrackedPOIs map[string][]string `json:"tracked_pois"`

	Routes map[string]Config_Route `json:"routes"`

	RaidMap string `json:"raid_map"` // as last announced by the game logs
	RaidAt  int64  `json:"raid_at"`  // unix seconds

	UserLastLocation Config_UserLastLocation    `json:"user_last_location"`
	UserLastHistory  [9]Config_UserLastLocation `json:"user_last_history"`

	// Map Display Filters (user modifications)

	// // Players
	MapDisplayFilter_Player_SelfHistory           bool `json:"mapdisplayfilter_player_selfHistory"`
	MapDisplayFilter_Player_FriendlyPlayer        bool `json:"mapdisplayfilter_player_friendlyPlayer"`
	MapDisplayFilter_Player_FriendlyPlayerHistory bool `json:"mapdisplayfilter_player_friendlyPlayerHistory"`

	// // Routes
	MapDisplayFilter_Route_Path bool `json:"mapdisplayfilter_route_path"`
	MapDisplayFilter_Route_Next bool `json:"mapdisplayfilter_route_next"`

	// // POIs
	MapDisplayFilter_POI_ExtractPmc     bool `json:"mapdisplayfilter_poi_extractPmc"`
	MapDisplayFilter_POI_ExtractShared  bool `json:"mapdisplayfilter_poi_extractShared"`
	MapDisplayFilter_POI_ExtractScav    bool `json:"mapdisplayfilter_poi_extractScav"`
	MapDisplayFilter_POI_ExtractTransit bool `json:"mapdisplayfilter_poi_extractTransit"`

	MapDisplayFilter_POI_SpawnPmc    bool `json:"mapdisplayfilter_poi_spawnPmc"`
	MapDisplayFilter_POI_SpawnSniper bool `json:"mapdisplayfilter_poi_spawnSniper"`

	MapDisplayFilter_POI_LootBankCashRegister     bool `json:"mapdisplayfilter_poi_lootBankCashRegister"`
	MapDisplayFilter_POI_LootBankSafe             bool `json:"mapdisplayfilter_poi_lootBankSafe"`
	MapDisplayFilter_POI_LootBuriedBarrelCache    bool `json:"mapdisplayfilter_poi_lootBuriedBarrelCache"`
	MapDisplayFilter_POI_LootCashRegister         bool `json:"mapdisplayfilter_poi_lootCashRegister"`
	MapDisplayFilter_POI_LootCivilianBody         bool `json:"mapdisplayfilter_poi_lootCivilianBody"`
	MapDisplayFilter_POI_LootDeadScav             bool `json:"mapdisplayfilter_poi_lootDeadScav"`
	MapDisplayFilter_POI_LootDrawer               bool `json:"mapdisplayfilter_poi_lootDrawer"`
	MapDisplayFilter_POI_LootDuffleBag            bool `json:"mapdisplayfilter_poi_lootDuffleBag"`
	MapDisplayFilter_POI_LootGrenadeBox           bool `json:"mapdisplayfilter_poi_lootGrenadeBox"`
	MapDisplayFilter_POI_LootGroundCache          bool `json:"mapdisplayfilter_poi_lootGroundCache"`
	MapDisplayFilter_POI_LootJacket               bool `json:"mapdisplayfilter_poi_lootJacket"`
	MapDisplayFilter_POI_LootLabTechnicianBody    bool `json:"mapdisplayfilter_poi_lootLabTechnicianBody"`
	MapDisplayFilter_POI_LootMedbagSmu06          bool `json:"mapdisplayfilter_poi_lootMedbagSmu06"`
	MapDisplayFilter_POI_LootMedcase              bool `json:"mapdisplayfilter_poi_lootMedcase"`
	MapDisplayFilter_POI_LootMedicalSupplyCrate   bool `json:"mapdisplayfilter_poi_lootMedicalSupplyCrate"`
	MapDisplayFilter_POI_LootPcBlock              bool `json:"mapdisplayfilter_poi_lootPcBlock"`
	MapDisplayFilter_POI_LootPlasticSuitcase      bool `json:"mapdisplayfilter_poi_lootPlasticSuitcase"`
	MapDisplayFilter_POI_LootPmcBody              bool `json:"mapdisplayfilter_poi_lootPmcBody"`
	MapDisplayFilter_POI_LootRationSupplyCrate    bool `json:"mapdisplayfilter_poi_lootRationSupplyCrate"`
	MapDisplayFilter_POI_LootSafe                 bool `json:"mapdisplayfilter_poi_lootSafe"`
	MapDisplayFilter_POI_LootScavBody             bool `json:"mapdisplayfilter_poi_lootScavBody"`
	MapDisplayFilter_POI_LootShturmansStash       bool `json:"mapdisplayfilter_poi_lootShturmansStash"`
	MapDisplayFilter_POI_LootTechnicalSupplyCrate bool `json:"mapdisplayfilter_poi_lootTechnicalSupplyCrate"`
	MapDisplayFilter_POI_LootToolbox              bool `json:"mapdisplayfilter_poi_lootToolbox"`
	MapDisplayFilter_POI_LootWeaponBox            bool `json:"mapdisplayfilter_poi_lootWeaponBox"`
	MapDisplayFilter_POI_LootWoodenAmmoBox        bool `json:"mapdisplayfilter_poi_lootWoodenAmmoBox"`
	MapDisplayFilter_POI_LootWoodenCrate          bool `json:"mapdisplayfilter_poi_lootWoodenCrate"`

	MapDisplayFilter_POI_BtrStop bool `json:"mapdisplayfilter_poi_btrStop"`

	MapDisplayFilter_POI_LocationName bool `json:"mapdisplayfilter_poi_locationName"`

	MapDisplayFilter_POI_Custom bool `json:"mapdisplayfilter_poi_custom"`
}

func (cfg *Config) GenerateCurrentMapDisplayFiltersDict() map[string]*bool {
	return map[string]*bool{
		"mapdisplayfilter_player_selfHistory":           &cfg.MapDisplayFilter_Player_SelfHistory,
		"mapdisplayfilter_player_friendlyPlayer":        &cfg.MapDisplayFilter_Player_FriendlyPlayer,
		"mapdisplayfilter_player_friendlyPlayerHistory": &cfg.MapDisplayFilter_Player_FriendlyPlayerHistory,

		"mapdisplayfilter_route_path": &cfg.MapDisplayFilter_Route_Path,
		"mapdisplayfilter_route_next": &cfg.MapDisplayFilter_Route_Next,

		"mapdisplayfilter_poi_extractPmc":     &cfg.MapDisplayFilter_POI_ExtractPmc,
		"mapdisplayfilter_poi_extractShared":  &cfg.MapDisplayFilter_POI_ExtractShared,
		"mapdisplayfilter_poi_extractScav":    &cfg.MapDisplayFilter_POI_ExtractScav,
		"mapdisplayfilter_poi_extractTransit": &cfg.MapDisplayFilter_POI_ExtractTransit,

		"mapdisplayfilter_poi_spawnPmc":    &cfg.MapDisplayFilter_POI_SpawnPmc,
		"mapdisplayfilter_poi_spawnSniper": &cfg.MapDisplayFilter_POI_SpawnSniper,

		"mapdisplayfilter_poi_lootBankCashRegister":     &cfg.MapDisplayFilter_POI_LootBankCashRegister,
		"mapdisplayfilter_poi_lootBankSafe":             &cfg.MapDisplayFilter_POI_LootBankSafe,
		"mapdisplayfilter_poi_lootBuriedBarrelCache":    &cfg.MapDisplayFilter_POI_LootBuriedBarrelCache,
		"mapdisplayfilter_poi_lootCashRegister":         &cfg.MapDisplayFilter_POI_LootCashRegister,
		"mapdisplayfilter_poi_lootCivilianBody":         &cfg.MapDisplayFilter_POI_LootCivilianBody,
		"mapdisplayfilter_poi_lootDeadScav":             &cfg.MapDisplayFilter_POI_LootDeadScav,
		"mapdisplayfilter_poi_lootDrawer":               &cfg.MapDisplayFilter_POI_LootDrawer,
		"mapdisplayfilter_poi_lootDuffleBag":            &cfg.MapDisplayFilter_POI_LootDuffleBag,
		"mapdisplayfilter_poi_lootGrenadeBox":           &cfg.MapDisplayFilter_POI_LootGrenadeBox,
		"mapdisplayfilter_poi_lootGroundCache":          &cfg.MapDisplayFilter_POI_LootGroundCache,
		"mapdisplayfilter_poi_lootJacket":               &cfg.MapDisplayFilter_POI_LootJacket,
		"mapdisplayfilter_poi_lootLabTechnicianBody":    &cfg.MapDisplayFilter_POI_LootLabTechnicianBody,
		"mapdisplayfilter_poi_lootMedbagSmu06":          &cfg.MapDisplayFilter_POI_LootMedbagSmu06,
		"mapdisplayfilter_poi_lootMedcase":              &cfg.MapDisplayFilter_POI_LootMedcase,
		"mapdisplayfilter_poi_lootMedicalSupplyCrate":   &cfg.MapDisplayFilter_POI_LootMedicalSupplyCrate,
		"mapdisplayfilter_poi_lootPcBlock":              &cfg.MapDisplayFilter_POI_LootPcBlock,
		"mapdisplayfilter_poi_lootPlasticSuitcase":      &cfg.MapDisplayFilter_POI_LootPlasticSuitcase,
		"mapdisplayfilter_poi_lootPmcBody":              &cfg.MapDisplayFilter_POI_LootPmcBody,
		"mapdisplayfilter_poi_lootRationSupplyCrate":    &cfg.MapDisplayFilter_POI_LootRationSupplyCrate,
		"mapdisplayfilter_poi_lootSafe":                 &cfg.MapDisplayFilter_POI_LootSafe,
		"mapdisplayfilter_poi_lootScavBody":             &cfg.MapDisplayFilter_POI_LootScavBody,
		"mapdisplayfilter_poi_lootShturmansStash":       &cfg.MapDisplayFilter_POI_LootShturmansStash,
		"mapdisplayfilter_poi_lootTechnicalSupplyCrate": &cfg.MapDisplayFilter_POI_LootTechnicalSupplyCrate,
		"mapdisplayfilter_poi_lootToolbox":              &cfg.MapDisplayFilter_POI_LootToolbox,
		"mapdisplayfilter_poi_lootWeaponBox":            &cfg.MapDisplayFilter_POI_LootWeaponBox,
		"mapdisplayfilter_poi_lootWoodenAmmoBox":        &cfg.MapDisplayFilter_POI_LootWoodenAmmoBox,
		"mapdisplayfilter_poi_lootWoodenCrate":          &cfg.MapDisplayFilter_POI_LootWoodenCrate,

		"mapdisplayfilter_poi_btrStop": &cfg.MapDisplayFilter_POI_BtrStop,

		"mapdisplayfilter_poi_locationName": &cfg.MapDisplayFilter_POI_LocationName,

		"mapdisplayfilter_poi_custom": &cfg.MapDisplayFilter_POI_Custom,
	}
}

// only is used to reset a default value of a single option
func Default(only ...ConfigOpt) Config {
	var doAll bool = len(only) == 0

	var cfg Config

	if doAll || slices.Contains(only, OptAppUsageCount) {
		cfg.AppUsageCount = DefaultOptAppUsageCount
	}

	if doAll || slices.Contains(only, OptSystemWindow) {
		cfg.SystemWindow = DefaultOptSystemWindow
	}

	if doAll || slices.Contains(only, OptUsername) {
		cfg.Username = DefaultOptUsername
	}

	if doAll || slices.Contains(only, OptScreenshotsPath) {
		user, err := utils.GetHost()
		if err != nil {
			log.Println(glu.Warning()+"failed to get current user:", err)
		} else {
			if doAll || slices.Contains(only, OptScreenshotsPath) {
				cfg.ScreenshotsPath = utils.GetDefaultScreenshotsPath(user.HomeDir)
			}
		}
	}

	if doAll || slices.Contains(only, OptCurrentMap) {
		cfg.CurrentMap = DefaultOptCurrentMap
	}

	if doAll || slices.Contains(only, OptLocale) {
		cfg.Locale = DefaultOptLocale
	}

	if doAll || slices.Contains(only, OptAutoFindPlayer) {
		cfg.AutoFindPlayer = DefaultOptAutoFindPlayer
	}

	if doAll || slices.Contains(only, OptZoomLevelMin) || slices.Contains(only, OptZoomLevelMax) {
		cfg.ZoomLevelMin = DefaultOptZoomLevelMin
		cfg.ZoomLevelMax = DefaultOptZoomLevelMax
	}

	if doAll || slices.Contains(only, OptIconScale) {
		cfg.IconScale = DefaultOptIconScale
	}

	if doAll || slices.Contains(only, OptShowEdgeNames) {
		cfg.ShowEdgeNames = DefaultOptShowEdgeNames
	}

	if doAll || slices.Contains(only, OptShowAllNames) {
		cfg.ShowAllNames = DefaultOptShowAllNames
	}

	if doAll || slices.Contains(only, OptShowDistances) {
		cfg.ShowDistances = DefaultOptShowDistances
	}

	if doAll || slices.Contains(only, OptAutoFloor) {
		cfg.AutoFloor = DefaultOptAutoFloor
	}

	if doAll || slices.Contains(only, OptAutoRotate) {
		cfg.AutoRotate = DefaultOptAutoRotate
	}

	if doAll || slices.Contains(only, OptAutoMap) {
		cfg.AutoMap = DefaultOptAutoMap
	}

	if doAll || slices.Contains(only, OptGameLogsPath) {
		cfg.GameLogsPath = ""
	}

	if doAll || slices.Contains(only, OptTrackedPOIs) {
		cfg.TrackedPOIs = map[string][]string{}
	}

	if doAll || slices.Contains(only, OptRoutes) {
		cfg.Routes = map[string]Config_Route{}
	}

	if doAll || slices.Contains(only, OptUserLastHistory) {
		cfg.UserLastHistory = [9]Config_UserLastLocation{}
	}

	if doAll || slices.Contains(only, OptMapDisplayFilter) {
		cfgMapDisplayFiltersDict := cfg.GenerateCurrentMapDisplayFiltersDict()
		for key := range cfgMapDisplayFiltersDict {
			*cfgMapDisplayFiltersDict[key] = DefaultOptMapDisplayFilter
		}
	}

	return cfg
}

func (cfg *Config) Load() error {
	var userConfigFile = filepath.Join(AppDataFolder, "user", "config.json")

	// is the file existing
	_, err := os.Stat(userConfigFile)
	if os.IsNotExist(err) {
		log.Println(glu.Warning() + "config file missing, defaulting...")

		os.MkdirAll(filepath.Dir(userConfigFile), 0755)

		*cfg = Default() // reset cfg

		return cfg.Save()
	}

	// try to read data from file
	data, err := os.ReadFile(userConfigFile)
	if err != nil {
		log.Println(glu.Warning() + "failed to read config file data, defaulting...")

		utils.BackupFile(userConfigFile)

		os.MkdirAll(filepath.Dir(userConfigFile), 0755)

		*cfg = Default() // reset cfg

		return cfg.Save()
	}

	// filters missing from an older config file keep their default, so new POIs show up
	for _, filter := range cfg.GenerateCurrentMapDisplayFiltersDict() {
		*filter = DefaultOptMapDisplayFilter
	}

	cfg.IconScale = DefaultOptIconScale
	cfg.ShowEdgeNames = DefaultOptShowEdgeNames
	cfg.ShowDistances = DefaultOptShowDistances
	cfg.AutoFloor = DefaultOptAutoFloor
	cfg.AutoMap = DefaultOptAutoMap

	err = json.Unmarshal(data, &cfg)
	if err != nil {
		log.Println(glu.Warning() + "error during config data unmarshaling")
		utils.BackupFile(userConfigFile)
		*cfg = Default()
	}

	if cfg.ZoomLevelMax == formerZoomLevelMax {
		cfg.ZoomLevelMax = DefaultOptZoomLevelMax
	}

	return err
}

func (cfg *Config) Save() error {
	data, err := json.MarshalIndent(cfg, "", "  ") // indentation
	if err != nil {
		log.Println(glu.Fatal()+"failed to marshal user config:", err)
		return err
	}

	var userConfigFile = filepath.Join(AppDataFolder, "user", "config.json")

	// temp file for atomic swap
	tmpPath := userConfigFile + ".tmp"
	err = os.WriteFile(tmpPath, data, 0644)
	if err != nil {
		log.Println(glu.Fatal()+"failed to write into user config file:", err)
		return err
	}

	// atomic swap
	return os.Rename(tmpPath, userConfigFile)
}
