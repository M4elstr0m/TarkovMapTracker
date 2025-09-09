package convert

import (
	"math"
	"slices"

	"fyne.io/fyne/v2/canvas"
	"github.com/M4elstr0m/devTarkovMapTracker/internal/maps"
	"github.com/M4elstr0m/devTarkovMapTracker/internal/screenshots"
)

func Player(mapData maps.MapData, mapCanvas *canvas.Image, data screenshots.ExtractedData) screenshots.ExtractedData {
	var output screenshots.ExtractedData

	xmin, xmax := mapData.Xmin, mapData.Xmax
	zmin, zmax := mapData.Zmin, mapData.Zmax

	xdis, zdis := math.Abs(float64(xmax)-float64(xmin)), math.Abs(float64(zmax)-float64(zmin))

	s := mapCanvas.Size()
	mapWidth, mapHeight := s.Width, s.Height

	if slices.Contains([]string{"customs", "groundzero", "interchange", "lighthouse", "reserve", "shoreline", "streets", "woods"}, mapData.Name) { // 180°
		output.X = (float64(xmax) - data.X) * float64(mapWidth) / xdis
		output.Z = (data.Z - float64(zmin)) * float64(mapHeight) / zdis

		output.Rx = -(Quaternion{X: data.Lrx, Y: data.Rx, Z: data.Lry, W: data.Ry}.YawDegrees() - 90)
	} else if slices.Contains([]string{"factory"}, mapData.Name) { // 90°
		u := (data.X - float64(xmin)) / xdis
		v := (data.Z - float64(zmin)) / zdis

		output.X = (1 - v) * float64(mapWidth)
		output.Z = (1 - u) * float64(mapHeight)

		output.Rx = -(Quaternion{X: data.Lrx, Y: data.Rx, Z: data.Lry, W: data.Ry}.YawDegrees())

	} else if slices.Contains([]string{"labs"}, mapData.Name) { // 270°
		u := (float64(xmax) - data.X) / xdis
		v := (data.Z - float64(zmin)) / zdis

		output.X = v * float64(mapWidth)
		output.Z = (1 - u) * float64(mapHeight)

		output.Rx = -(Quaternion{X: data.Lrx, Y: data.Rx, Z: data.Lry, W: data.Ry}.YawDegrees() - 180)
	}

	output.X += float64(mapCanvas.Position().X)
	output.Z += float64(mapCanvas.Position().Y)

	return output
}

// Same as Player() but without rotation
func Coordinates(mapData maps.MapData, mapCanvas *canvas.Image, data screenshots.ExtractedData) screenshots.ExtractedData {
	var output screenshots.ExtractedData

	xmin, xmax := mapData.Xmin, mapData.Xmax
	zmin, zmax := mapData.Zmin, mapData.Zmax

	xdis, zdis := math.Abs(float64(xmax)-float64(xmin)), math.Abs(float64(zmax)-float64(zmin))

	s := mapCanvas.Size()
	mapWidth, mapHeight := s.Width, s.Height

	if slices.Contains([]string{"customs", "groundzero", "interchange", "lighthouse", "reserve", "shoreline", "streets", "woods"}, mapData.Name) { // 180°
		output.X = (float64(xmax) - data.X) * float64(mapWidth) / xdis
		output.Z = (data.Z - float64(zmin)) * float64(mapHeight) / zdis

	} else if slices.Contains([]string{"factory"}, mapData.Name) { // 90°
		u := (data.X - float64(xmin)) / xdis
		v := (data.Z - float64(zmin)) / zdis

		output.X = (1 - v) * float64(mapWidth)
		output.Z = (1 - u) * float64(mapHeight)

	} else if slices.Contains([]string{"labs"}, mapData.Name) { // 270°
		u := (float64(xmax) - data.X) / xdis
		v := (data.Z - float64(zmin)) / zdis

		output.X = v * float64(mapWidth)
		output.Z = (1 - u) * float64(mapHeight)
	}

	output.X += float64(mapCanvas.Position().X)
	output.Z += float64(mapCanvas.Position().Y)

	return output
}

type Quaternion struct {
	X, Y, Z, W float64
}

// Yaw returns the rotation around the Y axis in radians
func (q Quaternion) Yaw() float64 {
	// atan2(2*(w*y + z*x), 1 - 2*(y*y + z*z))
	siny_cosp := 2 * (q.W*q.Y + q.Z*q.X)
	cosy_cosp := 1 - 2*(q.Y*q.Y+q.Z*q.Z)
	return math.Atan2(siny_cosp, cosy_cosp)
}

// Optionally in degrees
func (q Quaternion) YawDegrees() float64 {
	return q.Yaw() * (180 / math.Pi)
}
