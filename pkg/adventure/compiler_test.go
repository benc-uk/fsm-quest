package adventure

import (
	"slices"
	"testing"
)

func TestCompileGuardsAndAssignments(t *testing.T) {
	adventure, err := ParseTestYAML(t, `initial: cave
memory:
  strings:
    key: ""
    location: ground
  integers:
    count: {initial: 0, min: 0, max: 1}
states:
  cave:
    events:
      pick_up_key:
        text: Pick up the key
        target: cave
        guard:
          key: "== ''"
        set:
          key: "= rusty"
          location: "= carried"
          count: "+= 1"
      unlock:
        text: Unlock the door
        target: outside
        guard:
          key: "== rusty"
          location: "!= ground"
          count: ">= 1"
  outside:
    events: {}
`)
	if err != nil {
		t.Fatal(err)
	}

	machine, store, err := Compile(adventure)
	if err != nil {
		t.Fatal(err)
	}

	if slices.Contains(machine.Events(), "unlock") || machine.Execute("unlock") {
		t.Fatal("door should be locked before picking up the key")
	}
	if got := store.GetEventText(machine.Current(), "pick_up_key"); got != "Pick up the key" {
		t.Fatalf("event text = %q, want Pick up the key", got)
	}
	if !machine.Execute("pick_up_key") {
		t.Fatal("could not pick up the key")
	}
	if slices.Contains(machine.Events(), "pick_up_key") || machine.Execute("pick_up_key") {
		t.Fatal("the empty-string guard should stop matching after pickup")
	}
	if !slices.Contains(machine.Events(), "unlock") {
		t.Fatal("unlock not advertised after picking up the key")
	}
	if !machine.Execute("unlock") || machine.Current().Name != "outside" {
		t.Fatal("unlock should lead outside after picking up the key")
	}
}

func TestCompileAdventure4(t *testing.T) {
	def, err := ParseYAML("../../data/adventure-4.yaml")
	if err != nil {
		t.Fatal(err)
	}
	machine, store, err := Compile(def)
	if err != nil {
		t.Fatal(err)
	}
	start := BuildScreen(machine, store, "", "")
	if len(start.Choices) == 0 {
		t.Fatal("no choices at the start of the adventure")
	}
	if _, ok := ExecuteChoice(machine, store, start.Choices[0]); !ok || machine.Current().Name == def.Initial {
		t.Fatal("first advertised choice did not lead to another location")
	}
}

func TestCompileRejectsInvalidMemory(t *testing.T) {
	for name, memory := range map[string]string{
		"duplicate name":  "strings: {n: none}, integers: {n: {initial: 1, min: 0, max: 2}}",
		"reversed bounds": "integers: {n: {initial: 1, min: 2, max: 0}}",
		"below minimum":   "integers: {n: {initial: -2, min: -1, max: 0}}",
		"above maximum":   "integers: {n: {initial: 3, min: 0, max: 2}}",
	} {
		t.Run(name, func(t *testing.T) {
			def, err := ParseTestYAML(t, "initial: a\nstates: {a: {events: {}}}\nmemory: {"+memory+"}")
			if err != nil {
				t.Fatal(err)
			}
			if machine, store, err := Compile(def); err == nil || machine != nil || store != nil {
				t.Fatal("expected invalid memory to prevent compilation")
			}
		})
	}
}
