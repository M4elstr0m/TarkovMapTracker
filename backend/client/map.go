package client

import (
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
	return player.ConvertAllPlayersLocations()
}

func (a *App) SetInternalMapDimensions(width, height int) {
	log.Println(glu.Info()+"map dimensions has changed", width, height)
	coordinates.MapWidthOnDisplay = width
	coordinates.MapHeightOnDisplay = height
}

func (a *App) FetchCurrentGlobalMapData() embedded.TYPE_MapsData_Global {
	mapData, ok := embedded.MapsData[config.Current.CurrentMap]
	if !ok {
		log.Fatalln(glu.Fatal()+"invalid map name hardcoded in source:", config.Current.CurrentMap)
	}
	return mapData.Global
}

func (a *App) FetchCurrentMapPOIs() map[string][]embedded.ReactPOI {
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
				Type:        poiType,
				Name:        poi.Name,
				Description: poi.Description,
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
	_, ok := embedded.MapsData[mapName]
	if !ok {
		log.Fatalln(glu.Fatal()+"invalid map name hardcoded in source:", mapName)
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

	var res *embedded.TYPE_MapsData_POIs_POI = dynamicpois.Get(name)
	if res == nil {
		log.Fatalf(glu.Fatal()+"a name available in the UI is not available in the backend: %s", name)
	}

	return *res
}

func (a *App) AddCustomPOI(name, description string, coordinates [2]float64) {
	dynamicpois.Add(name, description, coordinates)
}

func (a *App) RemoveCustomPOI(name string) {
	dynamicpois.Remove(name)
	dynamicpois.SyncEmbedded()

	app := application.Get()
	app.Event.EmitEvent(&application.CustomEvent{
		Name: "tmt:map:fetch-pois",
	})
}

// should always be called at last
func (a *App) ChangeNameCustomPOI(name, newName string) {
	dynamicpois.ChangeName(name, newName)
}

func (a *App) ChangeDescriptionCustomPOI(name, newDescription string) {
	dynamicpois.ChangeDescription(name, newDescription)
}

func (a *App) ChangeCoordinatesCustomPOI(name string, newCoordinates [2]float64) {
	dynamicpois.ChangeCoordinates(name, newCoordinates)
}

func (a *App) SaveCustomPOIs() {
	dynamicpois.SyncEmbedded()
	dynamicpois.Save()

	app := application.Get()
	app.Event.EmitEvent(&application.CustomEvent{
		Name: "tmt:map:fetch-pois",
	})
}
