package client

import (
	"fmt"
	"log"

	"github.com/M4elstr0m/TarkovMapTracker/backend/config"
	"github.com/M4elstr0m/TarkovMapTracker/backend/coordinates"
	dynamicpois "github.com/M4elstr0m/TarkovMapTracker/backend/dynamic-pois"
	"github.com/M4elstr0m/TarkovMapTracker/backend/embedded"
	"github.com/M4elstr0m/TarkovMapTracker/backend/player"
	glu "github.com/M4elstr0m/go-logging-utils"
	"github.com/wailsapp/wails/v3/pkg/application"
)

func (a *App) GetMapsObjects() []embedded.TYPE_MapsData_Global {
	var output []embedded.TYPE_MapsData_Global = make([]embedded.TYPE_MapsData_Global, 0, len(embedded.MapsData))

	for _, value := range embedded.MapsData {
		output = append(output, value.Global)
	}

	return output
}

func (a *App) GetAllPlayersLocation() []player.ReactPlayer {
	config.Mutex.Lock()
	defer config.Mutex.Unlock()

	return player.ConvertAllPlayersLocations()
}

func (a *App) SetInternalMapDimensions(width, height int) {
	config.Mutex.Lock()
	defer config.Mutex.Unlock()

	log.Println(glu.Info()+"map dimensions has changed", width, height)
	coordinates.MapWidthOnDisplay = width
	coordinates.MapHeightOnDisplay = height
}

func (a *App) FetchCurrentGlobalMapData() embedded.TYPE_MapsData_Global {
	config.Mutex.Lock()
	defer config.Mutex.Unlock()

	mapData, ok := embedded.MapsData[config.Current.CurrentMap]
	if !ok {
		log.Fatalln(glu.Fatal()+"invalid map name hardcoded in source:", config.Current.CurrentMap)
	}
	return mapData.Global
}

func (a *App) FetchCurrentMapPOIs() map[string][]embedded.ReactPOI {
	config.Mutex.Lock()
	defer config.Mutex.Unlock()

	mapData, ok := embedded.MapsData[config.Current.CurrentMap]
	if !ok {
		log.Fatalln(glu.Fatal()+"invalid map name hardcoded in source:", config.Current.CurrentMap)
	}

	log.Printf(glu.Info()+"processing POIs of '%v'", config.Current.CurrentMap)

	var mapPOIs map[string][]embedded.ReactPOI = make(map[string][]embedded.ReactPOI)

	for poiType := range mapData.POIs {
		var pois []embedded.ReactPOI

		for _, poi := range mapData.POIs[poiType] {
			var coords coordinates.Coordinates = coordinates.Coordinates{X: poi.Coordinates[0], Z: poi.Coordinates[1], Rotation: false, Valid: true}

			var x, y, _ float64 = coords.Convert()

			pois = append(pois, embedded.ReactPOI{
				Key:         fmt.Sprintf("%s:%g,%g", poiType, poi.Coordinates[0], poi.Coordinates[1]),
				Type:        poiType,
				Name:        poi.Name,
				Description: poi.Description,
				Height:      poi.Height,
				Floor:       poi.Floor,
				Coordinates: embedded.TYPE_ReactPOI_Coordinates{
					X: int(x),
					Y: int(y),
				},
			})
		}

		mapPOIs[poiType] = pois
	}

	return mapPOIs
}

func (a *App) ChangeMap(mapName string) {
	config.Mutex.Lock()
	defer config.Mutex.Unlock()

	_, ok := embedded.MapsData[mapName]
	if !ok {
		log.Println(glu.Warning()+"invalid map name hardcoded in source:", mapName)
		return
	}

	if config.Current.CurrentMap == mapName { // skip event
		return
	}

	config.Current.CurrentMap = mapName

	app := application.Get()
	app.Event.EmitEvent(&application.CustomEvent{
		Name: "tmt:map:map-change",
		Data: config.Current.CurrentMap,
	})
}

func (a *App) GetCustomPOIInformations(name string) embedded.TYPE_MapsData_POIs_POI {
	config.Mutex.Lock()
	defer config.Mutex.Unlock()

	var res *embedded.TYPE_MapsData_POIs_POI = dynamicpois.Get(name)
	if res == nil {
		log.Printf(glu.Warning()+"a name available in the UI is not available in the backend: %s", name)
		return embedded.TYPE_MapsData_POIs_POI{}
	}

	return *res
}

func (a *App) ClearLocationHistory() {
	config.Mutex.Lock()
	defer config.Mutex.Unlock()

	for _, p := range player.List {
		p.ClearHistory()
	}

	app := application.Get()
	app.Event.EmitEvent(&application.CustomEvent{
		Name: "tmt:map:fetch-players",
	})
}

func (a *App) AddCustomPOI(name, description string, coordinates [2]float64) {
	config.Mutex.Lock()
	defer config.Mutex.Unlock()

	dynamicpois.Add(name, description, coordinates)
}

func (a *App) RemoveCustomPOI(name string) {
	config.Mutex.Lock()
	defer config.Mutex.Unlock()

	dynamicpois.Remove(name)
	dynamicpois.SyncEmbedded()

	app := application.Get()
	app.Event.EmitEvent(&application.CustomEvent{
		Name: "tmt:map:fetch-pois",
	})
}

// should always be called at last
func (a *App) ChangeNameCustomPOI(name, newName string) {
	config.Mutex.Lock()
	defer config.Mutex.Unlock()

	dynamicpois.ChangeName(name, newName)
}

func (a *App) ChangeDescriptionCustomPOI(name, newDescription string) {
	config.Mutex.Lock()
	defer config.Mutex.Unlock()

	dynamicpois.ChangeDescription(name, newDescription)
}

func (a *App) ChangeCoordinatesCustomPOI(name string, newCoordinates [2]float64) {
	config.Mutex.Lock()
	defer config.Mutex.Unlock()

	dynamicpois.ChangeCoordinates(name, newCoordinates)
}

func (a *App) SaveCustomPOIs() {
	config.Mutex.Lock()
	defer config.Mutex.Unlock()

	dynamicpois.SyncEmbedded()
	dynamicpois.Save()

	app := application.Get()
	app.Event.EmitEvent(&application.CustomEvent{
		Name: "tmt:map:fetch-pois",
	})
}
