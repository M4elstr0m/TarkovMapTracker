package main

import (
	"errors"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
)

// MapGlobal mirrors the map metadata embedded in TarkovMapTracker. The bounds
// are in-game world units (X/Z plane) and CoordinatesRotation is the rotation
// that was applied when the community map image was drawn (90, 180 or 270).
type MapGlobal struct {
	Name                string  `json:"name"`
	DisplayName         string  `json:"display_name"`
	Description         string  `json:"description"`
	XMin                float64 `json:"xmin"`
	XMax                float64 `json:"xmax"`
	ZMin                float64 `json:"zmin"`
	ZMax                float64 `json:"zmax"`
	CoordinatesRotation int     `json:"coordinates_rotation"`
}

func (m MapGlobal) XRange() float64 { return math.Abs(m.XMax - m.XMin) }
func (m MapGlobal) ZRange() float64 { return math.Abs(m.ZMax - m.ZMin) }

func (m MapGlobal) ValidRotation() bool {
	return m.CoordinatesRotation == 90 || m.CoordinatesRotation == 180 || m.CoordinatesRotation == 270
}

// Aspect returns the aspect ratio of the map-view container used by the
// original app: bounds aspect for a 180 degree map, swapped for 90/270.
func (m MapGlobal) Aspect() float64 {
	xr, zr := m.XRange(), m.ZRange()
	if xr <= 0 || zr <= 0 {
		return 1
	}
	if m.CoordinatesRotation == 180 {
		return xr / zr
	}
	return zr / xr
}

// WorldToLocal converts in-game X/Z coordinates into pixel coordinates inside a
// w x h map image, matching backend/coordinates.(*Coordinates).Convert.
func (m MapGlobal) WorldToLocal(x, z, w, h float64) (float64, float64, bool) {
	if w <= 0 || h <= 0 || !m.ValidRotation() {
		return 0, 0, false
	}
	xr, zr := m.XRange(), m.ZRange()
	if xr <= 0 || zr <= 0 {
		return 0, 0, false
	}
	xn := (x - m.XMin) / xr
	zn := (z - m.ZMin) / zr
	switch m.CoordinatesRotation {
	case 90:
		return (1 - zn) * w, (1 - xn) * h, true
	case 180:
		return (1 - xn) * w, zn * h, true
	case 270:
		return zn * w, xn * h, true
	default:
		return 0, 0, false
	}
}

// LocalToWorld is the inverse of WorldToLocal.
func (m MapGlobal) LocalToWorld(px, py, w, h float64) (float64, float64, bool) {
	if w <= 0 || h <= 0 || !m.ValidRotation() {
		return 0, 0, false
	}
	xr, zr := m.XRange(), m.ZRange()
	if xr <= 0 || zr <= 0 {
		return 0, 0, false
	}
	var xn, zn float64
	switch m.CoordinatesRotation {
	case 90:
		zn = 1 - px/w
		xn = 1 - py/h
	case 180:
		xn = 1 - px/w
		zn = py / h
	case 270:
		zn = px / w
		xn = py / h
	default:
		return 0, 0, false
	}
	return m.XMin + xn*xr, m.ZMin + zn*zr, true
}

// MarkerRotation returns the clockwise CSS/canvas rotation of the player icon.
// The icon bitmap points left at 0 degrees.
func (m MapGlobal) MarkerRotation(yawDeg float64) float64 {
	return normalizeDegrees(yawDeg - float64(m.CoordinatesRotation-90))
}

func normalizeDegrees(d float64) float64 {
	d = math.Mod(d, 360)
	if d > 180 {
		d -= 360
	} else if d <= -180 {
		d += 360
	}
	return d
}

// YawDegrees converts the camera quaternion from a Tarkov screenshot filename
// into a heading in degrees. Formula matches the original backend:
// atan2(2*(w*y + x*z), 1 - 2*(y*y + z*z)).
func YawDegrees(qx, qy, qz, qw float64) float64 {
	sin := 2 * (qw*qy + qx*qz)
	cos := 1 - 2*(qy*qy+qz*qz)
	return normalizeDegrees(math.Atan2(sin, cos) * 180 / math.Pi)
}

type ScreenshotData struct {
	X, Y, Z        float64
	Qx, Qy, Qz, Qw float64
	TimeHours      float64
	HasTime        bool
	YawDeg         float64
	Filename       string
}

