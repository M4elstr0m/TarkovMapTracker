package screenshots

import (
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/M4elstr0m/TarkovMapTracker/backend/coordinates"
	glu "github.com/M4elstr0m/go-logging-utils"
)

func ExtractData(screenshotFilename string) (coordinates.Coordinates, error) {
	if strings.Count(screenshotFilename, "_") < 2 {
		return coordinates.Coordinates{Valid: false}, nil // it is just a simple error when the screenshot is taken out of a map, no need for handling
	}

	var coords coordinates.Coordinates = coordinates.Coordinates{Rotation: true}

	var expectedValues map[int]int = map[int]int{1: 3, 2: 4}

	var segments []string = strings.Split(screenshotFilename, "_")

	for i := 1; i < len(segments); i++ { // There is 4 "segments" in file's name, but only the 3 last are worth interest
		var s []string = strings.Split(segments[i], ", ")
		var err error

		if len(s) < expectedValues[i] {
			err = fmt.Errorf("expected %d values, got %d", expectedValues[i], len(s))
			log.Println(glu.Warning()+"unexpected screenshot file name:", err)
			return coords, err
		}

		switch i {
		case 1: // Coordinates segment
			coords.X, err = strconv.ParseFloat(s[0], 64)
			if err != nil {
				log.Println(glu.Warning()+"failed to parse float 'X':", err)
				return coords, err
			}
			coords.Y, err = strconv.ParseFloat(s[1], 64)
			if err != nil {
				log.Println(glu.Warning()+"failed to parse float 'Y':", err)
				return coords, err
			}
			coords.Z, err = strconv.ParseFloat(s[2], 64)
			if err != nil {
				log.Println(glu.Warning()+"failed to parse float 'Z':", err)
				return coords, err
			}

		case 2: // Rotation section
			coords.Qx, err = strconv.ParseFloat(s[0], 64)
			if err != nil {
				log.Println(glu.Warning()+"failed to parse float 'Qx':", err)
				return coords, err
			}
			coords.Qy, err = strconv.ParseFloat(s[1], 64)
			if err != nil {
				log.Println(glu.Warning()+"failed to parse float 'Qy':", err)
				return coords, err
			}

			coords.Qz, err = strconv.ParseFloat(s[2], 64)
			if err != nil {
				log.Println(glu.Warning()+"failed to parse float 'Qz':", err)
				return coords, err
			}

			if len(segments) < 4 {
				s[3] = strings.Split(s[3], " ")[0] // this happens on factory, because there is no time data
			}
			coords.Qw, err = strconv.ParseFloat(s[3], 64)
			if err != nil {
				log.Println(glu.Warning()+"failed to parse float 'Qw':", err)
				return coords, err
			}

		case 3: // In-game time section
			var stringTime string = strings.Split(s[0], " ")[0] // first part of the last segment (the second part is the extension '.png')

			decimalTime, err := strconv.ParseFloat(stringTime, 64)
			if err != nil {
				log.Println(glu.Warning()+"failed to parse float 'Time':", err)
				return coords, err
			}

			coords.Time = time.Duration(decimalTime * float64(time.Hour))

		}
	}

	coords.Valid = true

	return coords, nil
}
