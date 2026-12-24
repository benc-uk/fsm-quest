package main

import (
	"encoding/json"
	"net/http"
	"reflect"
	"testing"
)

func TestPlayerMapFollowsOnlySuccessfulTravel(t *testing.T) {
	const story = `
initial: a
memory:
  integers:
    flag: {initial: 0, min: 0, max: 1}
states:
  a:
    title: Hall
    text: Private narrative
    events:
      wait: {target: a}
      walk: {target: b}
      shortcut: {target: c, guard_expr: "flag == 1"}
  b:
    title: Yard
    events:
      back: {target: a}
      finish: {target: hidden, set: {flag: "1"}}
  hidden: {title: Unseen intermediate, events: {}}
  c: {title: Exit, events: {}}
automatic:
  - {guard_expr: "flag == 1", target: c}
`
	handler := testServer(t, story)
	player := startPlayer(t, handler)

	post := func(path, event string) {
		t.Helper()
		w := request(handler, player, http.MethodPost, path, event)
		if w.Code != http.StatusOK {
			t.Fatalf("POST %s (%s): %d %s", path, event, w.Code, w.Body)
		}
	}
	check := func(want playerMap) {
		t.Helper()
		w := request(handler, player, http.MethodGet, "/map", "")
		if w.Code != http.StatusOK || w.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("map response: %d %v", w.Code, w.Header())
		}
		var got playerMap
		dec := json.NewDecoder(w.Body)
		dec.DisallowUnknownFields()
		if err := dec.Decode(&got); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("map = %+v, want %+v", got, want)
		}
	}

	start := playerMap{Titles: []string{"Hall"}, Routes: [][2]int{}}
	check(start)
	post("/choose", "shortcut")
	post("/choose", "wait")
	check(start)
	post("/choose", "walk")
	check(playerMap{Titles: []string{"Hall", "Yard"}, Current: 1, Routes: [][2]int{{0, 1}}})
	post("/choose", "back")
	post("/choose", "walk")
	post("/choose", "finish")
	check(playerMap{
		Titles:  []string{"Hall", "Yard", "Exit"},
		Current: 2,
		Routes:  [][2]int{{0, 1}, {1, 0}, {1, 2}},
	})
	post("/restart", "")
	check(start)
}
