package icon

import (
	"fmt"
	"image/color"
	"image/png"
	"os"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"github.com/M4elstr0m/devTarkovMapTracker/internal/convert"
	"github.com/M4elstr0m/devTarkovMapTracker/internal/maps"
	"github.com/M4elstr0m/devTarkovMapTracker/internal/screenshots"
	"github.com/M4elstr0m/devTarkovMapTracker/internal/settings"
	"github.com/disintegration/imaging"
)

func iconToPath(iconName string) string {
	return fmt.Sprintf("assets/icons/%s.png", iconName)
}

func Load(stgs settings.Settings, name string, rotation float64) *canvas.Image {
	f, err := os.Open(iconToPath(name))
	if err != nil {
		panic(err)
	}
	defer f.Close()

	img, err := png.Decode(f)
	if err != nil {
		panic(err)
	}

	rotated := imaging.Rotate(img, rotation, color.Transparent)

	canv := canvas.NewImageFromImage(rotated)
	canv.FillMode = canvas.ImageFillContain
	if name == "player" {
		canv.Resize(fyne.NewSize(stgs.PlayerSize, stgs.PlayerSize))
	} else {
		canv.Resize(fyne.NewSize(stgs.IconSize, stgs.IconSize))
	}

	return canv
}

func LoadResource(name string) fyne.Resource {
	res, err := fyne.LoadResourceFromPath(iconToPath(name))
	if err != nil {
		panic(err)
	}
	return res
}

func ShowPMCExtracts(iconContainer *fyne.Container, stgs settings.Settings, mapData maps.MapData, tarmap *canvas.Image) {
	extracts := mapData.Pmc_Extracts

	for _, extract := range extracts {
		coords := screenshots.ExtractedData{X: float64(extract.Location[0]), Z: float64(extract.Location[1])}
		coords = convert.Coordinates(mapData, tarmap, coords)

		extractIcon := Load(stgs, "extract-pmc", 0)
		x, y := float32(coords.X)-float32(stgs.IconSize)/2, float32(coords.Z)-float32(stgs.IconSize)/2
		extractIcon.Move(fyne.NewPos(x, y))

		text := canvas.NewText(extract.Name, color.RGBA{0, 229, 153, 255})
		text.TextSize = stgs.IconTextSize
		text.Move(fyne.NewPos(x-text.MinSize().Width/5, y-25))

		extractContainer := container.NewWithoutLayout(extractIcon, text)
		iconContainer.Add(extractContainer)
	}
}

func ShowSharedExtracts(iconContainer *fyne.Container, stgs settings.Settings, mapData maps.MapData, tarmap *canvas.Image) {
	extracts := mapData.Shared_Extracts

	for _, extract := range extracts {
		coords := screenshots.ExtractedData{X: float64(extract.Location[0]), Z: float64(extract.Location[1])}
		coords = convert.Coordinates(mapData, tarmap, coords)

		extractIcon := Load(stgs, "extract-shared", 0)
		x, y := float32(coords.X)-float32(stgs.IconSize)/2, float32(coords.Z)-float32(stgs.IconSize)/2
		extractIcon.Move(fyne.NewPos(x, y))

		text := canvas.NewText(extract.Name, color.RGBA{0, 228, 229, 255})
		text.TextSize = stgs.IconTextSize
		text.Move(fyne.NewPos(x-text.MinSize().Width/5, y-25))

		extractContainer := container.NewWithoutLayout(extractIcon, text)
		iconContainer.Add(extractContainer)
	}
}