var screenshotNameRe = regexp.MustCompile(
	`(?i)^\d{4}-\d{2}-\d{2}\[\d{2}-\d{2}\]_?\s*` +
		`(-?\d+(?:\.\d+)?),\s*(-?\d+(?:\.\d+)?),\s*(-?\d+(?:\.\d+)?)_` +
		`(-?\d+(?:\.\d+)?),\s*(-?\d+(?:\.\d+)?),\s*(-?\d+(?:\.\d+)?),\s*(-?\d+(?:\.\d+)?)_` +
		`(-?\d+(?:\.\d+)?)(?:\s+\(\d+\))?\.png$`,
)

var numberRe = regexp.MustCompile(`[-+]?(?:\d+(?:\.\d*)?|\.\d+)(?:[eE][-+]?\d+)?`)

// ParseScreenshotFilename extracts the player position, camera quaternion and
// optional raid time from an Escape from Tarkov screenshot filename.
//
// Example:
//
//	2026-09-04[18-33]_7.86, 38.06, -27.57_-0.03307, -0.13322, 0.00384, -0.99053_21.87 (0).png
func ParseScreenshotFilename(name string) (ScreenshotData, error) {
	base := strings.TrimSpace(strings.ReplaceAll(name, `\`, `/`))
	if i := strings.LastIndex(base, "/"); i >= 0 {
		base = base[i+1:]
	}
	if base == "" {
		return ScreenshotData{}, errors.New("empty filename")
	}
	if !strings.EqualFold(dotExt(base), ".png") {
		return ScreenshotData{}, fmt.Errorf("not a PNG file: %s", base)
	}

	var nums []float64
	if m := screenshotNameRe.FindStringSubmatch(base); m != nil {
		nums = make([]float64, 0, 8)
		for _, s := range m[1:] {
			v, err := strconv.ParseFloat(s, 64)
			if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
				return ScreenshotData{}, fmt.Errorf("invalid number %q in filename", s)
			}
			nums = append(nums, v)
		}
	} else {
		// Fallback for slightly different spacing / no timestamp prefix,
		// mirroring the original split-based parser.
		parts := strings.Split(strings.TrimSuffix(base, dotExt(base)), "_")
		if len(parts) < 3 {
			return ScreenshotData{}, fmt.Errorf("not a Tarkov screenshot filename: %s", base)
		}
		got := 0
		for i := 1; i <= 2 && i < len(parts); i++ {
			for _, s := range numberRe.FindAllString(parts[i], -1) {
				v, err := strconv.ParseFloat(s, 64)
				if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
					return ScreenshotData{}, fmt.Errorf("invalid number %q in filename", s)
				}
				nums = append(nums, v)
				got++
			}
		}
		if got < 7 {
			return ScreenshotData{}, fmt.Errorf("not enough coordinates in filename: %s", base)
		}
		// Time is the leading number of the 4th underscore field, if present.
		hasTime := false
		if len(parts) > 3 {
			if s := numberRe.FindString(parts[3]); s != "" {
				if v, err := strconv.ParseFloat(s, 64); err == nil && !math.IsNaN(v) && !math.IsInf(v, 0) {
					nums = append(nums, v)
					hasTime = true
				}
			}
		}
		if !hasTime {
			nums = append(nums, 0)
		}
	}

	if len(nums) < 7 {
		return ScreenshotData{}, fmt.Errorf("not enough values in filename: %s", base)
	}
	d := ScreenshotData{
		X: nums[0], Y: nums[1], Z: nums[2],
		Qx: nums[3], Qy: nums[4], Qz: nums[5], Qw: nums[6],
		Filename: base,
	}
	if len(nums) >= 8 {
		d.TimeHours = nums[7]
		d.HasTime = true
	}
	d.YawDeg = YawDegrees(d.Qx, d.Qy, d.Qz, d.Qw)
	return d, nil
}

func dotExt(name string) string {
	for i := len(name) - 1; i >= 0; i-- {
		if name[i] == '.' {
			return name[i:]
		}
		if name[i] == '/' || name[i] == '\\' {
			break
		}
	}
	return ""
}

// formatGameTime renders the raid time stored in the filename (hours) as HH:MM.
func formatGameTime(hours float64) string {
	if math.IsNaN(hours) || math.IsInf(hours, 0) || hours < 0 {
		return ""
	}
	totalMinutes := int(math.Round(hours * 60))
	rem := totalMinutes % (24 * 60)
	if rem < 0 {
		rem += 24 * 60
	}
	return fmt.Sprintf("%02d:%02d", rem/60, rem%60)
}
