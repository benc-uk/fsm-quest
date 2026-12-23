package adventure

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func ParseTestYAML(t *testing.T, input string) (*AdventureDefinition, error) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "adventure.yaml")
	if err := os.WriteFile(path, []byte(input), 0600); err != nil {
		t.Fatal(err)
	}
	return ParseYAML(path)
}

func TestParseYAML(t *testing.T) {
	const input = `title: The Escape
initial: hall
memory:
  strings:
    locked: {initial: "false", values: ["true", "false"]}
    weather: {initial: clear, values: [clear, wet]}
    door: {initial: open, values: [open, closed]}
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
          locked: "== false"
          weather: "== clear"
        set:
          door: "= closed"
  outside:
    title: Freedom
    text: You escaped.
    events: {}
`
	def, err := ParseTestYAML(t, input)
	if err != nil {
		t.Fatal(err)
	}
	if def.Title != "The Escape" || def.Initial != "hall" {
		t.Fatalf("unexpected definition: %+v", def)
	}
	locked := def.Memory.Strings["locked"]
	if locked.Initial == nil || *locked.Initial != "false" || !slices.Equal(locked.Values, []string{"true", "false"}) {
		t.Errorf("unexpected locked declaration: %+v", locked)
	}
	hall := def.States["hall"]
	if hall.Title != "The Hall" || hall.Text != "The door is open.\nYou hear birdsong.\n" {
		t.Fatalf("unexpected hall narrative: %+v", hall)
	}
	leave := hall.Events["leave"]
	if leave.Text != "Step outside" || leave.Target != "outside" {
		t.Fatalf("unexpected leave event: %+v", leave)
	}
	if got := leave.Guard["locked"]; got != "== false" {
		t.Errorf("locked guard = %q, want == false", got)
	}
	if got := leave.Guard["weather"]; got != "== clear" {
		t.Errorf("weather guard = %q, want == clear", got)
	}
	if got := leave.Set["door"]; got != "= closed" {
		t.Errorf("door assignment = %q, want = closed", got)
	}
	if events := def.States["outside"].Events; events == nil || len(events) != 0 {
		t.Fatalf("expected an empty events map for outside, got %+v", def.States["outside"])
	}
}

func TestParseYAMLRejectsInvalidDocuments(t *testing.T) {
	for name, input := range map[string]string{
		"malformed YAML":         "initial: [",
		"null document":          "null",
		"unknown field":          "initial: a\nstates: {a: {}}\nextra: 1",
		"unknown event field":    "states: {a: {events: {leave: {destination: b}}}}",
		"unknown bound":          "memory: {integers: {count: {initial: 0, min: 0, max: 1, limit: 2}}}",
		"fractional value":       "memory: {integers: {count: {initial: 1.5, min: 0, max: 2}}}",
		"missing initial":        "memory: {integers: {count: {min: 0, max: 1}}}",
		"missing minimum":        "memory: {integers: {count: {initial: 0, max: 1}}}",
		"missing maximum":        "memory: {integers: {count: {initial: 0, min: -1}}}",
		"null bound":             "memory: {integers: {count: {initial: 0, min: null, max: 1}}}",
		"list assignment":        "states: {a: {events: {wait: {target: a, set: {mode: [auto, manual]}}}}}",
		"single-item guard list": "states: {a: {events: {wait: {target: a, guard: {mode: [auto]}}}}}",
		"multiple guard values":  "states: {a: {events: {wait: {target: a, guard: {mode: [auto, manual]}}}}}",
		"empty guard list":       "states: {a: {events: {wait: {target: a, guard: {mode: []}}}}}",
		"nested guard":           "states: {a: {events: {wait: {target: a, guard: {mode: {is: auto}}}}}}",
		"multiple documents":     "initial: a\nstates: {a: {}}\n---\ninitial: b",
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := ParseTestYAML(t, input); err == nil {
				t.Fatal("expected a parse error")
			}
		})
	}
}
