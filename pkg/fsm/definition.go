package fsm

import (
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strings"

	"github.com/expr-lang/expr"
	"github.com/expr-lang/expr/vm"
)

// Definition represents the structure used to define an FSM, including its initial state and state definitions.
type Definition struct {
	Initial    string
	States     map[string]StateDefinition
	Memory     map[string]Value
	Automatics []TransitionDefinition
	Shared     map[string]TransitionDefinition
}

// StateDefinition represents the structure used to define a state, including its transitions.
type StateDefinition struct {
	Transitions map[string]TransitionDefinition
}

type TransitionDefinition struct {
	Target string
	Set    map[string]string
	Let    map[string]string
	Guard  string
}

type transitionKind int

const (
	localEvent transitionKind = iota
	sharedEvent
	automaticRule
)

// Which built-in functions are allowed in expr expressions
var allowedBuiltins = []string{
	"min", "max", "abs", "hasPrefix", "hasSuffix",
}

// NewFSM creates a new FSM with the given initial definition
func NewFSM(def Definition) (*FSM, error) {
	memMap, err := newMemory(def.Memory)
	if err != nil {
		return nil, err
	}

	memoryEnv := exprEnv(memMap)
	functionEnv := exprEnvWithFunctions(memMap)
	stateMap := make(map[string]State)

	compileTransition := func(td TransitionDefinition, kind transitionKind) (Transition, error) {
		if err := def.validateTransition(td, kind); err != nil {
			return Transition{}, err
		}

		return td.compile(memoryEnv, functionEnv)
	}

	for name, stateDef := range def.States {
		if name == "" {
			return nil, fmt.Errorf("state name cannot be empty")
		}

		if stateDef.Transitions == nil {
			return nil, fmt.Errorf("transitions map cannot be nil")
		}

		trans := make(map[string]Transition)
		for event, td := range stateDef.Transitions {
			// Check for any collisions with shared event names
			if _, exists := def.Shared[event]; exists {
				return nil, fmt.Errorf("event %q in state %q collides with shared event", event, name)
			}

			// Target defaults to the current state if not specified
			if td.Target == "" {
				td.Target = name
			}

			t, err := compileTransition(td, localEvent)
			if err != nil {
				return nil, fmt.Errorf("event %q in state %q: %w", event, name, err)
			}

			trans[event] = t
		}

		stateMap[name] = State{
			Name:        name,
			transitions: trans,
		}
	}

	if _, ok := stateMap[def.Initial]; !ok {
		return nil, fmt.Errorf("initial state not found in state definitions")
	}

	// Compile shared transitions
	shared := make(map[string]Transition)
	for name, transDef := range def.Shared {
		t, err := compileTransition(transDef, sharedEvent)
		if err != nil {
			return nil, fmt.Errorf("shared transition %q: %w", name, err)
		}
		shared[name] = t
	}

	// Compile automatic transitions
	autos := []Transition{}
	for i, autoDef := range def.Automatics {
		t, err := compileTransition(autoDef, automaticRule)
		if err != nil {
			return nil, fmt.Errorf("automatic transition %d: %w", i, err)
		}
		autos = append(autos, t)
	}

	return &FSM{
		current:    stateMap[def.Initial],
		states:     stateMap,
		memory:     memMap,
		automatics: autos,
		shared:     shared,
	}, nil
}

func newMemory(initialVals map[string]Value) (map[string]Value, error) {
	memory := make(map[string]Value, len(initialVals))

	// Initialize reserved map with allowed built-in functions
	reserved := exprEnvWithFunctions(nil)
	for _, fn := range allowedBuiltins {
		reserved[fn] = struct{}{}
	}

	for key, value := range initialVals {
		if err := value.Validate(); err != nil {
			return nil, fmt.Errorf("memory %q: %w", key, err)
		}

		// Check for clashes with any of our reserved function names, like rand() or d6()
		if _, exists := reserved[key]; exists {
			return nil, fmt.Errorf("memory key %q clashes with built-in function names", key)
		}

		value.Values = slices.Clone(value.Values) // Clone the allowed values slice to avoid mutation of the original
		memory[key] = value
	}

	return memory, nil
}

