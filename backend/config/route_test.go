package config

import (
	"slices"
	"testing"
)

const (
	a    = "lootSafe:0,0"
	b    = "lootSafe:100,0"
	c    = "lootSafe:200,0"
	d    = "lootSafe:300,0"
	exit = "extractPmc:-100,0"
)

func TestRouteAdvance(t *testing.T) {
	route := Config_Route{Stops: []string{a, b}}

	if got, _ := route.Advance(0, 21); got.Reached != 0 {
		t.Errorf("out of reach: reached %d, want 0", got.Reached)
	}
	if got, recalculated := route.Advance(0, 0); got.Reached != 1 || recalculated {
		t.Errorf("first stop: reached %d, recalculated %v", got.Reached, recalculated)
	}
}

func TestEarlyArrivalReordersTheRest(t *testing.T) {
	route := Config_Route{Stops: []string{a, d, b, c}}

	got, recalculated := route.Advance(300, 0)

	want := []string{d, c, b, a}
	if !recalculated || got.Reached != 1 || !slices.Equal(got.Stops, want) {
		t.Errorf("got %v reached %d", got.Stops, got.Reached)
	}
	if !slices.Equal(got.Planned, route.Stops) {
		t.Errorf("planned order lost: %v", got.Planned)
	}
}

func TestFinalExtractStaysLast(t *testing.T) {
	route := Config_Route{Stops: []string{a, b, c, exit}}

	if got, recalculated := route.Advance(-100, 0); recalculated || got.Reached != 0 {
		t.Errorf("passing the final extract changed the route: %v", got)
	}

	got, _ := route.Advance(200, 0)
	if want := []string{c, b, a, exit}; !slices.Equal(got.Stops, want) {
		t.Errorf("got %v, want %v", got.Stops, want)
	}
}

func TestRevisitIsOnlyDueInTurn(t *testing.T) {
	route := Config_Route{Stops: []string{a, b, c, a}, Reached: 1}

	got, recalculated := route.Advance(0, 0)
	if recalculated || got.Reached != 1 {
		t.Errorf("standing on an earlier stop changed the route: %v reached %d", got.Stops, got.Reached)
	}
}

func TestIsValidRoute(t *testing.T) {
	if !isValidRoute([]string{a, b, c, a}) {
		t.Error("returning to a stop should be allowed")
	}
	if isValidRoute([]string{a, b, a}) || isValidRoute([]string{a, a}) {
		t.Error("walking a leg back should be refused")
	}
}

func TestSetRouteKeepsPreviousMapUntouched(t *testing.T) {
	cfg := Config{}
	cfg.SetRoute("customs", Config_Route{Stops: []string{"custom:1,2"}})
	previous := cfg.Routes

	cfg.SetRoute("customs", Config_Route{})

	if len(cfg.Routes) != 0 || len(previous) != 1 {
		t.Errorf("got %v and %v", cfg.Routes, previous)
	}
}

func TestSetRouteKeepsDrawing(t *testing.T) {
	cfg := &Config{}
	cfg.SetRoute("customs", Config_Route{Strokes: [][]float64{{0, 0, 10, 10}}})

	if len(cfg.Routes["customs"].Strokes) != 1 {
		t.Errorf("got %v", cfg.Routes)
	}
}

func TestDrawingAdvance(t *testing.T) {
	first, second, third := []float64{100, 0}, []float64{200, 0}, []float64{300, 0}
	route := Config_Route{Strokes: [][]float64{{0, 0, 400, 0}}, Milestones: [][]float64{first, second, third}}

	got, recalculated := route.Advance(100, 5)
	if got.Reached != 1 || recalculated {
		t.Fatalf("first milestone: %+v", got)
	}

	got, recalculated = route.Advance(300, 0)
	want := [][]float64{third, first, second}
	if !recalculated || got.Reached != 1 || !slices.EqualFunc(got.Milestones, want, slices.Equal) {
		t.Fatalf("out of order: %+v", got)
	}
	if !slices.EqualFunc(got.PlannedMilestones, route.Milestones, slices.Equal) {
		t.Errorf("numbering lost: %v", got.PlannedMilestones)
	}

	if end, _ := route.Advance(400, 0); end.Reached != 0 {
		t.Errorf("the end counted before the milestones: %+v", end)
	}

	got.Reached = 3
	if got, _ = got.Advance(400, 0); got.Reached != 4 {
		t.Errorf("end of the drawing: %+v", got)
	}
}
