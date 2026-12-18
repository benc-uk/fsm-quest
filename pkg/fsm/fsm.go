package fsm

import (
	"fmt"
	"maps"
)

// ====== FSM Methods ======

type FSM struct {
	current State
	states  map[string]State
}

// NewFSM creates a new FSM with the given initial state and state definitions.
func NewFSM(initial string, states map[string]map[string]string) (*FSM, error) {
	stateMap := make(map[string]State)
	for name, transitions := range states {
		// Validate that the state has a name and transitions map
		if name == "" {
			return nil, fmt.Errorf("state name cannot be empty")
		}
		if transitions == nil {
			return nil, fmt.Errorf("transitions map cannot be nil")
		}

		stateMap[name] = State{
			Name:        name,
			transitions: maps.Clone(transitions),
		}
	}

	// Validate that the initial state exists in the state map
	if _, ok := stateMap[initial]; !ok {
		return nil, fmt.Errorf("initial state not found in state definitions")
	}

	// Validate that all states referenced in transitions exist
	for name, state := range stateMap {
		for _, next := range state.transitions {
			if _, ok := stateMap[next]; !ok {
				return nil, fmt.Errorf("state %s has transition to undefined state %s", name, next)
			}
		}
	}

	return &FSM{
		current: stateMap[initial],
		states:  stateMap,
	}, nil
}

// Current returns the current state of the FSM.
func (f *FSM) Current() State {
	return f.current
}

// Events returns a list of available events for the current state.
func (f *FSM) Events() []string {
	events := make([]string, 0, len(f.current.transitions))
	for event := range f.current.transitions {
		events = append(events, event)
	}

	return events
}

// Execute attempts to perform the given action on the FSM. Returns true if successful, false otherwise.
func (f *FSM) Execute(action string) bool {
	nextStateName, ok := f.current.resolve(action)
	if !ok {
		return false
	}
	nextState, exists := f.states[nextStateName]
	if !exists {
		return false
	}
	f.current = nextState
	return true
}

// ====== State Methods ======

type State struct {
	Name        string
	transitions map[string]string
}

// resolve returns the next state for the given action and whether it exists.
func (s *State) resolve(action string) (string, bool) {
	next, ok := s.transitions[action]
	return next, ok
}

// IsTerminal returns true if the state has no outgoing transitions.
func (s State) IsTerminal() bool {
	return len(s.transitions) == 0
}