func (d Definition) validateTransition(trans TransitionDefinition, kind transitionKind) error {
	if kind == automaticRule && len(trans.Let) != 0 {
		return fmt.Errorf("automatic transitions cannot use let")
	}

	if trans.Target == "" {
		if kind == automaticRule && len(trans.Set) == 0 {
			return fmt.Errorf("automatic transition requires a target or assignments")
		}
	} else if _, exists := d.States[trans.Target]; !exists {
		if strings.HasPrefix(trans.Target, "$") {
			memKey := trans.Target[1:]
			if val, ok := d.Memory[memKey]; !ok || val.Kind != StringKind {
				return fmt.Errorf("undefined memory key %q for dynamic target", memKey)
			}
		} else {
			return fmt.Errorf("undefined target state %q", trans.Target)
		}
	}

	return nil
}

func (t TransitionDefinition) compile(memoryEnv, functionEnv map[string]any) (Transition, error) {
	// Compile the guard expression if provided
	var guardExpr *vm.Program
	if t.Guard != "" {
		var err error
		guardExpr, err = expr.Compile(t.Guard, exprOptions(memoryEnv, expr.AsBool())...)

		if err != nil {
			return Transition{}, fmt.Errorf("failed to compile guard expression: %w", err)
		}
	}

	// Compile the let expressions for the transition
	letPgms := make(map[string]*vm.Program)

	// Only this transition's assignments can see its let results.
	letResultEnv := maps.Clone(functionEnv)
	for key, exprStr := range t.Let {
		// check for let key conflicts with memory environment or built-in functions
		if _, exists := functionEnv[key]; exists || slices.Contains(allowedBuiltins, key) {
			return Transition{}, fmt.Errorf("let variable %q conflicts with memory or function name", key)
		}

		prog, err := expr.Compile(exprStr, exprOptions(functionEnv, nil)...)
		if err != nil {
			return Transition{}, fmt.Errorf("failed to compile let %q: %w", key, err)
		}

		letPgms[key] = prog

		typ := prog.Node().Type()
		switch typ {
		case reflect.TypeFor[int](), reflect.TypeFor[string](), reflect.TypeFor[bool](), reflect.TypeFor[float64]():
			// Supply the type without running the expression or consuming a roll.
			letResultEnv[key] = reflect.Zero(typ).Interface()
		default:
			return Transition{}, fmt.Errorf("let %q must have a scalar type, got %v", key, typ)
		}
	}

	// Compile the set expressions for the transition
	setPgms := make(map[string]*vm.Program)
	for key, exprStr := range t.Set {
		val, ok := memoryEnv[key]
		if !ok {
			return Transition{}, fmt.Errorf("undefined memory key %q", key)
		}

		prog, err := expr.Compile(exprStr, exprOptions(letResultEnv, expr.AsKind(reflect.TypeOf(val).Kind()))...)

		if err != nil {
			return Transition{}, fmt.Errorf("failed to compile set expression for key %q: %w", key, err)
		}

		setPgms[key] = prog
	}

	return Transition{
		Target:   t.Target,
		Set:      setPgms,
		Let:      letPgms,
		GuardPgm: guardExpr,
	}, nil
}

// Builds the expression options for compiling expressions with the given environment and result type.
func exprOptions(env map[string]any, result expr.Option) []expr.Option {
	opts := []expr.Option{
		expr.Env(env),
		expr.DisableAllBuiltins(),
	}

	if result != nil {
		opts = append(opts, result, expr.WarnOnAny())
	}

	// Only enable the builtins listed in allowedBuiltins
	for _, fn := range allowedBuiltins {
		opts = append(opts, expr.EnableBuiltin(fn))
	}

	return opts
}
