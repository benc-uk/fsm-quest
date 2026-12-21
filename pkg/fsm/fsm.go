package fsm

import (
	"fmt"
	"maps"
	"slices"
)

// ====== FSM Methods ======

// FSM is the finite state machine structure that maintains the current runtime state, memory, and state definitions.
type FSM struct {
	current State
	memory  map[string]string
	states  map[string]State
}

// Definition represents the structure used to define an FSM, including its initial state and state definitions.
type Definition struct {
	Initial string
	States  map[string]StateDefinition
	Memory  map[string]string
}

// StateDefinition represents the structure used to define a state, including its transitions.
type StateDefinition struct {
	Transitions map[string]Transition
}

// NewFSM creates a new FSM with the given initial state and state definitions.
func NewFSM(def Definition) (*FSM, error) {
	stateMap := make(map[string]State)
	for name, stateDefs := range def.States {
		// Validate that the state has a name and transitions map
		if name == "" {
			return nil, fmt.Errorf("state name cannot be empty")
		}
		if stateDefs.Transitions == nil {
			return nil, fmt.Errorf("transitions map cannot be nil")
		}

		transSet := make(map[string]Transition)

		for event, trans := range stateDefs.Transitions {
			// Deep clone the guard map to avoid shared references between transitions
			guard := make(map[string][]string)
			for k, v := range trans.Guard {
				// reject empty lists in the guard
				if len(v) == 0 {
					return nil, fmt.Errorf("state %s, event %s: guard %s cannot have an empty list", name, event, k)
				}

				guard[k] = slices.Clone(v)
			}

			transSet[event] = Transition{
				Target: trans.Target,
				Guard:  guard,
				Set:    maps.Clone(trans.Set),
			}
		}

		stateMap[name] = State{
			Name:        name,
			transitions: transSet,
		}

	}

	// Validate that the initial state exists in the state map
	if _, ok := stateMap[def.Initial]; !ok {
		return nil, fmt.Errorf("initial state not found in state definitions")
	}

	// Validate that all states referenced in transitions exist
	for name, state := range stateMap {
		for _, next := range state.transitions {
			if _, ok := stateMap[next.Target]; !ok {
				return nil, fmt.Errorf("state %s has transition to undefined state %s", name, next.Target)
			}
		}
	}

	mem := make(map[string]string)
	maps.Copy(mem, def.Memory)
	return &FSM{
		current: stateMap[def.Initial],
		states:  stateMap,
		memory:  mem,
	}, nil
}

// Current returns the current state of the FSM.
func (f *FSM) Current() State {
	return f.current
}

// Events returns a list of available events for the current state.
func (f *FSM) Events() []string {
	currentTrans := f.current.transitions

	events := make([]string, 0, len(currentTrans))
	for event := range currentTrans {
		if !currentTrans[event].enabled(f.memory) {
			continue
		}

		events = append(events, event)
	}

	return events
}

// Execute attempts to perform the given action on the FSM. Returns true if successful, false otherwise.
func (f *FSM) Execute(action string) bool {
	trans, ok := f.current.resolve(action)
	if !ok {
		return false
	}

	nextState, exists := f.states[trans.Target]
	if !exists {
		return false
	}

	if !trans.enabled(f.memory) {
		return false
	}

	for key, value := range trans.Set {
		f.memory[key] = value
	}

	f.current = nextState

	return true
}

// ====== State Methods ======

type State struct {
	Name        string
	transitions map[string]Transition
}

// resolve returns the next state for the given action and whether it exists.
func (s *State) resolve(action string) (Transition, bool) {
	next, ok := s.transitions[action]
	return next, ok
}

// IsTerminal returns true if the state has no outgoing transitions.
func (s State) IsTerminal() bool {
	return len(s.transitions) == 0
}

// ====== Transition Methods ======

type Transition struct {
	Target string
	Guard  map[string][]string
	Set    map[string]string
}

// enabled checks if the transition is allowed based on the current memory state.
// implements 'or' logic for guards: all conditions must be satisfied for the transition to be enabled.
func (t Transition) enabled(memory map[string]string) bool {
	for key, required := range t.Guard {
		val, ok := memory[key]
		if !ok {
			return false
		}

		if !slices.Contains(required, val) {
			return false
		}
	}

	return true
}
