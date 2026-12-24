package main

import (
	"slices"

	"fsm-quest/pkg/adventure"
)

type journey struct {
	locations []string
	routes    [][2]int
	current   int
}

func newJourney(start string) journey {
	return journey{locations: []string{start}, routes: [][2]int{}}
}

func (j *journey) visit(name string) {
	to := slices.Index(j.locations, name)
	if to == j.current {
		return
	}
	if to == -1 {
		to = len(j.locations)
		j.locations = append(j.locations, name)
	}
	route := [2]int{j.current, to}
	if !slices.Contains(j.routes, route) {
		j.routes = append(j.routes, route)
	}
	j.current = to
}

// Routes use discovery-order indices so the browser never needs state IDs.
type playerMap struct {
	Titles  []string `json:"titles"`
	Routes  [][2]int `json:"routes"`
	Current int      `json:"current"`
}

func (j *journey) snapshot(def *adventure.AdventureDefinition) playerMap {
	titles := make([]string, len(j.locations))
	for i, name := range j.locations {
		titles[i] = def.States[name].Title
	}
	return playerMap{Titles: titles, Routes: slices.Clone(j.routes), Current: j.current}
}
