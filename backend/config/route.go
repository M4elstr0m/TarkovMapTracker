package config

import (
	"maps"
	"math"
	"slices"
	"strconv"
	"strings"
)

// in-game units
const RouteStopRadius float64 = 20

// above this many stops left, trying every order gets too slow
const routeExhaustiveLimit int = 8

type Config_Route struct {
	Stops   []string `json:"stops"`
	Planned []string `json:"planned"` // order as created, only set once recalculated
	Reached int      `json:"reached"`
	// freehand drawing, each stroke is a flat list of in-game x,z pairs
	Strokes [][]float64 `json:"strokes"`
	// numbered in order, each one an in-game x,z pair on the drawing
	Milestones [][]float64 `json:"milestones"`
	// order as numbered, only set once recalculated
	PlannedMilestones [][]float64 `json:"planned_milestones"`
}

// Advance skips past every stop within reach of the in-game position, reordering
// what is left when a later stop is reached before the expected one
func (route Config_Route) Advance(x, z float64) (next Config_Route, recalculated bool) {
	if len(route.Strokes) > 0 {
		return route.advanceDrawing(x, z)
	}

	for route.Reached < len(route.Stops) {
		if isWithinReach(route.Stops[route.Reached], x, z) {
			route.Reached++
			continue
		}

		early := route.earlyStop(x, z)
		if early < 0 {
			break
		}
		route = route.detour(early, x, z)
		recalculated = true
	}

	return route, recalculated
}

// an extract closing the route stays last, walking past it must not end the route
func (route Config_Route) hasFinalExtract() bool {
	return len(route.Stops) > 0 && strings.HasPrefix(route.Stops[len(route.Stops)-1], "extract")
}

func (route Config_Route) earlyStop(x, z float64) int {
	for i := route.Reached + 1; i < len(route.Stops); i++ {
		if i == len(route.Stops)-1 && route.hasFinalExtract() {
			break
		}
		// revisits are only due in their turn
		if !slices.Contains(route.Stops[:route.Reached], route.Stops[i]) && isWithinReach(route.Stops[i], x, z) {
			return i
		}
	}

	return -1
}

func (route Config_Route) detour(early int, x, z float64) Config_Route {
	if len(route.Planned) == 0 {
		route.Planned = route.Stops
	}

	done := append(slices.Clone(route.Stops[:route.Reached]), route.Stops[early])
	rest := slices.Delete(slices.Clone(route.Stops[route.Reached:]), early-route.Reached, early-route.Reached+1)

	var tail []string
	if route.hasFinalExtract() {
		rest, tail = rest[:len(rest)-1], rest[len(rest)-1:]
	}

	route.Stops = slices.Concat(done, shortestOrder(done, rest, tail, x, z), tail)
	route.Reached++

	return route
}

func shortestOrder(done, rest, tail []string, x, z float64) []string {
	best := slices.Clone(rest)
	bestLength := math.Inf(1)

	try := func(order []string) {
		if length := pathLength(slices.Concat(order, tail), x, z); length < bestLength && isValidRoute(slices.Concat(done, order, tail)) {
			best, bestLength = slices.Clone(order), length
		}
	}

	if len(rest) <= routeExhaustiveLimit {
		permute(slices.Clone(rest), 0, try)
		return best
	}

	// 2-opt: keep reversing segments while it shortens the path
	try(rest)
	for previous := math.Inf(1); bestLength < previous; {
		previous = bestLength
		for i := 0; i < len(rest); i++ {
			for j := i + 2; j <= len(rest); j++ {
				order := slices.Clone(best)
				slices.Reverse(order[i:j])
				try(order)
			}
		}
	}

	return best
}

func permute(stops []string, from int, visit func([]string)) {
	if from >= len(stops)-1 {
		visit(stops)
		return
	}

	for i := from; i < len(stops); i++ {
		stops[from], stops[i] = stops[i], stops[from]
		permute(stops, from+1, visit)
		stops[from], stops[i] = stops[i], stops[from]
	}
}

// no staying in place, and no leg walked twice in either direction
func isValidRoute(stops []string) bool {
	legs := map[[2]string]bool{}

	for i := 1; i < len(stops); i++ {
		leg := [2]string{min(stops[i-1], stops[i]), max(stops[i-1], stops[i])}
		if leg[0] == leg[1] || legs[leg] {
			return false
		}
		legs[leg] = true
	}

	return true
}

func pathLength(stops []string, x, z float64) (length float64) {
	for _, stop := range stops {
		stopX, stopZ, ok := parseStop(stop)
		if !ok {
			continue
		}
		length += math.Hypot(stopX-x, stopZ-z)
		x, z = stopX, stopZ
	}

	return length
}

func isWithinReach(stop string, x, z float64) bool {
	stopX, stopZ, ok := parseStop(stop)

	return ok && math.Hypot(x-stopX, z-stopZ) <= RouteStopRadius
}

// stops are marker keys, "type:x,z"
func parseStop(key string) (x, z float64, ok bool) {
	xText, zText, found := strings.Cut(key[strings.LastIndex(key, ":")+1:], ",")
	if !found {
		return 0, 0, false
	}

	x, errX := strconv.ParseFloat(xText, 64)
	z, errZ := strconv.ParseFloat(zText, 64)

	return x, z, errX == nil && errZ == nil
}

// the map is replaced rather than mutated, FetchConfig hands out the previous one
func (cfg *Config) SetRoute(mapName string, route Config_Route) {
	var routes map[string]Config_Route = maps.Clone(cfg.Routes)
	if routes == nil {
		routes = map[string]Config_Route{}
	}

	if len(route.Stops) == 0 && len(route.Strokes) == 0 {
		delete(routes, mapName)
	} else {
		routes[mapName] = route
	}

	cfg.Routes = routes
}
