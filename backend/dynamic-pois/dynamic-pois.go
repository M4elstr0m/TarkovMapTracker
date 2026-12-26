package dynamicpois

import (
	"encoding/json"
	"log"
	"os"
	"path/filepath"
	"slices"

	"github.com/M4elstr0m/TarkovMapTracker/backend/config"
	"github.com/M4elstr0m/TarkovMapTracker/backend/embedded"
	"github.com/M4elstr0m/TarkovMapTracker/backend/utils"
	glu "github.com/M4elstr0m/go-logging-utils"
)

var Storage map[string][]embedded.TYPE_MapsData_POIs_POI = make(map[string][]embedded.TYPE_MapsData_POIs_POI)

func Load() error {
	var userPingsFile = filepath.Join(config.AppDataFolder, "user", "pings.json")

	// is the file existing
	_, err := os.Stat(userPingsFile)
	if os.IsNotExist(err) {
		log.Println(glu.Warning() + "pings file missing")

		os.MkdirAll(filepath.Dir(userPingsFile), 0755)

		return Save()
	}

	// try to read data from file
	data, err := os.ReadFile(userPingsFile)
	if err != nil {
		log.Println(glu.Warning() + "failed to read pings file data")

		utils.BackupFile(userPingsFile)

		os.MkdirAll(filepath.Dir(userPingsFile), 0755)

		return Save()
	}

	err = json.Unmarshal(data, &Storage)
	if err != nil {
		log.Println(glu.Warning() + "error during pings data unmarshaling")
		utils.BackupFile(userPingsFile)
		Storage = make(map[string][]embedded.TYPE_MapsData_POIs_POI)
	}

	return err
}

func SyncEmbedded() {
	for mapName := range embedded.MapsData { // Add custom Pois to the "embedded" data
		embedded.MapsData[mapName].POIs["custom"] = Storage[mapName]
	}
}

func Save() error {
	data, err := json.MarshalIndent(Storage, "", "  ") // indentation
	if err != nil {
		log.Println(glu.Fatal()+"failed to marshal user custom pings:", err)
		return err
	}

	var userPingsFile = filepath.Join(config.AppDataFolder, "user", "pings.json")

	// temp file for atomic swap
	tmpPath := userPingsFile + ".tmp"
	err = os.WriteFile(tmpPath, data, 0644)
	if err != nil {
		log.Println(glu.Fatal()+"failed to write into user pings file:", err)
		return err
	}

	// atomic swap
	return os.Rename(tmpPath, userPingsFile)
}

func IsExisting(name string) bool {
	var mapName string = config.Current.CurrentMap

	return slices.ContainsFunc(
		Storage[mapName],
		func(o embedded.TYPE_MapsData_POIs_POI) bool {
			return o.Name == name
		},
	)
}

func Get(name string) *embedded.TYPE_MapsData_POIs_POI {
	var mapName string = config.Current.CurrentMap

	if !slices.ContainsFunc(
		Storage[mapName],
		func(o embedded.TYPE_MapsData_POIs_POI) bool {
			return o.Name == name
		},
	) {
		return nil
	}

	var occurenceIndex int = slices.IndexFunc(
		Storage[mapName],
		func(o embedded.TYPE_MapsData_POIs_POI) bool {
			return o.Name == name
		},
	)

	if occurenceIndex == -1 {
		return nil
	}

	return &Storage[mapName][occurenceIndex]
}

func Add(name, description string, coordinates [2]float64) {
	var mapName string = config.Current.CurrentMap

	if IsExisting(name) {
		log.Println(glu.Warning() + "cancelled user's ping creation: duplicates not allowed")
		return
	}

	var newPOI embedded.TYPE_MapsData_POIs_POI = embedded.TYPE_MapsData_POIs_POI{
		Name:        name,
		Description: description,
		Coordinates: coordinates,
	}

	Storage[mapName] = append(embedded.MapsData[mapName].POIs["custom"], newPOI)
}

func Remove(name string) {
	var mapName string = config.Current.CurrentMap

	var occurenceIndex int = slices.IndexFunc(
		Storage[mapName],
		func(o embedded.TYPE_MapsData_POIs_POI) bool {
			return o.Name == name
		},
	)

	if occurenceIndex == -1 {
		log.Println(glu.Warning() + "cancelled user's ping deletion: ping not found")
		return
	}

	s := Storage[mapName]
	s[occurenceIndex] = s[len(s)-1] // Copy last element to index i
	Storage[mapName] = s[:len(s)-1] // Drop the last element
}

func ChangeName(name, newName string) {
	if IsExisting(newName) {
		log.Println(glu.Warning() + "cancelled user's ping modifications: duplicates not allowed")
		return
	}

	var obj *embedded.TYPE_MapsData_POIs_POI = Get(name)

	if obj == nil {
		log.Println(glu.Warning() + "cancelled user's ping modifications: ping not found")
		return
	}

	obj.Name = newName
}

func ChangeDescription(name, newDescription string) {
	var obj *embedded.TYPE_MapsData_POIs_POI = Get(name)

	if obj == nil {
		log.Println(glu.Warning() + "cancelled user's ping modifications: ping not found")
		return
	}

	obj.Description = newDescription
}

func ChangeCoordinates(name string, newCoordinates [2]float64) {
	var obj *embedded.TYPE_MapsData_POIs_POI = Get(name)

	if obj == nil {
		log.Println(glu.Warning() + "cancelled user's ping modifications: ping not found")
		return
	}

	obj.Coordinates = newCoordinates
}
