package embedded

import (
	"embed"
	"encoding/json"
	"log"
	"strings"
	"time"

	"github.com/M4elstr0m/TarkovMapTracker/backend/utils"
	glu "github.com/M4elstr0m/go-logging-utils"
)

// Pointer to an embedded component from main package
var (
	// frontend/dist
	FSAssets *embed.FS

	// data/maps
	FSMapsData *embed.FS
)

type (
	TYPE_MapsData_POIs_POI struct {
		Name        string     `json:"name"`
		Description string     `json:"description"`
		Coordinates [2]float64 `json:"coordinates"`
		Height      *float64   `json:"height,omitempty"` // unknown for custom pins
		Floor       string     `json:"floor,omitempty"`  // set where the height points at the wrong floor
	}

	TYPE_MapsData_Global struct {
		Name                string  `json:"name"`
		DisplayName         string  `json:"display_name"`
		Description         string  `json:"description"`
		XMin                float64 `json:"xmin"`
		XMax                float64 `json:"xmax"`
		ZMin                float64 `json:"zmin"`
		ZMax                float64 `json:"zmax"`
		CoordinatesRotation int     `json:"coordinates_rotation"`
	}

	TYPE_MapsData struct {
		Global TYPE_MapsData_Global                `json:"global"`   // data/maps/global.json
		POIs   map[string][]TYPE_MapsData_POIs_POI `json:"poi_dict"` // data/maps/pois/*.json
	}

	TYPE_ReactPOI_Coordinates struct {
		X int     `json:"x"`
		Y int     `json:"y"`
		R float64 `json:"r"`
	}

	ReactPOI struct {
		Key         string                    `json:"key"`
		Type        string                    `json:"type"`
		Name        string                    `json:"name"`
		Description string                    `json:"description"`
		Coordinates TYPE_ReactPOI_Coordinates `json:"coordinates"`
		Height      *float64                  `json:"height"`
		Floor       string                    `json:"floor"`
	}
)

var (
	MapsData map[string]*TYPE_MapsData = make(map[string]*TYPE_MapsData) // map : TYPE_MapsData
)

func FetchStaticMapsData() {
	var startTime time.Time = time.Now()

	{
		var rawJsonData map[string]TYPE_MapsData_Global

		content, err := FSMapsData.ReadFile("data/maps/global.json")
		if err != nil {
			log.Fatalln(glu.Fatal()+"failed to read data path:", err)
		}

		err = json.Unmarshal(content, &rawJsonData)
		if err != nil {
			log.Fatalln(glu.Fatal()+"failed to parse json:", err)
		}

		for mapName := range rawJsonData {
			MapsData[mapName] = &TYPE_MapsData{
				Global: rawJsonData[mapName],
				POIs:   make(map[string][]TYPE_MapsData_POIs_POI),
			}
		}
	}

	var poiListJsonName []string = utils.GetFilesNameInEmbedFSDir(FSMapsData, "data/maps/POIs")

	for _, dataFile := range poiListJsonName { // do each POI
		if strings.HasSuffix(dataFile, ".json") {
			var rawJsonData map[string][]TYPE_MapsData_POIs_POI

			content, err := FSMapsData.ReadFile("data/maps/POIs/" + dataFile)
			if err != nil {
				log.Fatalf(glu.Fatal()+"failed to read data path for %v: %v", dataFile, err)
			}

			err = json.Unmarshal(content, &rawJsonData)
			if err != nil {
				log.Fatalf(glu.Fatal()+"failed to parse json for %v: %v", dataFile, err)
			}

			for mapName := range rawJsonData { // populate each map with the current POI list
				var cleanedDataFile string = strings.TrimSuffix(dataFile, ".json")

				MapsData[mapName].POIs[cleanedDataFile] = rawJsonData[mapName]
			}
		} else {
			log.Fatalln(glu.Fatal() + "non-json file remaining in data/maps/POIs")
		}
	}

	log.Printf(glu.Info()+"Static maps data fetched in %v μs", time.Since(startTime).Microseconds())
}
