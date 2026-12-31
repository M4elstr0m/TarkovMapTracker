package coordinates

import (
	"log"
	"math"
	"time"

	"github.com/M4elstr0m/TarkovMapTracker/backend/config"
	"github.com/M4elstr0m/TarkovMapTracker/backend/embedded"
	"github.com/M4elstr0m/TarkovMapTracker/backend/quaternion"
	glu "github.com/M4elstr0m/go-logging-utils"
)

var (
	MapWidthOnDisplay  int
	MapHeightOnDisplay int
)

// In-game object with in-game coordinates
type Coordinates struct {
	X float64 // X in-game coordinates
	Y float64 // Y in-game coordinates
	Z float64 // Z in-game coordinates

	Qx float64 // Quaternion on X
	Qy float64 // Quaternion on Y
	Qz float64 // Quaternion on Z
	Qw float64 // Quaternion on W

	Time time.Duration // In-game time

	Rotation bool // If rotation matters for this object
	Valid    bool // Is the data safe to use

	Map     string
	TakenAt int64
}

// Converts in-game coordinates into useable X, Y, R floats to place on the frontend
func (coords *Coordinates) Convert() (X, Y, R float64) {
	if !coords.Valid {
		return 0, 0, 0
	}

	var mapWidth, mapHeight int = MapWidthOnDisplay, MapHeightOnDisplay

	if mapWidth <= 0 || mapHeight <= 0 {
		return 0, 0, 0
	}

	var currentMap string = config.Current.CurrentMap

	mapData, ok := embedded.MapsData[currentMap]
	if !ok {
		log.Fatalln(glu.Fatal()+"invalid map name hardcoded in source:", currentMap)
	} else if mapData == nil {
		log.Fatalln(glu.Fatal()+"mapData attribute is referring a nil pointer:", currentMap)
	}

	var xmin, xmax float64 = mapData.Global.XMin, mapData.Global.XMax
	var zmin, zmax float64 = mapData.Global.ZMin, mapData.Global.ZMax

	var xdis, zdis float64 = math.Abs(xmax - xmin), math.Abs(zmax - zmin)

	switch mapData.Global.CoordinatesRotation {
	case 180:
		X = (xmax - coords.X) * float64(mapWidth) / xdis
		Y = (coords.Z - zmin) * float64(mapHeight) / zdis

		if coords.Rotation {
			R = (quaternion.Quaternion{X: coords.Qx, Y: coords.Qy, Z: coords.Qz, W: coords.Qw}.YawDegrees() - float64(mapData.Global.CoordinatesRotation-90))
		}
	case 270:
		u := (float64(xmax) - coords.X) / xdis
		v := (coords.Z - float64(zmin)) / zdis

		X = v * float64(mapWidth)
		Y = (1 - u) * float64(mapHeight)

		if coords.Rotation {
			R = (quaternion.Quaternion{X: coords.Qx, Y: coords.Qy, Z: coords.Qz, W: coords.Qw}.YawDegrees() - float64(mapData.Global.CoordinatesRotation-180))
		}
	case 90:
		u := (coords.X - float64(xmin)) / xdis
		v := (coords.Z - float64(zmin)) / zdis

		X = (1 - v) * float64(mapWidth)
		Y = (1 - u) * float64(mapHeight)

		if coords.Rotation {
			R = (quaternion.Quaternion{X: coords.Qx, Y: coords.Qy, Z: coords.Qz, W: coords.Qw}.YawDegrees() - float64(mapData.Global.CoordinatesRotation-90))
		}
	default:
		log.Fatalln(glu.Fatal()+"invalid map coordinates rotation hardcoded in source:", mapData.Global.CoordinatesRotation)
	}

	return X, Y, R
}

func UserLastLocationToCoordinates(lastLocation config.Config_UserLastLocation) Coordinates {
	return Coordinates(lastLocation)
}

func CoordinatesToUserLastLocation(coordinates Coordinates) config.Config_UserLastLocation {
	return config.Config_UserLastLocation(coordinates)
}

// Outdated tells apart a position of another map or of an earlier raid
func (coords *Coordinates) Outdated(currentMap string, raidAt int64) bool {
	isElsewhere := coords.Map != "" && coords.Map != currentMap

	return coords.Valid && (isElsewhere || coords.TakenAt < raidAt)
}
