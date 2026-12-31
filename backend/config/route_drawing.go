package config

import (
	"cmp"
	"math"
	"slices"
)

// advanceDrawing walks the milestones of a drawing, its end counts once they are
// all done. Reached is one past the milestones when the drawing is over
func (route Config_Route) advanceDrawing(x, z float64) (next Config_Route, recalculated bool) {
	for route.Reached < len(route.Milestones) {
		if isNear(route.Milestones[route.Reached], x, z) {
			route.Reached++
			continue
		}

		early := slices.IndexFunc(route.Milestones[route.Reached+1:], func(milestone []float64) bool {
			return isNear(milestone, x, z)
		})
		if early < 0 {
			return route, recalculated
		}
		route = route.skipTo(route.Reached + 1 + early)
		recalculated = true
	}

	end := route.Strokes[len(route.Strokes)-1]
	if len(route.Milestones) > 0 && route.Reached == len(route.Milestones) && isNear(end[len(end)-2:], x, z) {
		route.Reached++
	}

	return route, recalculated
}

// what was skipped is picked up going back along the line, then the rest follows
func (route Config_Route) skipTo(early int) Config_Route {
	if len(route.PlannedMilestones) == 0 {
		route.PlannedMilestones = route.Milestones
	}

	rest := slices.Delete(slices.Clone(route.Milestones[route.Reached:]), early-route.Reached, early-route.Reached+1)
	slices.SortStableFunc(rest, func(a, b []float64) int {
		return cmp.Compare(route.distanceAlong(a), route.distanceAlong(b))
	})

	route.Milestones = slices.Concat(route.Milestones[:route.Reached], [][]float64{route.Milestones[early]}, rest)
	route.Reached++

	return route
}

func (route Config_Route) distanceAlong(point []float64) (along float64) {
	var line []float64
	for _, stroke := range route.Strokes {
		line = append(line, stroke...)
	}

	var walked float64
	offset := math.Inf(1)

	for i := 2; i+1 < len(line); i += 2 {
		dx, dz := line[i]-line[i-2], line[i+1]-line[i-1]
		length := math.Hypot(dx, dz)

		var ratio float64
		if length > 0 {
			ratio = max(0, min(1, ((point[0]-line[i-2])*dx+(point[1]-line[i-1])*dz)/(length*length)))
		}

		if distance := math.Hypot(point[0]-line[i-2]-ratio*dx, point[1]-line[i-1]-ratio*dz); distance < offset {
			offset, along = distance, walked+ratio*length
		}
		walked += length
	}

	return along
}

func isNear(point []float64, x, z float64) bool {
	return math.Hypot(x-point[0], z-point[1]) <= RouteStopRadius
}
