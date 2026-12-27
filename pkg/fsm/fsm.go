package fsm

import (
	"fmt"
	"log"
	"maps"
	"math/rand"
	"slices"

	"github.com/expr-lang/expr/vm"
)

// FSM is the finite state machine structure that maintains the current runtime state, memory, and state definitions.
type FSM struct {
	current    State
	memory     map[string]Value
	states     map[string]State
	automatics []Transition
	shared     map[string]Transition
}

type State struct {
	Name        string
	transitions map[string]Transition
}

type Transition struct {
	Target   string
	GuardPgm *vm.Program
	Set      map[string]*vm.Program
	Let      map[string]*vm.Program
}

// Current returns the current `State` of the FSM.
func (f *FSM) Current() State {
	return f.current
}

// Events returns the enabled local and shared events for the current state.
func (f *FSM) Events() (local, shared []string) {
	if f.current.IsTerminal() {
		return nil, nil
	}

	// Inner function to determine enabled events from a set of transitions
	enabledEvents := func(transitions map[string]Transition) []string {
		var events []string

		for event, t := range transitions {
			enabled, err := f.enabled(t)
			if err != nil {
				log.Printf("FSM: guard for event %q: %v", event, err)
				continue
			}

			if enabled {
				events = append(events, event)
			}
		}

		return events
	}

	return enabledEvents(f.current.transitions), enabledEvents(f.shared)
}

// Execute returns the event's locals on success. On failure it returns nil, false
// and leaves both the control state and memory unchanged.
func (f *FSM) Execute(action string) (map[string]any, bool) {
	trans, ok := f.resolve(action)
	if !ok {
		return nil, false
	}

	nextState, exists := f.states[trans.Target]
	if !exists {
		return nil, false
	}

	enabled, err := f.enabled(trans)
	if err != nil {
		log.Printf("FSM: guard for event %q in state %q: %v", action, f.current.Name, err)
		return nil, false
	}
	if !enabled {
		return nil, false
	}

	// Each non-empty assignment set writes to a new map, never the original.
	working := *f

	locals, ok := working.runLetPrograms(trans.Let)
	if !ok {
		return nil, false
	}

	if !working.runSetPrograms(trans.Set, locals) {
		return nil, false
	}

	working.current = nextState

	// After executing the transition, check for any automatic transitions that are enabled and apply them
	for i, auto := range working.automatics {
		enabled, err := working.enabled(auto)
		if err != nil {
			log.Printf("FSM: guard for automatic transition %d in state %q: %v", i, working.current.Name, err)
			return nil, false
		}
		if !enabled {
			continue
		}

		if !working.runSetPrograms(auto.Set, nil) {
			return nil, false
		}

		if target, exists := working.states[auto.Target]; exists {
			working.current = target
		}
	}

	// Commit the successful turn
	f.memory = working.memory
	f.current = working.current

	return locals, true
}

// IsTerminal returns true if the state has no outgoing transitions.
func (s State) IsTerminal() bool {
	return len(s.transitions) == 0
}

// Get retrieves the value of the specified memory key. Returns the value and true if it exists, false otherwise.
func (f *FSM) Get(key string) (Value, bool) {
	value, ok := f.memory[key]
	value.Values = slices.Clone(value.Values) // Clone the allowed values slice to avoid mutation of the original

	return value, ok
}

// Target returns the authored destination, without checking guards or automatic redirects.
func (s State) Target(event string) (string, bool) {
	trans, ok := s.transitions[event]
	return trans.Target, ok
}

// ==== private helper functions ====

func (f *FSM) enabled(trans Transition) (bool, error) {
	if trans.GuardPgm == nil {
		return true, nil
	}

	result, err := vm.Run(trans.GuardPgm, exprEnv(f.memory))
	if err != nil {
		return false, err
	}

	return result.(bool), nil
}

