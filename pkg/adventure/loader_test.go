package adventure

import (
	"slices"
	"testing"
)

func TestLoadAdventurePreservesStringAssignmentsAndGuards(t *testing.T) {
	adventure, err := ParseTestYAML(t, `initial: cave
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
          key: [brass, rusty]
          location: ["in hand"]
  outside:
    events: {}
`)
	if err != nil {
		t.Fatal(err)
	}

	machine, store, err := LoadAdventure(adventure)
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

func TestAdventure3CraftsChime(t *testing.T) {
	def, err := ParseYAML("../../data/adventure-3.yaml")
	if err != nil {
		t.Fatal(err)
	}
	for _, site := range []string{"tree_top", "cliff_top_ruins"} {
		t.Run(site, func(t *testing.T) {
			machine, _, err := LoadAdventure(def)
			if err != nil {
				t.Fatal(err)
			}
			walk := func(events ...string) {
				t.Helper()
				for _, event := range events {
					if !machine.Execute(event) {
						t.Fatalf("cannot execute %q at %q", event, machine.Current().Name)
					}
				}
			}

			walk("head_to_cliffs", "climb_cliffs", "examine_stone", "explore_cliff_top")
			if slices.Contains(machine.Events(), "make_silver_chime") {
				t.Fatal("crafting should not be offered without the cord")
			}
			walk("return_to_cliff_top", "return_to_cliff_base", "return_to_start", "enter_forest",
				"go_deeper", "climb_tree", "climb_higher", "take_cord")
			craft := func() {
				t.Helper()
				if !slices.Contains(machine.Events(), "make_silver_chime") {
					t.Fatal("crafting should be offered with both materials")
				}
				walk("make_silver_chime")
			}
			if site == "tree_top" {
				craft()
			}
			walk("descend_tree", "return_to_forest_edge", "return_to_start", "head_to_cliffs",
				"climb_cliffs", "explore_cliff_top")
			if site == "cliff_top_ruins" {
				craft()
			}
			walk("hang_silver_chime", "return_to_cliff_top")
			if slices.Contains(machine.Events(), "examine_stone") || machine.Execute("examine_stone") {
				t.Error("coins used in the chime should not be collectible again")
			}
			walk("explore_cliff_top", "take_hidden_stair")
			if machine.Current().Name != "deep_forest" {
				t.Fatalf("the stair from the ruins should lead to the deep forest, got %q", machine.Current().Name)
			}
			walk("climb_tree", "climb_higher")
			if slices.Contains(machine.Events(), "take_cord") || machine.Execute("take_cord") {
				t.Error("cord used in the chime should not be collectible again")
			}
		})
	}
}
