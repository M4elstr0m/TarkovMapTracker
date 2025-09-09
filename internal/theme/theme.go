package theme

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

type MaelstromTheme struct{}

func (m MaelstromTheme) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color {
	// Override primary color, otherwise fallback to default
	if name == theme.ColorNamePrimary {
		return color.NRGBA{R: 229, G: 124, B: 4, A: 255}
	} else if name == theme.ColorNameHover {
		return color.NRGBA{R: 229, G: 124, B: 4, A: 255}
	} else if name == theme.ColorNameForeground {
		return color.NRGBA{R: 255, G: 251, B: 252, A: 255}
	}
	return theme.DefaultTheme().Color(name, variant)
}

func (m MaelstromTheme) Font(style fyne.TextStyle) fyne.Resource {
	// Use default font – you could return your own TTF resource here
	return theme.DefaultTheme().Font(style)
}

func (m MaelstromTheme) Icon(name fyne.ThemeIconName) fyne.Resource {
	return theme.DefaultTheme().Icon(name)
}

func (m MaelstromTheme) Size(name fyne.ThemeSizeName) float32 {
	return theme.DefaultTheme().Size(name)
}

func Load(name string) fyne.Theme {
	switch name {
	case "light":
		return theme.LightTheme()
	case "dark":
		return theme.DarkTheme()
	case "maelstrom":
		return MaelstromTheme{}

	}
	return theme.Current()
}
