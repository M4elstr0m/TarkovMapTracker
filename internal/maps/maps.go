package maps

import (
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/png"
	"os"
	"slices"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"github.com/M4elstr0m/devTarkovMapTracker/internal/settings"
	"github.com/M4elstr0m/devTarkovMapTracker/internal/utils"
)

var Possibilities []string = []string{"customs", "factory", "groundzero", "interchange", "labs", "lighthouse", "reserve", "shoreline", "streets", "woods"}

type MapData struct {
	Name string `json:"name"`
	Xmin int    `json:"xmin"`
	Xmax int    `json:"xmax"`
	Zmin int    `json:"zmin"`
	Zmax int    `json:"zmax"`

	Pmc_Extracts    []LocationPoint `json:"pmc_extracts"`
	Shared_Extracts []LocationPoint `json:"shared_extracts"`
}

type LocationPoint struct {
	Name     string    `json:"name"`
	Location []float32 `json:"location"`
}

func LoadJSON() map[string]MapData {
	path := "maps.json"

	data, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}

	var maps map[string]MapData
	err = json.Unmarshal(data, &maps)
	if err != nil {
		panic(err)
	}

	return maps
}

func loadPNG(pngPath string) image.Image {
	f, err := os.Open(pngPath)
	if err != nil {
		panic(err)
	}
	defer f.Close()

	img, err := png.Decode(f)
	if err != nil {
		panic(err)
	}

	return img
}

func mapToPath(mapName string) string {
	if slices.Contains(Possibilities, mapName) {
		return fmt.Sprintf("assets/maps/%s.png", mapName)
	} else {
		panic(errors.New("Wrong input for mapName"))
	}
}

func Load(stgs settings.Settings, mapName string, wOffset float32) *canvas.Image {
	mapPath := mapToPath(mapName)
	mapPNG := loadPNG(mapPath)

	// Size scaling
	bounds := mapPNG.Bounds()
	w, h := float32(bounds.Dx()), float32(bounds.Dy())
	var scale float32 = stgs.MapSize / float32(utils.Max(w, h))
	w, h = w*scale, h*scale
	//

	img := canvas.NewImageFromImage(mapPNG)
	img.FillMode = canvas.ImageFillStretch
	img.Resize(fyne.NewSize(w, h))

	if utils.Min(w, h)+30 < utils.Max(w, h) && stgs.ZoomLevel <= 1 {
		if utils.Min(w, h) == w {
			img.Move(fyne.NewPos(img.Position().X+(h-w)/2, img.Position().Y))
		} else {
			img.Move(fyne.NewPos(img.Position().X, img.Position().Y+(w-h)/2))
		}
	}
	if stgs.ZoomLevel <= 1 {
		img.Move(fyne.NewPos(img.Position().X+wOffset/2, img.Position().Y))
	}

	return img
}
