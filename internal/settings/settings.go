package settings

import (
	"encoding/json"
	"os"
	"path/filepath"
)

type Settings struct {
	Forcepath    string  `json:"forcepath"`
	Theme        string  `json:"theme"`
	Map          string  `json:"map"`
	MapSize      float32 `json:"map_size"`
	PlayerSize   float32 `json:"player_size"`
	IconSize     float32 `json:"icon_size"`
	IconTextSize float32 `json:"icon_text_size"`
	ZoomLevel    float32 `json:"zoom_level"`
	ScanSpeed    float32 `json:"scan_speed"`

	ShowPMCExtracts    bool `json:"show_pmc_extracts"`
	ShowSharedExtracts bool `json:"show_shared_extracts"`
}

func (stgs *Settings) Load() {
	var path string = "settings.json"

	data, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}

	if err := json.Unmarshal(data, stgs); err != nil {
		panic(err)
	}
}

// Atomical saving
func (stgs *Settings) Save() {
	var path string = "settings.json"
	dir := filepath.Dir(path)

	data, err := json.MarshalIndent(stgs, "", "  ")
	if err != nil {
		panic(err)
	}

	tmpFile, err := os.CreateTemp(dir, "settings.json.tmp")
	if err != nil {
		panic(err)
	}

	defer tmpFile.Close()

	_, err = tmpFile.Write(data)
	if err != nil {
		panic(err)
	}

	// Ensures data is flushed to disk
	err = tmpFile.Sync()
	if err != nil {
		panic(err)
	}

	err = tmpFile.Close()
	if err != nil {
		panic(err)
	}

	// Replace the old file
	err = os.Rename(tmpFile.Name(), path)
	if err != nil {
		panic(err)
	}
}
