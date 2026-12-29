package adventure

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"fsm-quest/pkg/fsm"
)

const ONCE_PREFIX = "__once__"
const PROC_PREFIX = "__proc__"
const RETURN_PREFIX = "__return__"
const SHARED_PREFIX = "__shared__"
const LOCALS_PREFIX = "__locals__"

// Compile loads the parsed adventure definition into an FSM and a string store.
// This keeps the narrative text separate from the FSM transitions, allowing for easy retrieval of story content while maintaining the FSM logic.
func Compile(definition *AdventureDefinition) (*fsm.FSM, *StringStore, error) {
	stringStore := NewStringStore()

	fsmDef := fsm.Definition{
		Initial:    definition.Initial,
		States:     map[string]fsm.StateDefinition{},
		Memory:     map[string]fsm.Value{},
		Automatics: []fsm.TransitionDefinition{},
	}

	stringStore.set("title", definition.Title)

	// ===================================================
	// Pre-processing...
	// ===================================================

	err := preProcess(definition)
	if err != nil {
		return nil, nil, err
	}

	// ===================================================
	// Compiling...
	// ===================================================

	// Handle string memory values from the adventure definition
	for key, value := range definition.Memory.Strings {
		if strings.Contains(key, ".") {
			return nil, nil, fmt.Errorf("string memory key %q contains invalid character '.'", key)
		}

		if value.Initial == nil {
			return nil, nil, fmt.Errorf("string memory key %q has no initial value", key)
		}

		// $states is a special reserved value indicating all possible states in the FSM
		if slices.Contains(value.Values, "$states") {
			value.Values = slices.DeleteFunc(slices.Clone(value.Values), func(v string) bool { return v == "$states" })

			for _, stateName := range slices.Sorted(maps.Keys(definition.States)) {
				if !slices.Contains(value.Values, stateName) {
					value.Values = append(value.Values, stateName)
				}
			}
		}

		fsmDef.Memory[key] = fsm.Value{
			Kind:   fsm.StringKind,
			String: *value.Initial,
			Values: value.Values,
		}
	}

	// Handle integer memory values from the adventure definition
	for key, value := range definition.Memory.Integers {
		if strings.Contains(key, ".") {
			return nil, nil, fmt.Errorf("integer memory key %q contains invalid character '.'", key)
		}

		if _, exists := fsmDef.Memory[key]; exists {
			return nil, nil, fmt.Errorf("memory key %q declared as both string and integer", key)
		}

		fsmDef.Memory[key] = fsm.Value{
			Kind: fsm.IntKind,
			Int:  int(*value.Initial),
			Min:  int(*value.Min),
			Max:  int(*value.Max),
		}
	}

	// Handle label memory values from the adventure definition, these are narrative only
	// They are grouped as a map of maps
	for group, labels := range definition.Memory.Labels {
		if len(labels) == 0 {
			return nil, nil, fmt.Errorf("label group %q has no labels", group)
		}

		seen := make(map[string]bool)

		for key, label := range labels {
			if _, exists := fsmDef.Memory[key]; !exists {
				return nil, nil, fmt.Errorf("undefined memory key %q for label group %q", key, group)
			}

			if strings.TrimSpace(label) == "" {
				return nil, nil, fmt.Errorf("empty label for memory key %q in group %q", key, group)
			}

			if seen[label] {
				return nil, nil, fmt.Errorf("duplicate label %q in group %q", label, group)
			}

			seen[label] = true
		}

		stringStore.labels[group] = maps.Clone(labels)
	}

	// We hold all the available memory keys for easy reference, used only by interpolation functions
	stringStore.memoryKeys = slices.Collect(maps.Keys(fsmDef.Memory))

	// Inner closure to compile events for a given state
	compileEvents := func(stateName string, events map[string]eventDefinition) map[string]fsm.TransitionDefinition {
		transitions := make(map[string]fsm.TransitionDefinition)

		for eventName, eventDef := range events {
			stringStore.set(stateName+".events."+eventName, eventDef.Text)
			stringStore.set(stateName+".events."+eventName+".result", eventDef.Result)
			stringStore.set(stateName+".events."+eventName+".description", eventDef.Description)

			// Copy in the transition definition from the YAML source into the FSM transitions map
			transitions[eventName] = eventDef.TransitionDefinition
		}

		return transitions
	}

	// Populate the FSM states and transitions based on the adventure definition
	for stateName, state := range definition.States {
		// Extract narrative for the state
		stringStore.set(stateName+".title", state.Title)
		stringStore.set(stateName+".text", state.Text)

		trans := compileEvents(stateName, state.Events)

		fsmDef.States[stateName] = fsm.StateDefinition{
			Transitions: trans,
		}
	}

	// Shared events
	shared := compileEvents(SHARED_PREFIX, definition.Shared)
	fsmDef.Shared = shared

	// Automatic transitions
	for _, auto := range definition.Automatics {
		if auto.Result != "" {
			stringStore.set("__auto__."+fmt.Sprintf("%d", len(fsmDef.Automatics))+".result", auto.Result)
		}

		fsmDef.Automatics = append(fsmDef.Automatics, auto.TransitionDefinition)
	}

	machine, err := fsm.NewFSM(fsmDef)
	if err != nil {
		return nil, nil, err
	}

	return machine, stringStore, nil
}
