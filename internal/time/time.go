package time

import (
	"fmt"
	"image/color"
	"math"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
)

func ParseTime(time float64, separator string, timeFormat int) string {
	if time != -1 {
		intPart, fracPart := math.Modf(time)
		if timeFormat == 12 {
			if intPart > 12 {
				intPart -= 12
			}
		}
		fracPart *= 60

		var leadingzero string
		if fracPart < 10 {
			leadingzero = "0"
		}

		return fmt.Sprintf("%.0f%s%s%.0f", intPart, separator, leadingzero, fracPart)
	} else {
		return ""
	}
}

func TimeDisplay(content string) *fyne.Container {
	text := canvas.NewText(content, color.RGBA{251, 245, 243, 255})
	text.TextSize = 64
	text.Alignment = fyne.TextAlignCenter

	bg := canvas.NewRectangle(color.RGBA{23, 23, 24, 128})
	return container.NewStack(bg, container.NewPadded(text))
}
