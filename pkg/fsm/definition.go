package fsm

import (
	"fmt"
	"maps"
)

// Definition represents the structure used to define an FSM, including its initial state and state definitions.
type Definition struct {
	Initial string
	States  map[string]StateDefinition
	Memory  map[string]Value
}

// StateDefinition represents the structure used to define a state, including its transitions.
type StateDefinition struct {
	Transitions map[string]Transition
}

// NewFSM creates a new FSM with the given initial definition
func NewFSM(def Definition) (*FSM, error) {
	memMap, err := newMemory(def.Memory)
	if err != nil {
		return nil, err
	}

	stateMap := make(map[string]State)
	for name, stateDefs := range def.States {
		if name == "" {
			return nil, fmt.Errorf("state name cannot be empty")
		}
		if stateDefs.Transitions == nil {
			return nil, fmt.Errorf("transitions map cannot be nil")
		}

		transSet := make(map[string]Transition)
		for event, trans := range stateDefs.Transitions {
			if err := validateTransition(name, event, trans, memMap); err != nil {
				return nil, err
			}

			transSet[event] = Transition{
				Target: trans.Target,
				Guard:  maps.Clone(trans.Guard),
				Set:    maps.Clone(trans.Set),
			}
		}

		stateMap[name] = State{
			Name:        name,
			transitions: transSet,
		}
	}

	if _, ok := stateMap[def.Initial]; !ok {
		return nil, fmt.Errorf("initial state not found in state definitions")
	}

	for name, state := range stateMap {
		for _, next := range state.transitions {
			if _, ok := stateMap[next.Target]; !ok {
				return nil, fmt.Errorf("state %s has transition to undefined state %s", name, next.Target)
			}
		}
	}

	return &FSM{
		current: stateMap[def.Initial],
		states:  stateMap,
		memory:  memMap,
	}, nil
}

func newMemory(initial map[string]Value) (map[string]Value, error) {
	memory := make(map[string]Value, len(initial))
	for key, value := range initial {
		if err := value.Validate(); err != nil {
			return nil, fmt.Errorf("memory %q: %w", key, err)
		}

		memory[key] = value
	}

	return memory, nil
}

func validateTransition(state, event string, trans Transition, memory map[string]Value) error {
	for key := range trans.Set {
		value, exists := memory[key]
		if !exists {
			return fmt.Errorf("event %q in state %q sets undefined memory key %q", event, state, key)
		}

		if err := trans.Set[key].Validate(value.Kind); err != nil {
			return fmt.Errorf("event %q in state %q, assignment %q: %w", event, state, key, err)
		}
	}

	for key, predicate := range trans.Guard {
		value, exists := memory[key]
		if !exists {
			return fmt.Errorf("state %s, event %s: undefined guard key %q", state, event, key)
		}

		if err := predicate.Validate(value.Kind); err != nil {
			return fmt.Errorf("state %s, event %s, guard %q: %w", state, event, key, err)
		}
	}

	return nil
}
