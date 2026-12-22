package fsm

import (
	"fmt"
	"maps"
)

// Definition represents the structure used to define an FSM, including its initial state and state definitions.
type Definition struct {
	Initial   string
	States    map[string]StateDefinition
	Memory    map[string]Value
	Automatic []Transition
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
			if err := def.validateTransition(trans, false); err != nil {
				return nil, fmt.Errorf("event %q in state %q: %w", event, name, err)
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

	autoMap := []Transition{}
	for i, auto := range def.Automatic {
		if err := def.validateTransition(auto, true); err != nil {
			return nil, fmt.Errorf("automatic transition %d: %w", i, err)
		}

		autoMap = append(autoMap, Transition{
			Target: auto.Target,
			Guard:  maps.Clone(auto.Guard),
			Set:    maps.Clone(auto.Set),
		})
	}

	return &FSM{
		current:   stateMap[def.Initial],
		states:    stateMap,
		memory:    memMap,
		automatic: autoMap,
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

func (d Definition) validateTransition(trans Transition, automatic bool) error {
	// Validate target
	if trans.Target == "" {
		if !automatic {
			return fmt.Errorf("transition requires a target")
		}

		if len(trans.Set) == 0 {
			return fmt.Errorf("automatic transition requires a target or assignments")
		}
	} else if _, exists := d.States[trans.Target]; !exists {
		return fmt.Errorf("undefined target state %q", trans.Target)
	}

	// Validate assignments
	for key, assignment := range trans.Set {
		value, exists := d.Memory[key]
		if !exists {
			return fmt.Errorf("sets undefined memory key %q", key)
		}

		if err := assignment.Validate(value.Kind); err != nil {
			return fmt.Errorf("assignment %q: %w", key, err)
		}
	}

	// Validate guards
	for key, predicate := range trans.Guard {
		value, exists := d.Memory[key]
		if !exists {
			return fmt.Errorf("undefined guard key %q", key)
		}

		if err := predicate.Validate(value.Kind); err != nil {
			return fmt.Errorf("guard %q: %w", key, err)
		}
	}

	return nil
}