// resolve finds the transition corresponding to the given action in the state or shared transitions.
func (f *FSM) resolve(event string) (Transition, bool) {
	if f.current.IsTerminal() {
		return Transition{}, false
	}

	if t, ok := f.current.transitions[event]; ok {
		return t, true
	}

	// Shared events implicitly target the current state if no explicit target is set.
	t, ok := f.shared[event]
	if ok && t.Target == "" {
		t.Target = f.current.Name
	}

	return t, ok
}

// runSetPrograms evaluates and applies the expressions for the given programs.
func (f *FSM) runSetPrograms(programs map[string]*vm.Program, localEnv map[string]any) bool {
	if len(programs) == 0 {
		return true
	}
	env := exprEnvWithFunctions(f.memory)
	maps.Copy(env, localEnv)
	newMemory := maps.Clone(f.memory)

	for key, pgm := range programs {
		// Actual evaluation of the set expression for this key
		res, err := vm.Run(pgm, env)
		if err != nil {
			log.Printf("FSM: failed to evaluate set expression for key %q: %v", key, err)
			return false
		}

		existing := f.memory[key]

		switch existing.Kind {
		case StringKind:
			if v, ok := res.(string); ok {
				// Check against allowed values
				if !slices.Contains(existing.Values, v) {
					log.Printf("FSM: value %q not allowed for key %q", v, key)
					return false
				}

				existing.String = v
				newMemory[key] = existing
			} else {
				log.Printf("FSM: unexpected result type for key %q: %T", key, res)
				return false
			}
		case IntKind:
			if v, ok := res.(int); ok {
				existing.Int = max(existing.Min, min(existing.Max, v))
				newMemory[key] = existing
			} else {
				log.Printf("FSM: unexpected result type for key %q: %T", key, res)
				return false
			}
		default:
			log.Printf("FSM: unsupported memory kind for key %q: %v", key, existing.Kind)
			return false
		}
	}

	// Update the FSM memory with the new values after successful evaluation of ALL set expressions.
	f.memory = newMemory
	return true
}

// Locals share one pre-transition environment and cannot read one another.
func (f *FSM) runLetPrograms(programs map[string]*vm.Program) (map[string]any, bool) {
	locals := make(map[string]any)

	if len(programs) == 0 {
		return locals, true
	}
	env := exprEnvWithFunctions(f.memory)

	for key, pgm := range programs {
		res, err := vm.Run(pgm, env)
		if err != nil {
			log.Printf("FSM: failed to evaluate let expression for key %q: %v", key, err)
			return nil, false
		}

		locals[key] = res
	}

	return locals, true
}

// Runtime expr environment for guard expressions
func exprEnv(memory map[string]Value) map[string]any {
	env := make(map[string]any, len(memory))

	for key, value := range memory {
		switch value.Kind {
		case StringKind:
			env[key] = value.String
		case IntKind:
			env[key] = value.Int
		}
	}

	return env
}

// Runtime expr environment for set expressions
// Includes extra functions for random number generation (dice rolls, etc.)
func exprEnvWithFunctions(memory map[string]Value) map[string]any {
	env := exprEnv(memory)
	env["rand"] = func(low, high int) (int, error) {
		width := high - low + 1
		if high < low || width <= 0 {
			return 0, fmt.Errorf("rand: invalid or oversized interval [%d, %d]", low, high)
		}
		return rand.Intn(width) + low, nil
	}
	env["d4"] = func() int {
		return rand.Intn(4) + 1
	}
	env["d6"] = func() int {
		return rand.Intn(6) + 1
	}
	env["d8"] = func() int {
		return rand.Intn(8) + 1
	}
	env["d10"] = func() int {
		return rand.Intn(10) + 1
	}
	env["d12"] = func() int {
		return rand.Intn(12) + 1
	}
	env["d20"] = func() int {
		return rand.Intn(20) + 1
	}
	env["d100"] = func() int {
		return rand.Intn(100) + 1
	}

	return env
}
