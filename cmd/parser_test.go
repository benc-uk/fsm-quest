package main

import (
	"os"
	"path/filepath"
	"testing"
)

func parseTestYAML(t *testing.T, input string) (*adventureDefinition, error) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "adventure.yaml")
	if err := os.WriteFile(path, []byte(input), 0600); err != nil {
		t.Fatal(err)
	}
	return parseYAML(path)
}

func TestParseYAML(t *testing.T) {
	const input = `title: The Escape
initial: hall
states:
  hall:
    title: The Hall
    text: |
      The door is open.
      You hear birdsong.
    events:
      leave:
        text: Step outside
        target: outside
        guard:
          locked: false
        set:
          door: closed
  outside:
    title: Freedom
    text: You escaped.
    events: {}
`
	def, err := parseTestYAML(t, input)
	if err != nil {
		t.Fatal(err)
	}
	if def.Title != "The Escape" || def.Initial != "hall" {
		t.Fatalf("unexpected definition: %+v", def)
	}
	hall := def.States["hall"]
	if hall.Title != "The Hall" || hall.Text != "The door is open.\nYou hear birdsong.\n" {
		t.Fatalf("unexpected hall narrative: %+v", hall)
	}
	leave := hall.Events["leave"]
	if leave.Text != "Step outside" || leave.Target != "outside" {
		t.Fatalf("unexpected leave event: %+v", leave)
	}
	if leave.Guard["locked"] != "false" || leave.Set["door"] != "closed" {
		t.Fatalf("unexpected string guard or assignment: %+v", leave)
	}
	if events := def.States["outside"].Events; events == nil || len(events) != 0 {
		t.Fatalf("expected an empty events map for outside, got %+v", def.States["outside"])
	}
}

func TestParseYAMLRejectsInvalidDocuments(t *testing.T) {
	for name, input := range map[string]string{
		"malformed YAML":      "initial: [",
		"null document":       "null",
		"unknown field":       "initial: a\nstates: {a: {}}\nextra: 1",
		"unknown event field": "states: {a: {events: {leave: {destination: b}}}}",
		"list assignment":     "states: {a: {events: {wait: {target: a, set: {mode: [auto, manual]}}}}}",
		"nested guard":        "states: {a: {events: {wait: {target: a, guard: {mode: {is: auto}}}}}}",
		"multiple documents":  "initial: a\nstates: {a: {}}\n---\ninitial: b",
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := parseTestYAML(t, input); err == nil {
				t.Fatal("expected a parse error")
			}
		})
	}
}
