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
		Initial: definition.Initial,
		States:  map[string]fsm.StateDefinition{},
		Memory:  map[string]fsm.Value{},
	}

	store.set("title", definition.Title)

	// Handle memory values from the adventure definition
	for key, value := range definition.Memory.Strings {
		fsmDef.Memory[key] = fsm.Value{
			Kind:   fsm.StringKind,
			String: value,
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

	// Map memory labels from the adventure definition into the string store
	for label, key := range definition.Memory.Labels {
		if _, exists := fsmDef.Memory[key]; !exists {
			return nil, nil, fmt.Errorf("undefined memory key %q for label %q", key, label)
		}
		if label == "" {
			return nil, nil, fmt.Errorf("empty label for memory key %q", key)
		}

		store.memoryLabels[key] = label
	}

	// Populate the FSM states and transitions based on the adventure definition
	for name, state := range definition.States {
		fsmTransitions := map[string]fsm.Transition{}

		// Extract narrative for the state
		store.set(name+".title", state.Title)
		store.set(name+".text", state.Text)

		// Extract events for the pure FSM state
		for input, eventDef := range state.Events {
			store.set(name+".events."+input, eventDef.Text)
			store.set(name+".events."+input+".result", eventDef.Result)
			store.set(name+".events."+input+".description", eventDef.Description)

			guard := make(map[string]fsm.Predicate)
			assignments := make(map[string]fsm.Assignment)

			// Guards are predicate conditions that must be satisfied for the transition to be enabled.
			// Multiple predicates can be specified for different memory keys. All must be satisfied for the transition to be enabled.
			for key, expression := range eventDef.Guard {
				value, exists := fsmDef.Memory[key]
				if !exists {
					return nil, nil, fmt.Errorf(
						"undefined guard key %q in event %q of state %q",
						key, input, name,
					)
				}

				predicate, err := parsePredicate(expression, value.Kind)
				if err != nil {
					return nil, nil, fmt.Errorf(
						"state %s, event %s, guard %q: %w",
						name, input, key, err,
					)
				}

				guard[key] = predicate
			}

			// Parse assignments for the transition
			for key, assignmentDef := range eventDef.Set {
				value, exists := fsmDef.Memory[key]
				if !exists {
					return nil, nil, fmt.Errorf(
						"undefined assignment key %q in event %q of state %q",
						key, input, name,
					)
				}

				assignment, err := parseAssignment(assignmentDef, value.Kind)
				if err != nil {
					return nil, nil, fmt.Errorf(
						"state %s, event %s, assignment %q: %w",
						name, input, key, err,
					)
				}

				assignments[key] = assignment
			}

			fsmTransitions[input] = fsm.Transition{
				Target: eventDef.Target,
				Guard:  guard,
				Set:    assignments,
			}
		}

		fsmDef.States[name] = fsm.StateDefinition{
			Transitions: fsmTransitions,
		}
	}

	machine, err := fsm.NewFSM(fsmDef)
	if err != nil {
		return nil, nil, err
	}

	return machine, store, nil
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
