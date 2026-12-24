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
	store := NewStringStore()
	fsmDef := fsm.Definition{
		Initial:   definition.Initial,
		States:    map[string]fsm.StateDefinition{},
		Memory:    map[string]fsm.Value{},
		Automatic: []fsm.TransitionDefinition{},
	}

	store.set("title", definition.Title)

	// Handle string memory values from the adventure definition
	for key, value := range definition.Memory.Strings {
		if strings.Contains(key, ".") {
			return nil, nil, fmt.Errorf("string memory key %q contains invalid character '.'", key)
		}

		if value.Initial == nil {
			return nil, nil, fmt.Errorf("string memory key %q has no initial value", key)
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
		store.memoryLabels[group] = maps.Clone(labels)
	}

	store.memoryKeys = slices.Collect(maps.Keys(fsmDef.Memory))

	// Populate the FSM states and transitions based on the adventure definition
	for stateName, state := range definition.States {
		fsmTransitions := map[string]fsm.TransitionDefinition{}

		// Extract narrative for the state
		store.set(stateName+".title", state.Title)
		store.set(stateName+".text", state.Text)

		// Extract events for the pure FSM state
		for eventName, eventDef := range state.Events {
			store.set(stateName+".events."+eventName, eventDef.Text)
			store.set(stateName+".events."+eventName+".result", eventDef.Result)
			store.set(stateName+".events."+eventName+".description", eventDef.Description)

			// Compile the transition for the FSM
			compiledTransition := makeTransition(eventDef.Target, eventDef.GuardExpr, eventDef.Set, eventDef.Let)

			if eventDef.Once {
				err := parseOnceGuardKey(stateName, eventName, &compiledTransition, fsmDef.Memory)
				if err != nil {
					return nil, nil, fmt.Errorf("state %s, event %s: %w", stateName, eventName, err)
				}
			}

			fsmTransitions[eventName] = compiledTransition
		}

		fsmDef.States[stateName] = fsm.StateDefinition{
			Transitions: fsmTransitions,
		}
	}

	// Automatic transitions
	for i, auto := range definition.Automatic {
		if auto.Target == "" && len(auto.Set) == 0 {
			return nil, nil, fmt.Errorf("automatic transition must have either a target or set")
		}

		compiledTransition := makeTransition(auto.Target, auto.GuardExpr, auto.Set, nil)

		if auto.Once {
			err := parseOnceGuardKey("__auto__", fmt.Sprintf("%d", i), &compiledTransition, fsmDef.Memory)
			if err != nil {
				return nil, nil, fmt.Errorf("automatic transition: %w", err)
			}
		}

		fsmDef.Automatic = append(fsmDef.Automatic, compiledTransition)
	}

	machine, err := fsm.NewFSM(fsmDef)
	if err != nil {
		return nil, nil, err
	}

	return machine, store, nil
}

func makeTransition(target string, guardInput string, setInput map[string]string, letInput map[string]string) fsm.TransitionDefinition {
	setMap := make(map[string]string)
	maps.Copy(setMap, setInput)

	return fsm.TransitionDefinition{
		Target:    target,
		GuardExpr: guardInput,
		Set:       setMap,
		Let:       letInput,
	}
}

// Handle the "once" property for the event, using special hidden guard keys & memory
func parseOnceGuardKey(stateName, eventName string, tran *fsm.TransitionDefinition, mem map[string]fsm.Value) error {
	// Mark the transition as one-time by adding a guard that checks if it has already occurred
	guardKey := "__once__" + stateName + "." + eventName

	// Build a guard expression for the "once" condition
	if tran.GuardExpr == "" {
		tran.GuardExpr = fmt.Sprintf("$env[%q] == 0", guardKey)
	} else {
		tran.GuardExpr = "(" + tran.GuardExpr + ") && " + fmt.Sprintf("$env[%q] == 0", guardKey)
	}

	tran.Set[guardKey] = "1"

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
