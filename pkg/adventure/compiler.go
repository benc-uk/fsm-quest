package adventure

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"fsm-quest/pkg/fsm"
)

// Compile loads the parsed adventure definition into an FSM and a string store.
// This keeps the narrative text separate from the FSM transitions, allowing for easy retrieval of story content while maintaining the FSM logic.
func Compile(definition *AdventureDefinition) (*fsm.FSM, *StringStore, error) {
	stringStore := NewStringStore()

	fsmDef := fsm.Definition{
		Initial:   definition.Initial,
		States:    map[string]fsm.StateDefinition{},
		Memory:    map[string]fsm.Value{},
		Automatic: []fsm.TransitionDefinition{},
	}

	stringStore.set("title", definition.Title)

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
			for stateName := range definition.States {
				if !slices.Contains(value.Values, stateName) {
					value.Values = append(value.Values, stateName)
				}
			}
			// Remove the $states placeholder after expanding it
			value.Values = slices.Delete(value.Values, slices.Index(value.Values, "$states"), 1)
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
	compileEvents := func(stateName string, events map[string]eventDefinition) (map[string]fsm.TransitionDefinition, error) {
		transitions := make(map[string]fsm.TransitionDefinition)

		for eventName, eventDef := range events {
			stringStore.set(stateName+".events."+eventName, eventDef.Text)
			stringStore.set(stateName+".events."+eventName+".result", eventDef.Result)
			stringStore.set(stateName+".events."+eventName+".description", eventDef.Description)

			if eventDef.Once {
				err := applyOnce(stateName, eventName, &eventDef.TransitionDefinition, fsmDef.Memory)
				if err != nil {
					return nil, fmt.Errorf("state %s, event %s: %w", stateName, eventName, err)
				}
			}

			// Copy in the transition definition from the YAML source into the FSM transitions map
			transitions[eventName] = eventDef.TransitionDefinition
		}

		return transitions, nil
	}

	// Populate the FSM states and transitions based on the adventure definition
	for stateName, state := range definition.States {
		if stateName == "__shared__" {
			return nil, nil, fmt.Errorf("state name cannot be __shared__")
		}

		// Extract narrative for the state
		stringStore.set(stateName+".title", state.Title)
		stringStore.set(stateName+".text", state.Text)

		trans, err := compileEvents(stateName, state.Events)
		if err != nil {
			return nil, nil, err
		}

		fsmDef.States[stateName] = fsm.StateDefinition{
			Transitions: trans,
		}
	}

	// Shared events
	shared, err := compileEvents("__shared__", definition.Shared)
	if err != nil {
		return nil, nil, err
	}

	fsmDef.Shared = shared

	// Automatic transitions
	for i, auto := range definition.Automatic {
		if auto.Target == "" && len(auto.Set) == 0 {
			return nil, nil, fmt.Errorf("automatic transition must have either a target or set")
		}

		if auto.Once {
			err := applyOnce("__auto__", fmt.Sprintf("%d", i), &auto.TransitionDefinition, fsmDef.Memory)
			if err != nil {
				return nil, nil, fmt.Errorf("automatic transition: %w", err)
			}
		}

		if auto.Result != "" {
			stringStore.set("__auto__."+fmt.Sprintf("%d", i)+".result", auto.Result)
		}

		fsmDef.Automatic = append(fsmDef.Automatic, auto.TransitionDefinition)
	}

	machine, err := fsm.NewFSM(fsmDef)
	if err != nil {
		return nil, nil, err
	}

	return machine, stringStore, nil
}

// Handle the "once" property for the event, using special hidden guard keys & memory
func applyOnce(stateName, eventName string, tran *fsm.TransitionDefinition, mem map[string]fsm.Value) error {
	// Mark the transition as one-time by adding a guard that checks if it has already occurred
	guardKey := "__once__" + stateName + "." + eventName

	// Build a guard expression for the "once" condition
	if tran.Guard == "" {
		tran.Guard = fmt.Sprintf("$env[%q] == 0", guardKey)
	} else {
		tran.Guard = "(" + tran.Guard + ") && " + fmt.Sprintf("$env[%q] == 0", guardKey)
	}

	// Need to copy the existing set map and add the guard key to it
	set := make(map[string]string, len(tran.Set)+1)
	maps.Copy(set, tran.Set)
	set[guardKey] = "1"
	tran.Set = set

	// Add the guard key to memory
	if _, exists := mem[guardKey]; !exists {
		mem[guardKey] = fsm.Value{
			Kind: fsm.IntKind,
			Int:  0,
			Min:  0,
			Max:  1,
		}
	} else {
		// just report clashes as an error
		return fmt.Errorf("memory key %q already exists", guardKey)
	}

	return nil
}
