package main

import "fsm-quest/pkg/fsm"

// loadAdventure loads the parsed adventure definition into an FSM and a string store.
// This keeps the narrative text separate from the FSM transitions, allowing for easy retrieval of story content while maintaining the FSM logic.
func loadAdventure(adventure *adventureDefinition) (*fsm.FSM, *stringStore, error) {
	store := NewStringStore()
	fsmStates := map[string]map[string]string{}

	store.Set("title", adventure.Title)
	for name, state := range adventure.States {
		fsmTransitions := map[string]string{}

		// Extract narrative for the state
		store.Set(name+".title", state.Title)
		store.Set(name+".text", state.Text)

		// Extract events for the pure FSM state
		for input, eventDef := range state.Events {
			store.Set(name+".events."+input, eventDef.Text)
			fsmTransitions[input] = eventDef.Target
		}

		fsmStates[name] = fsmTransitions
	}

	machine, err := fsm.NewFSM(adventure.Initial, fsmStates)
	if err != nil {
		return nil, nil, err
	}

	return machine, store, nil
}
