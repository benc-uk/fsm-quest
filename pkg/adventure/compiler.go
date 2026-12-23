package adventure

import (
	"fmt"
	"strconv"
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
		Automatic: []fsm.Transition{},
	}

	store.set("title", definition.Title)

	// Handle memory values from the adventure definition
	for key, value := range definition.Memory.Strings {
		fsmDef.Memory[key] = fsm.Value{
			Kind:   fsm.StringKind,
			String: *value.Initial,
		}
	}

	for key, value := range definition.Memory.Integers {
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

	// Map memory labels used for display purposes into the string store
	for key, label := range definition.Memory.Labels {
		if _, exists := fsmDef.Memory[key]; !exists {
			return nil, nil, fmt.Errorf("undefined memory key %q for label %q", key, label)
		}

		if label == "" {
			return nil, nil, fmt.Errorf("empty label for memory key %q", key)
		}

		store.memoryLabels[key] = label
	}

	// Populate the FSM states and transitions based on the adventure definition
	for stateName, state := range definition.States {
		fsmTransitions := map[string]fsm.Transition{}

		// Extract narrative for the state
		store.set(stateName+".title", state.Title)
		store.set(stateName+".text", state.Text)

		// Extract events for the pure FSM state
		for eventName, eventDef := range state.Events {
			store.set(stateName+".events."+eventName, eventDef.Text)
			store.set(stateName+".events."+eventName+".result", eventDef.Result)
			store.set(stateName+".events."+eventName+".description", eventDef.Description)

			// Compile the transition for the FSM
			compiledTransition, err := compileTransition(eventDef.Target, eventDef.Guard, eventDef.Set, fsmDef.Memory)
			if err != nil {
				return nil, nil, fmt.Errorf("state %s, event %s: %w", stateName, eventName, err)
			}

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

		compiledTransition, err := compileTransition(auto.Target, auto.Guard, auto.Set, fsmDef.Memory)
		if err != nil {
			return nil, nil, fmt.Errorf("automatic transition: %w", err)
		}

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

func compileTransition(target string, guardInput map[string]string, set map[string]string, memory map[string]fsm.Value) (fsm.Transition, error) {
	guard := make(map[string]fsm.Predicate)
	assignments := make(map[string]fsm.Assignment)

	// Parse guards for the transition
	for key, expression := range guardInput {
		value, exists := memory[key]
		if !exists {
			return fsm.Transition{}, fmt.Errorf("undefined guard key %q", key)
		}

		predicate, err := parsePredicate(expression, value.Kind)
		if err != nil {
			return fsm.Transition{}, fmt.Errorf("guard %q: %w", key, err)
		}

		guard[key] = predicate
	}

	// Parse assignments for the transition
	for key, assignmentDef := range set {
		value, exists := memory[key]
		if !exists {
			return fsm.Transition{}, fmt.Errorf("undefined assignment key %q", key)
		}

		assignment, err := parseAssignment(assignmentDef, value.Kind)
		if err != nil {
			return fsm.Transition{}, fmt.Errorf("assignment %q: %w", key, err)
		}

		assignments[key] = assignment
	}

	return fsm.Transition{
		Target: target,
		Guard:  guard,
		Set:    assignments,
	}, nil
}

// parsePredicate parses a predicate string into an fsm.Predicate based on the expected value kind.
func parsePredicate(predicateString string, kind fsm.ValueKind) (fsm.Predicate, error) {
	// Split the predicate string into operator and operand
	parts := strings.Fields(predicateString)
	if len(parts) != 2 {
		return fsm.Predicate{}, fmt.Errorf("invalid predicate format")
	}

	operatorStr, operandStr := parts[0], parts[1]

	var operator fsm.Operator
	switch operatorStr {
	case "==":
		operator = fsm.Equal
	case "!=":
		operator = fsm.NotEqual
	case ">":
		operator = fsm.GreaterThan
	case "<":
		operator = fsm.LessThan
	case ">=":
		operator = fsm.GreaterOrEqual
	case "<=":
		operator = fsm.LessOrEqual
	default:
		return fsm.Predicate{}, fmt.Errorf("unknown operator %q", operatorStr)
	}

	operand, err := parseOperand(operandStr, kind)
	if err != nil {
		return fsm.Predicate{}, err
	}

	return fsm.Predicate{
		Operator: operator,
		Operand:  operand,
	}, nil
}

// parseAssignment parses an assignment string into an fsm.Assignment based on the expected value kind.
func parseAssignment(assignmentString string, kind fsm.ValueKind) (fsm.Assignment, error) {
	// Split the assignment string into operator and operand
	parts := strings.Fields(assignmentString)
	if len(parts) != 2 {
		return fsm.Assignment{}, fmt.Errorf("invalid assignment format")
	}

	operatorStr, operandStr := parts[0], parts[1]

	var operator fsm.Operation
	switch operatorStr {
	case "=":
		operator = fsm.Assign
	case "+=":
		operator = fsm.Add
	case "-=":
		operator = fsm.Subtract
	default:
		return fsm.Assignment{}, fmt.Errorf("unknown operator %q", operatorStr)
	}

	operand, err := parseOperand(operandStr, kind)
	if err != nil {
		return fsm.Assignment{}, err
	}

	return fsm.Assignment{
		Operation: operator,
		Operand:   operand,
	}, nil
}

func parseOperand(raw string, kind fsm.ValueKind) (fsm.Value, error) {
	switch kind {
	case fsm.StringKind:
		// Convert empty string representations to actual empty string
		if raw == "''" || raw == `""` {
			raw = ""
		}

		return fsm.Value{Kind: fsm.StringKind, String: raw}, nil

	case fsm.IntKind:
		intVal, err := strconv.Atoi(raw)
		if err != nil {
			return fsm.Value{}, fmt.Errorf("invalid integer operand %q", raw)
		}

		return fsm.Value{Kind: fsm.IntKind, Int: intVal}, nil

	default:
		return fsm.Value{}, fmt.Errorf("unsupported memory kind")
	}
}

// Handle the "once" property for the event, using special hidden guard keys & memory
func parseOnceGuardKey(stateName, eventName string, tran *fsm.Transition, mem map[string]fsm.Value) error {
	// Mark the transition as one-time by adding a guard that checks if it has already occurred
	guardKey := "__once__" + stateName + "." + eventName
	tran.Guard[guardKey] = fsm.Predicate{
		Operator: fsm.Equal,
		Operand:  fsm.Value{Kind: fsm.IntKind, Int: 0},
	}

	// Add an assignment to set the guard key after the transition occurs
	tran.Set[guardKey] = fsm.Assignment{
		Operation: fsm.Assign,
		Operand:   fsm.Value{Kind: fsm.IntKind, Int: 1},
	}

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
