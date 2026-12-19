package main

import (
	"slices"
	"testing"
)

func TestLoadAdventurePreservesStringAssignmentsAndGuards(t *testing.T) {
	adventure, err := parseTestYAML(t, `initial: cave
states:
  cave:
    events:
      pick_up_key:
        text: Pick up the key
        target: cave
        set:
          key: rusty
          location: in hand
      unlock:
        text: Unlock the door
        target: outside
        guard:
          key: rusty
          location: in hand
  outside:
    events: {}
`)
	if err != nil {
		t.Fatal(err)
	}
	machine, store, err := loadAdventure(adventure)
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
	if !slices.Contains(machine.Events(), "unlock") {
		t.Fatal("unlock not advertised after picking up the key")
	}
	if !machine.Execute("unlock") || machine.Current().Name != "outside" {
		t.Fatal("unlock should lead outside after picking up the key")
	}
}
