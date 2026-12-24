package main

import (
	"maps"
	"slices"

	"fsm-quest/pkg/adventure"
)

type world struct {
	Title  string
	Scenes []scene
	Routes []route
}

type scene struct {
	ID       string
	Title    string
	Text     string
	Start    bool
	Terminal bool
	Actions  []choice
}

type route struct {
	Source      string
	Target      string
	Choices     []choice
	Conditional bool
}

type choice struct {
	ID          string
	Text        string
	Description string
	Result      string
	GuardExpr   string
	Once        bool
	Let         map[string]string
	Set         map[string]string
}

func loadWorld(filename string) (world, error) {
	def, err := adventure.ParseYAML(filename)
	if err != nil {
		return world{}, err
	}
	// Validate with the compiler, but map all authored events, not just enabled ones.
	if _, _, err := adventure.Compile(def); err != nil {
		return world{}, err
	}

	w := world{Title: def.Title, Routes: []route{}}
	for _, id := range slices.Sorted(maps.Keys(def.States)) {
		state := def.States[id]
		s := scene{
			ID:       id,
			Title:    state.Title,
			Text:     state.Text,
			Start:    id == def.Initial,
			Terminal: len(state.Events) == 0,
			Actions:  []choice{},
		}
		paths := make(map[string][]choice)
		for _, eventID := range slices.Sorted(maps.Keys(state.Events)) {
			event := state.Events[eventID]
			c := choice{
				ID:          eventID,
				Text:        event.Text,
				Description: event.Description,
				Result:      event.Result,
				GuardExpr:   event.GuardExpr,
				Once:        event.Once,
				Let:         event.Let,
				Set:         event.Set,
			}
			if event.Target == id {
				s.Actions = append(s.Actions, c)
			} else {
				paths[event.Target] = append(paths[event.Target], c)
			}
		}
		w.Scenes = append(w.Scenes, s)
		for _, target := range slices.Sorted(maps.Keys(paths)) {
			choices := paths[target]
			w.Routes = append(w.Routes, route{
				Source:      id,
				Target:      target,
				Choices:     choices,
				Conditional: !slices.ContainsFunc(choices, func(c choice) bool { return c.GuardExpr == "" && !c.Once }),
			})
		}
	}
	return w, nil
}
