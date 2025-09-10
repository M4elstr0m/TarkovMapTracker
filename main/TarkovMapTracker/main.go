package main

import (
	"fmt"
	"image/color"
	"math"
	"os/exec"
	"strconv"
	"strings"
	gotime "time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
	"github.com/M4elstr0m/devTarkovMapTracker/internal/convert"
	"github.com/M4elstr0m/devTarkovMapTracker/internal/icon"
	"github.com/M4elstr0m/devTarkovMapTracker/internal/maps"
	"github.com/M4elstr0m/devTarkovMapTracker/internal/screenshots"
	"github.com/M4elstr0m/devTarkovMapTracker/internal/settings"
	"github.com/M4elstr0m/devTarkovMapTracker/internal/theme"
	"github.com/M4elstr0m/devTarkovMapTracker/internal/time"
	"github.com/M4elstr0m/devTarkovMapTracker/internal/utils"
	"github.com/M4elstr0m/devTarkovMapTracker/internal/version"
)

func main() {
	var settings settings.Settings
	settings.Load()

	zoomLevelStartUpSetting := settings.ZoomLevel // to prevent the map not centering
	settings.ZoomLevel = 1

	appicon := icon.LoadResource("app")

	App := app.New()
	Window := App.NewWindow(version.RepoName + " by " + version.RepoOwner + " | " + version.CurrentTag)
	Window.SetIcon(appicon)
	Window.Resize(fyne.NewSize(settings.MapSize, settings.MapSize))

	App.Settings().SetTheme(theme.Load(settings.Theme))

	// app icon button
	resizedAppIcon := canvas.NewImageFromResource(appicon)
	resizedAppIcon.FillMode = canvas.ImageFillContain
	resizedAppIcon.SetMinSize(fyne.NewSize(72, 72))

	paddedAppIcon := container.NewPadded(
		container.NewCenter(resizedAppIcon),
	)

	appIconButton := widget.NewButton("", func() { utils.OpenGithub() })

	resizedAppIconButton := container.NewStack(appIconButton, paddedAppIcon)
	//

	// Only on startup
	if !version.IsLatestVersion() {
		text := "🧭\n"
		text += version.RepoOwner + " released a new version of the " + version.RepoName + " at " + version.RepoLink

		content := container.NewVBox(
			widget.NewLabelWithStyle(text, fyne.TextAlignCenter, fyne.TextStyle{Bold: true}),
		)

		d := dialog.NewCustomConfirm("⭐ New Version Available ⭐", "Visit", "Maybe later", content, func(confirmed bool) {
			if confirmed {
				utils.OpenGithub()
			}
		}, Window)
		d.Show()
	}
	//

	var routineCanContinue bool = true

	leftPanel := container.NewVBox(
		resizedAppIconButton,

		widget.NewButton("Maps", func() {
			routineCanContinue = false
			options := []string{"Customs", "Factory", "GroundZero", "Interchange", "Labs", "Lighthouse", "Reserve", "Shoreline", "Streets", "Woods"}

			initialMap := settings.Map

			optioncontent := container.NewVBox()

			for _, mapoption := range options {
				if strings.ToLower(mapoption) == initialMap {
					initialMap = mapoption
				}
			}

			mapSelectedinfoText := canvas.NewText("Selected: "+initialMap, color.RGBA{251, 243, 243, 255})

			for _, option := range options {
				optioncontent.Add(widget.NewButton(option, func() {
					// What do clicking on an option does

					mapSelectedinfoText.Text = "Selected: " + option

					optionlow := strings.ToLower(option)
					settings.Map = optionlow

					mapSelectedinfoText.Refresh()
				}))
			}

			optioncontent.Add(mapSelectedinfoText)

			dialog.ShowCustomConfirm("Maps", "Confirm", "Cancel", optioncontent, func(confirmed bool) {
				if confirmed {
					settings.Save()
					routineCanContinue = true
				} else {
					settings.Map = strings.ToLower(initialMap)
					routineCanContinue = true
				}
			}, Window)
		}),

		widget.NewButton("Settings", func() {
			// ForcePath Entry
			forcePathEntry := widget.NewEntry()
			forcePathEntry.SetText(settings.Forcepath)

			// Theme dropdown
			themeOptions := []string{"Light", "Dark", "Maelstrom"}
			themeDropdown := widget.NewSelect(themeOptions, func(value string) {})

			for _, themename := range themeOptions {
				if strings.ToLower(themename) == settings.Theme {
					themeDropdown.SetSelected(themename)
				}
			}

			// MapSize slider
			mapSizeSlider := widget.NewSlider(300, 2160) // range example
			mapSizeSlider.SetValue(float64(settings.MapSize))
			mapSizeLabel := widget.NewLabel(fmt.Sprintf("Map Size: %.0f", settings.MapSize))
			mapSizeSlider.OnChanged = func(v float64) {
				mapSizeLabel.SetText(fmt.Sprintf("Map Size: %d", int(v)))
			}

			playerSizeOptions := []string{"16", "32", "64", "96", "128", "256"}
			playerSizeDropdown := widget.NewSelect(playerSizeOptions, func(value string) {})
			playerSizeDropdown.SetSelected(fmt.Sprint(settings.PlayerSize))

			iconSizeOptions := []string{"8", "16", "32", "64"}
			iconSizeDropdown := widget.NewSelect(iconSizeOptions, func(value string) {})
			iconSizeDropdown.SetSelected(fmt.Sprint(settings.IconSize))

			iconTextSizeOptions := []string{"8", "16", "24", "32"}
			iconTextSizeDropdown := widget.NewSelect(iconTextSizeOptions, func(value string) {})
			iconTextSizeDropdown.SetSelected(fmt.Sprint(settings.IconTextSize))

			// Zoom Level slider
			zoomSlider := widget.NewSlider(1, 10) // zoom between 1–10
			zoomSlider.SetValue(float64(settings.ZoomLevel))
			zoomLabel := widget.NewLabel(fmt.Sprintf("Zoom Level: %.0f", settings.ZoomLevel))
			zoomSlider.OnChanged = func(v float64) {
				zoomLabel.SetText(fmt.Sprintf("Zoom Level: %d", int(v)))
			}

			// Scan Speed slider
			/*
				scanSpeedSlider := widget.NewSlider(1, 60) // speed between 1 per min and 60 per min
				scanSpeedSlider.SetValue(float64(settings.ScanSpeed))
				scanSpeedLabel := widget.NewLabel(fmt.Sprintf("Scan Speed (scans per minute): %.0f", settings.ScanSpeed))
				scanSpeedSlider.OnChanged = func(v float64) {
					scanSpeedLabel.SetText(fmt.Sprintf("Scan Speed (scans per minute): %d", int(v)))
				}
			*/

			// Show PMC Extracts checkbox
			showPMCExtractsCheck := widget.NewCheck("Show PMC Extracts", func(b bool) {})
			showPMCExtractsCheck.SetChecked(settings.ShowPMCExtracts)

			// Layout inside dialog
			content := container.NewVBox(
				widget.NewLabel("Force Path:"), forcePathEntry,
				widget.NewLabel("Theme:"), themeDropdown,
				mapSizeLabel, mapSizeSlider,
				widget.NewLabel("Player Size:"), playerSizeDropdown,
				widget.NewLabel("Icon Size:"), iconSizeDropdown,
				widget.NewLabel("Icon Text Size:"), iconTextSizeDropdown,
				zoomLabel, zoomSlider,
				// scanSpeedLabel, scanSpeedSlider,
				showPMCExtractsCheck,
			)

			contentscroll := container.NewVScroll(content)

			contentscroll.SetMinSize(fyne.NewSize(250*settings.MapSize/880, 670*settings.MapSize/880))

			// Create dialog
			d := dialog.NewCustomConfirm("Settings", "Save", "Close", contentscroll, func(saved bool) {
				if saved {
					var tempInt int

					settings.Forcepath = forcePathEntry.Text
					settings.Theme = strings.ToLower(themeDropdown.Selected)
					settings.MapSize = float32(math.Round(mapSizeSlider.Value))

					tempInt, _ = strconv.Atoi(playerSizeDropdown.Selected)
					settings.PlayerSize = float32(tempInt)

					tempInt, _ = strconv.Atoi(iconSizeDropdown.Selected)
					settings.IconSize = float32(tempInt)

					tempInt, _ = strconv.Atoi(iconTextSizeDropdown.Selected)
					settings.IconTextSize = float32(tempInt)

					settings.ZoomLevel = float32(math.Round(zoomSlider.Value))
					// settings.ScanSpeed = float32(math.Round(scanSpeedSlider.Value))

					settings.ShowPMCExtracts = showPMCExtractsCheck.Checked

					settings.Save()
				} else {
					settings.Load()
				}
			}, Window)
			d.Show()
		}),
		widget.NewButton("Credits", func() {
			text := "This software was published for free by M4elstr0m at github.com/M4elstr0m\nIf you paid to obtain this software, this is not normal!\n\nThis software has been made for Escape From Tarkov\nA huge thanks to Tarkov.dev and Shebuka for creating all these useful assets and allowing me to use them\n\nThis software was developped in Golang using fyne/v2\n\nPlease refer to README.md for more informations!"

			content := container.NewVBox(
				widget.NewLabelWithStyle(text, fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
			)

			d := dialog.NewCustom("Credits", "Close", content, Window)
			d.Show()
		}),
		widget.NewButtonWithIcon(" Open Folder", icon.LoadResource("folder"), func() { exec.Command("explorer", screenshots.GetScreenshotFolderPath(settings)).Start() }),
	)

	// must repeat every 30 sec

	data := screenshots.GetData(settings)

	mapName := settings.Map

	mapjson := maps.LoadJSON()

	wOffset := leftPanel.MinSize().Width

	tarmap := maps.Load(settings, mapName, wOffset)

	containerIcons := container.NewWithoutLayout()

	if settings.ShowPMCExtracts {
		icon.ShowPMCExtracts(containerIcons, settings, mapjson[mapName], tarmap)
	}

	player_coords := convert.Player(mapjson[mapName], tarmap, data)

	player := icon.Load(settings, "player", player_coords.Rx)

	player.Move(fyne.NewPos(float32(player_coords.X)-float32(settings.PlayerSize)/2, float32(player_coords.Z)-float32(settings.PlayerSize)/2))

	timeDisplay := time.TimeDisplay(time.ParseTime(data.Hr, ":", 24))

	// Zoom feature
	/*
		if settings.ZoomLevel > 1 && settings.ZoomLevel <= 10 {
			// Window size (unchanged)
			winSize := Window.Canvas().Size()

			// --- Scale the map ---
			mapWidth := float32(tarmap.Size().Width) * float32(settings.ZoomLevel)
			mapHeight := float32(tarmap.Size().Height) * float32(settings.ZoomLevel)
			tarmap.Resize(fyne.NewSize(mapWidth, mapHeight))

			// --- Player coordinates (scaled) ---
			playerX := float32(player_coords.X) * float32(settings.ZoomLevel)
			playerY := float32(player_coords.Z) * float32(settings.ZoomLevel)

			// --- Centering offset ---
			centerX := winSize.Width / 2
			centerY := winSize.Height / 2
			offsetX := centerX - playerX
			offsetY := centerY - playerY

			// Move the scaled map so player is centered
			tarmap.Move(fyne.NewPos(offsetX, offsetY))

			// moves icons
			for _, obj := range containerIcons.Objects {
				if c, ok := obj.(*fyne.Container); ok {
					for _, child := range c.Objects {
						child.Move(fyne.NewPos(child.Position().X*settings.ZoomLevel+offsetX, child.Position().Y*settings.ZoomLevel+offsetY))
					}
				}
			}

			// Position the player relative to map offset
			player.Move(fyne.NewPos(playerX+offsetX, playerY+offsetY))
		}
	*/

	// end of must repeat every 30 sec

	mapLayer := container.NewWithoutLayout(tarmap)
	containerIcons.Add(player)
	containerMap := container.NewStack(mapLayer, containerIcons)

	timeDisplayPanel := container.NewBorder(timeDisplay, nil, nil, nil)

	topPanel := container.NewHBox(layout.NewSpacer(), timeDisplayPanel)

	centerStack := container.NewStack(containerMap, topPanel)

	//mainContent := container.NewBorder(nil, nil, leftPanel, nil, centerStack)

	mainContent := container.NewStack(
		centerStack, // base layer
		container.NewHBox(
			leftPanel, // overlay
		),
	)

	Window.Resize(fyne.NewSize(settings.MapSize+wOffset, settings.MapSize))
	Window.SetContent(mainContent)

	// 🔄 start repeating loop here
	var scanspeedsetting float32 = settings.ScanSpeed
	ticker := gotime.NewTicker(gotime.Duration(scanspeedsetting) / 60 * gotime.Second)

	oldsettings := settings
	settings.ZoomLevel = zoomLevelStartUpSetting

	settings.Save()

	go func() {
		for range ticker.C {
			fyne.Do(func() {
				scanspeedsetting = settings.ScanSpeed

				if routineCanContinue {
					maphaschanged := false
					if settings.Map != oldsettings.Map {
						mapName = settings.Map
						tarmap = maps.Load(settings, mapName, wOffset)
						mapLayer.Objects[0] = tarmap
						mapLayer.Refresh()
						maphaschanged = true
					}

					olddata := data
					data = screenshots.GetData(settings)

					if settings != oldsettings {

						containerIcons.RemoveAll()

						if settings.ShowPMCExtracts {
							icon.ShowPMCExtracts(containerIcons, settings, mapjson[mapName], tarmap)
						}

						containerIcons.Add(player)

						player = icon.Load(settings, "player", player_coords.Rx)
						player.Move(fyne.NewPos(
							float32(player_coords.X)-float32(settings.PlayerSize)/2,
							float32(player_coords.Z)-float32(settings.PlayerSize)/2,
						))
						player.Refresh()
						containerIcons.Objects[len(containerIcons.Objects)-1] = player

						containerIcons.Refresh()

						for _, obj := range containerIcons.Objects {
							if _, ok := obj.(*fyne.Container); ok {
								obj.Refresh()
							}
						}

						if settings.Theme != oldsettings.Theme {
							App.Settings().SetTheme(theme.Load(settings.Theme))
						}

					}

					if olddata != data || maphaschanged {
						// update time
						timeDisplay = time.TimeDisplay(time.ParseTime(data.Hr, ":", 24))

						timeDisplayPanel.Objects[0] = timeDisplay
						timeDisplayPanel.Layout = container.NewBorder(timeDisplay, nil, nil, nil).Layout
						timeDisplayPanel.Refresh()

						// update player position
						player_coords = convert.Player(mapjson[settings.Map], tarmap, data)

						player = icon.Load(settings, "player", player_coords.Rx)
						player.Move(fyne.NewPos(
							float32(player_coords.X)-float32(settings.PlayerSize)/2,
							float32(player_coords.Z)-float32(settings.PlayerSize)/2,
						))
						player.Refresh()

						containerIcons.RemoveAll()

						if settings.ShowPMCExtracts {
							icon.ShowPMCExtracts(containerIcons, settings, mapjson[mapName], tarmap)
						}

						containerIcons.Add(player)

						containerIcons.Refresh()

						for _, obj := range containerIcons.Objects {
							if _, ok := obj.(*fyne.Container); ok {
								obj.Refresh()
							}
						}

					}

					if oldsettings.MapSize != settings.MapSize {
						tarmap = maps.Load(settings, mapName, wOffset)
						mapLayer.Objects[0] = tarmap
						mapLayer.Refresh()
						Window.Resize(fyne.NewSize(settings.MapSize+wOffset, settings.MapSize))

						player_coords = convert.Player(mapjson[settings.Map], tarmap, data)

						// update player position
						player.Move(fyne.NewPos(
							float32(player_coords.X)-float32(settings.PlayerSize)/2,
							float32(player_coords.Z)-float32(settings.PlayerSize)/2,
						))
						player.Refresh()

						containerIcons.RemoveAll()

						if settings.ShowPMCExtracts {
							icon.ShowPMCExtracts(containerIcons, settings, mapjson[mapName], tarmap)
						}

						containerIcons.Add(player)

						containerIcons.Refresh()

						for _, obj := range containerIcons.Objects {
							if _, ok := obj.(*fyne.Container); ok {
								obj.Refresh()
							}
						}
					}

					if oldsettings.ZoomLevel != settings.ZoomLevel {
						// reset map
						tarmap = maps.Load(settings, mapName, wOffset)
						mapLayer.Objects[0] = tarmap
						mapLayer.Refresh()

						player_coords = convert.Player(mapjson[settings.Map], tarmap, data)

						// update player position
						player.Move(fyne.NewPos(
							float32(player_coords.X)-float32(settings.PlayerSize)/2,
							float32(player_coords.Z)-float32(settings.PlayerSize)/2,
						))
						player.Refresh()

						containerIcons.RemoveAll()

						if settings.ShowPMCExtracts {
							icon.ShowPMCExtracts(containerIcons, settings, mapjson[mapName], tarmap)
						}

						containerIcons.Add(player)

						containerIcons.Refresh()

						for _, obj := range containerIcons.Objects {
							if _, ok := obj.(*fyne.Container); ok {
								obj.Refresh()
							}
						}
						// reset map

						if settings.ZoomLevel > 1 && settings.ZoomLevel <= 10 {
							// Window size (unchanged)
							winSize := Window.Canvas().Size()

							// --- Scale the map ---
							mapWidth := float32(tarmap.Size().Width) * float32(settings.ZoomLevel)
							mapHeight := float32(tarmap.Size().Height) * float32(settings.ZoomLevel)
							tarmap.Resize(fyne.NewSize(mapWidth, mapHeight))

							// --- Player coordinates (scaled) ---
							playerX := float32(player_coords.X) * float32(settings.ZoomLevel)
							playerY := float32(player_coords.Z) * float32(settings.ZoomLevel)

							// --- Centering offset ---
							centerX := winSize.Width / 2
							centerY := winSize.Height / 2
							offsetX := centerX - playerX
							offsetY := centerY - playerY

							// Move the scaled map so player is centered
							tarmap.Move(fyne.NewPos(offsetX, offsetY))

							// moves icons
							for _, obj := range containerIcons.Objects {
								if c, ok := obj.(*fyne.Container); ok {
									for _, child := range c.Objects {
										child.Move(fyne.NewPos(child.Position().X*settings.ZoomLevel+offsetX, child.Position().Y*settings.ZoomLevel+offsetY))
									}
								}
							}

							// Position the player relative to map offset
							player.Move(fyne.NewPos(playerX+offsetX, playerY+offsetY))

						}
					}

					oldsettings = settings
					maphaschanged = false
				}
			})
		}
	}()

	// ✅ Now start app loop

	Window.ShowAndRun()

}

/*
func resetZoom(tarmap, player *canvas.Image, containerIcons *fyne.Container, player_coords screenshots.ExtractedData, Window fyne.Window) {
	// --- Reset map size to original ---
	origMapWidth := float32(tarmap.Image.Bounds().Dx())
	origMapHeight := float32(tarmap.Image.Bounds().Dy())
	tarmap.Resize(fyne.NewSize(origMapWidth, origMapHeight))

	// --- Window size ---
	winSize := Window.Canvas().Size()

	// --- Player coordinates ---
	playerX := float32(player_coords.X)
	playerY := float32(player_coords.Z)

	// --- Centering offset ---
	centerX := winSize.Width / 2
	centerY := winSize.Height / 2
	offsetX := centerX - playerX
	offsetY := centerY - playerY

	// Move the map to center
	tarmap.Move(fyne.NewPos(offsetX, offsetY))

	// Reset icon positions
	for _, obj := range containerIcons.Objects {
		if c, ok := obj.(*fyne.Container); ok {
			for _, child := range c.Objects {
				child.Move(fyne.NewPos(child.Position().X-offsetX, child.Position().Y-offsetY))
			}
		}
	}

	// Reset player position
	player.Move(fyne.NewPos(playerX+offsetX, playerY+offsetY))

	// Refresh canvas to apply changes
	tarmap.Refresh()
	player.Refresh()
	containerIcons.Refresh()
}
*/

// go build -trimpath -ldflags="-s -w -H=windowsgui" -o "TarkovMapTracker.exe"
// go build -trimpath -ldflags="-s -w -H=windowsgui" -o "TarkovMapTracker.exe" .\main\TarkovMapTracker
