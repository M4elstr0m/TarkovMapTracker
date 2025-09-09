package screenshots

import (
	"os"
	"os/user"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/M4elstr0m/devTarkovMapTracker/internal/settings"
	"github.com/M4elstr0m/devTarkovMapTracker/internal/utils"
)

// Extracted data from a screenshot
type ExtractedData struct {
	X float64 // X in-game coordinates
	Y float64 // Y in-game coordinates
	Z float64 // Z in-game coordinates

	Lrx float64 // Local Rotation on X axis
	Rx  float64 // Rotation on X axis

	Lry float64 // Local Rotation on Y axis
	Ry  float64 // Rotation on Y axis

	Hr float64 // In-game time
}

func GetScreenshotFolderPath(stgs settings.Settings) string {
	// it may not work if screenshots are in the same folder as TMT ; But who would do that?
	var forcepath string = utils.NormalizePath(stgs.Forcepath)

	if forcepath != "." {
		return forcepath
	}

	username, err := user.Current()
	if err != nil {
		panic(err)
	}

	var screenshotFolder string = filepath.Join(username.HomeDir, "Documents", "Escape from Tarkov", "Screenshots")

	// here -> i could save screenshotFolder in `forcepath` to go quicker on next execution

	return screenshotFolder
}

func GetScreenshot(screenshotsFolder string) string {

	scrFiles, err := os.ReadDir(screenshotsFolder)
	if err != nil { // fallback
		screenshotsFolder = "/"
		scrFiles, err = os.ReadDir(screenshotsFolder)
		if err != nil {
			panic(err)
		}
	}

	var mostRecentScr string
	var mostRecentScrTime int64

	for _, scr := range scrFiles {
		if strings.HasSuffix(strings.ToLower(scr.Name()), ".png") {
			info, _ := scr.Info()

			if info.ModTime().Unix() > mostRecentScrTime {
				mostRecentScrTime = info.ModTime().Unix()
				mostRecentScr = scr.Name()
			}
		}
	}

	return mostRecentScr
}

func parseFloatPreError(s string) float64 {
	newFloat, err := strconv.ParseFloat(s, 64)
	if err != nil {
		panic(err)
	}
	return newFloat
}

func ExtractCoordinates(mostRecentScr string) ExtractedData {
	if strings.Count(mostRecentScr, "_") < 2 {
		return ExtractedData{X: -9999.0, Z: -9999.0, Hr: -1}
	}

	var extractedData ExtractedData = ExtractedData{Hr: -1}

	var sections []string = strings.Split(mostRecentScr, "_") // All different sections in file's name

	for i := 1; i < len(sections); i++ { // There is 4 "sections" in file's name, but only the 3 last are worth interest
		var section []string = strings.Split(sections[i], ", ")

		switch i { // instead of switch() i could have Marshal each section individually and unmarshal it into the struct; prettier but less readable
		case 1: // Coordinates section
			extractedData.X = parseFloatPreError(section[0])
			extractedData.Y = parseFloatPreError(section[1])
			extractedData.Z = parseFloatPreError(section[2])

		case 2: // Rotation section
			extractedData.Lrx = parseFloatPreError(section[0])
			extractedData.Rx = parseFloatPreError(section[1])

			extractedData.Lry = parseFloatPreError(section[2])
			if len(sections) >= 4 {
				extractedData.Ry = parseFloatPreError(section[3])
			} else {
				suffixremoved := strings.Split(section[3], " ")[0] // this happens on factory, because there is no time data
				extractedData.Ry = parseFloatPreError(suffixremoved)
			}

		case 3: // In-game time section
			var time string = strings.Split(section[0], " ")[0] // first part of the last section (the second part is the extension '.png')

			extractedData.Hr = parseFloatPreError(time)
		}
	}

	return extractedData
}

func GetData(stgs settings.Settings) ExtractedData {
	var scrFolder string = GetScreenshotFolderPath(stgs)
	var mostRecentScr string = GetScreenshot(scrFolder)
	var extractedData ExtractedData = ExtractCoordinates(mostRecentScr)

	return extractedData
}
