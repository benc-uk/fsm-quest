package fsm

// FSM is the finite state machine structure that maintains the current runtime state, memory, and state definitions.
type FSM struct {
	current   State
	memory    map[string]Value
	states    map[string]State
	automatic []Transition
}

type State struct {
	Name        string
	transitions map[string]Transition
}

type Transition struct {
	Target string
	Guard  map[string]Predicate
	NewGaurd
	Set map[string]Assignment
}

// Current returns the current state of the FSM.
func (f *FSM) Current() State {
	return f.current
}

// Events returns a list of available events for the current state.
func (f *FSM) Events() []string {
	events := []string{}

	for e, t := range f.current.transitions {
		if !f.enabled(t) {
			continue
		}

		events = append(events, e)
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

	if !f.enabled(trans) {
		return false
	}

	for key, a := range trans.Set {
		f.memory[key] = a.Apply(f.memory[key])
	}

	f.current = nextState

	// After executing the transition, check for any automatic transitions that are enabled and apply them
	for _, auto := range f.automatic {
		if f.enabled(auto) {
			// Apply the set of assignments regardless of whether the target state exists
			for key, a := range auto.Set {
				f.memory[key] = a.Apply(f.memory[key])
			}

			nextState, exists := f.states[auto.Target]
			if exists {
				f.current = nextState
			}
		}
	}

	return true
}

// IsTerminal returns true if the state has no outgoing transitions.
func (s State) IsTerminal() bool {
	return len(s.transitions) == 0
}

// Get retrieves the value of the specified memory key. Returns the value and true if it exists, false otherwise.
func (f *FSM) Get(key string) (Value, bool) {
	value, ok := f.memory[key]
	return value, ok
}

// ==== private helper functions ====

func (f *FSM) enabled(trans Transition) bool {
	for key, predicate := range trans.Guard {
		val, ok := f.memory[key]
		if !ok || !predicate.Evaluate(val) {
			return false
		}
	}

	return true
}

func (s *State) resolve(action string) (Transition, bool) {
	next, ok := s.transitions[action]
	return next, ok
}
