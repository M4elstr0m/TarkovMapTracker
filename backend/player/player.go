package player

import (
	"fmt"
	"log"

	"github.com/M4elstr0m/TarkovMapTracker/backend/config"
	"github.com/M4elstr0m/TarkovMapTracker/backend/coordinates"
	"github.com/M4elstr0m/TarkovMapTracker/backend/embedded"
	glu "github.com/M4elstr0m/go-logging-utils"
	"github.com/wailsapp/wails/v3/pkg/application"
)

var Self *Player = &Player{
	CurrentLocation: coordinates.Coordinates{
		Valid: false, // should already be false
	},
}

var List []*Player = []*Player{Self}

type Player struct {
	Username string `json:"username"`

	CurrentLocation coordinates.Coordinates    `json:"coordinates"`
	HistoryLocation [9]coordinates.Coordinates `json:"history"`
}

type ReactPlayer struct {
	Username string                               `json:"username"`
	X        float64                              `json:"x"` // x
	Y        float64                              `json:"y"` // z in game
	R        float64                              `json:"r"` // rotation
	Valid    bool                                 `json:"valid"`
	GameX    float64                              `json:"game_x"`
	GameY    float64                              `json:"game_y"` // height
	GameZ    float64                              `json:"game_z"`
	IsSelf   bool                                 `json:"is_self"`
	Map      string                               `json:"map"`
	Outdated bool                                 `json:"outdated"`
	History  []embedded.TYPE_ReactPOI_Coordinates `json:"history"`
}

func (p *Player) PlaceInHistory(coordinates coordinates.Coordinates) {
	copy(p.HistoryLocation[1:], p.HistoryLocation[0:]) // shifts every element to the right but the two first elements

	p.HistoryLocation[0] = coordinates // this completes it
}

func (p *Player) ClearHistory() {
	p.HistoryLocation = [9]coordinates.Coordinates{}
}

func (p *Player) UseData(coordinates coordinates.Coordinates) {
	if coordinates.Valid {
		p.PlaceInHistory(p.CurrentLocation)
		p.CurrentLocation = coordinates
	}
}

func ConvertAllPlayersLocations() (convertedLocations []ReactPlayer) {
	log.Printf(glu.Info()+"processing coordinates with map '%v'", config.Current.CurrentMap)

	for i, p := range List {
		var isSelf bool = i == 0

		log.Printf(glu.Info()+"converting coordinates of player '%v'", p.Username)

		var history []embedded.TYPE_ReactPOI_Coordinates = make([]embedded.TYPE_ReactPOI_Coordinates, 0, len(p.HistoryLocation))

		var x, y, r float64 = p.CurrentLocation.Convert()
		if isSelf { // send time to frontend
			var timeString string

			duration := p.CurrentLocation.Time
			if duration == 0 {
				timeString = "??:??"
			} else {
				hours := int(duration.Hours())
				minutes := int(duration.Minutes()) % 60
				timeString = fmt.Sprintf("%02d:%02d", hours, minutes)
			}

			app := application.Get()
			app.Event.EmitEvent(&application.CustomEvent{
				Name: "tmt:map:time-change",
				Data: timeString,
			})
		}

		for _, location := range p.HistoryLocation {
			if location.Valid {
				location.Rotation = true

				h_x, h_y, h_r := location.Convert()

				history = append(history, embedded.TYPE_ReactPOI_Coordinates{
					X: int(h_x),
					Y: int(h_y),
					R: h_r,
				})
			}
		}

		var converted ReactPlayer = ReactPlayer{
			Username: p.Username,
			X:        x,
			Y:        y,
			R:        r,
			Valid:    p.CurrentLocation.Valid,
			GameX:    p.CurrentLocation.X,
			GameY:    p.CurrentLocation.Y,
			GameZ:    p.CurrentLocation.Z,
			IsSelf:   isSelf,
			Map:      p.CurrentLocation.Map,
			Outdated: p.CurrentLocation.Outdated(config.Current.CurrentMap, config.Current.RaidAt),
			History:  history,
		}

		convertedLocations = append(convertedLocations, converted)

	}

	return convertedLocations
}

func (p *Player) ConvertHistory() {

}
