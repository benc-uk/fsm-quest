package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeStory(t *testing.T, yaml string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "story.yaml")
	if err := os.WriteFile(path, []byte(yaml), 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestWorldGroupsByDirectionAndKeepsLocalActions(t *testing.T) {
	input := writeStory(t, `
initial: hall
memory:
  strings:
    weather: {initial: wet, values: [wet, dry]}
    key: {initial: missing, values: [missing, held]}
states:
  hall:
    events:
      walk: {text: Leave, target: yard}
      run: {text: Leave, target: yard, guard_expr: "weather == 'dry' or key == 'held'"}
      wait: {text: Wait, target: hall, guard_expr: "weather == 'wet'", let: {next: "'dry'"}, set: {weather: next}}
  yard:
    events:
      walk: {text: Go back, target: hall, guard_expr: "key == 'held'"}
      skip: {text: Skip back, target: hall, once: true}
  island: {events: {}}
`)
	w, err := loadWorld(input)
	if err != nil {
		t.Fatal(err)
	}
	if len(w.Scenes) != 3 || len(w.Routes) != 2 {
		t.Fatalf("got %d scenes and %d routes", len(w.Scenes), len(w.Routes))
	}
	hall, island, yard := w.Scenes[0], w.Scenes[1], w.Scenes[2]
	if !hall.Start || hall.Terminal || len(hall.Actions) != 1 {
		t.Fatalf("unexpected starting scene: %+v", hall)
	}
	if wait := hall.Actions[0]; wait.ID != "wait" || wait.GuardExpr != "weather == 'wet'" || wait.Let["next"] != "'dry'" || wait.Set["weather"] != "next" {
		t.Errorf("unexpected local action: %+v", wait)
	}
	if island.ID != "island" || !island.Terminal || yard.Terminal {
		t.Errorf("expected only the disconnected island to be terminal: %+v", w.Scenes)
	}
	out, back := w.Routes[0], w.Routes[1]
	if out.Source != "hall" || out.Target != "yard" || out.Conditional || len(out.Choices) != 2 {
		t.Fatalf("unexpected outbound route: %+v", out)
	}
	if out.Choices[0].ID != "run" || out.Choices[1].ID != "walk" || out.Choices[0].GuardExpr != "weather == 'dry' or key == 'held'" {
		t.Errorf("lost same-label choices or guard expression: %+v", out.Choices)
	}
	if back.Source != "yard" || back.Target != "hall" || !back.Conditional || len(back.Choices) != 2 ||
		!back.Choices[0].Once || back.Choices[1].Text != "Go back" {
		t.Errorf("unexpected guarded return route: %+v", back)
	}
}

func TestMapEmbedsNarrativeAsData(t *testing.T) {
	const text = `"</script><script>alert(1)</script>" & more`
	input := writeStory(t, `
title: '`+text+`'
initial: end
states:
  end:
    text: '`+text+`'
    events: {}
`)
	output := filepath.Join(t.TempDir(), "map.html")
	if err := writeMap(input, output); err != nil {
		t.Fatal(err)
	}
	page, err := os.ReadFile(output)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(page), "<script>alert(1)</script>") {
		t.Fatal("story text was emitted as markup")
	}
	_, tail, ok := strings.Cut(string(page), `<script id="world" type="application/json">`)
	if !ok {
		t.Fatal("missing graph data")
	}
	data, _, _ := strings.Cut(tail, "</script>")
	var w world
	if err := json.Unmarshal([]byte(data), &w); err != nil {
		t.Fatal(err)
	}
	if w.Title != text || len(w.Scenes) != 1 || w.Scenes[0].Text != text || !w.Scenes[0].Start || !w.Scenes[0].Terminal {
		t.Fatalf("unexpected embedded world: %+v", w)
	}
}

func TestMapPreservesFilesOnInvalidInput(t *testing.T) {
	const story = "initial: end\nstates: {end: {events: {}}}"
	existing := writeStory(t, story)
	invalid := writeStory(t, `
initial: hall
memory:
  strings:
    key: {initial: missing, values: [missing, held]}
states:
  hall:
    events:
      enter: {target: missing, guard_expr: "key == 'held'"}
`)
	for _, input := range []string{invalid, existing} {
		if err := writeMap(input, existing); err == nil {
			t.Fatalf("expected failure for input %q", input)
		}
		got, err := os.ReadFile(existing)
		if err != nil || string(got) != story {
			t.Fatalf("original file not preserved: %q, %v", got, err)
		}
	}
}
