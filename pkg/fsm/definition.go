package fsm

import (
	"fmt"
	"maps"
	"reflect"
	"slices"

	"github.com/expr-lang/expr"
	"github.com/expr-lang/expr/vm"
)

// Definition represents the structure used to define an FSM, including its initial state and state definitions.
type Definition struct {
	Initial   string
	States    map[string]StateDefinition
	Memory    map[string]Value
	Automatic []TransitionDefinition
}

// StateDefinition represents the structure used to define a state, including its transitions.
type StateDefinition struct {
	Transitions map[string]TransitionDefinition
}

type TransitionDefinition struct {
	Target    string
	Set       map[string]string
	Let       map[string]string
	GuardExpr string
}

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

	for name, stateDefs := range def.States {
		if name == "" {
			return nil, fmt.Errorf("state name cannot be empty")
		}

		if stateDefs.Transitions == nil {
			return nil, fmt.Errorf("transitions map cannot be nil")
		}

		transSet := make(map[string]Transition)
		for event, transDef := range stateDefs.Transitions {
			if err := def.validateTransition(transDef, false); err != nil {
				return nil, fmt.Errorf("event %q in state %q: %w", event, name, err)
			}

			t, err := transDef.compile(memoryEnv, functionEnv)
			if err != nil {
				return nil, fmt.Errorf("event %q in state %q: failed to compile transition: %w", event, name, err)
			}

			transSet[event] = t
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
	for i, autoDef := range def.Automatic {
		if err := def.validateTransition(autoDef, true); err != nil {
			return nil, fmt.Errorf("automatic transition %d: %w", i, err)
		}

		t, err := autoDef.compile(memoryEnv, functionEnv)
		if err != nil {
			return nil, fmt.Errorf("automatic transition %d: failed to compile: %w", i, err)
		}

		autoMap = append(autoMap, t)
	}

	return &FSM{
		current:   stateMap[def.Initial],
		states:    stateMap,
		memory:    memMap,
		automatic: autoMap,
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

func (d Definition) validateTransition(trans TransitionDefinition, automatic bool) error {
	if automatic && len(trans.Let) != 0 {
		return fmt.Errorf("only ordinary events can declare locals")
	}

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

	return nil
}

func (t TransitionDefinition) compile(memoryEnv, functionEnv map[string]any) (Transition, error) {
	// Compile the guard expression if provided
	var guardExpr *vm.Program
	if t.GuardExpr != "" {
		var err error
		guardExpr, err = expr.Compile(t.GuardExpr, exprOptions(memoryEnv, expr.AsBool())...)

		if err != nil {
			return Transition{}, fmt.Errorf("failed to compile guard expression: %w", err)
		}
	}

	// Compile the let expressions for the transition
	letPgms := make(map[string]*vm.Program)

	// Only this transition's assignments can see its locals.
	localEnv := maps.Clone(functionEnv)
	for key, exprStr := range t.Let {
		// check for let key conflicts with memory environment or built-in functions
		if _, exists := functionEnv[key]; exists || slices.Contains(allowedBuiltins, key) {
			return Transition{}, fmt.Errorf("local variable %q conflicts with memory or function name", key)
		}

		prog, err := expr.Compile(exprStr, exprOptions(functionEnv, nil)...)
		if err != nil {
			return Transition{}, fmt.Errorf("failed to compile local %q: %w", key, err)
		}

		letPgms[key] = prog

		typ := prog.Node().Type()
		switch typ {
		case reflect.TypeFor[int](), reflect.TypeFor[string](), reflect.TypeFor[bool](), reflect.TypeFor[float64]():
			// Supply the type without running the expression or consuming a roll.
			localEnv[key] = reflect.Zero(typ).Interface()
		default:
			return Transition{}, fmt.Errorf("local %q must have a scalar type, got %v", key, typ)
		}
	}

	// Compile the set expressions for the transition
	setPgms := make(map[string]*vm.Program)
	for key, exprStr := range t.Set {
		val, ok := memoryEnv[key]
		if !ok {
			return Transition{}, fmt.Errorf("undefined memory key %q", key)
		}

		prog, err := expr.Compile(exprStr, exprOptions(localEnv, expr.AsKind(reflect.TypeOf(val).Kind()))...)

		if err != nil {
			return Transition{}, fmt.Errorf("failed to compile set expression for key %q: %w", key, err)
		}

		setPgms[key] = prog
	}

	return Transition{
		Target:    t.Target,
		Set:       setPgms,
		Let:       letPgms,
		GuardExpr: guardExpr,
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
