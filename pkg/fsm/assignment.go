package fsm

import "fmt"

type Assignment struct {
	Operation Operation
	Operand   Value
}

type Operation int

const (
	Assign Operation = iota
	Add
	Subtract
)

// Validate checks if the assignment operation is valid for the given value kind. Returns an error if invalid.
func (a Assignment) Validate(kind ValueKind) error {
	switch a.Operation {
	case Assign:
		if a.Operand.Kind != kind {
			return fmt.Errorf("assignment operation requires matching kinds: current %v, operand %v", kind, a.Operand.Kind)
		}

		return nil

	case Add, Subtract:
		if kind != IntKind || a.Operand.Kind != IntKind {
			return fmt.Errorf("operation %v requires integer operands", a.Operation)
		}

		return nil
	default:
		return fmt.Errorf("unknown operation %v", a.Operation)
	}
}

// Apply executes the assignment operation on the given current value and returns the resulting value.
func (a Assignment) Apply(current Value) Value {
	newValue := a.Operand.Int

	switch a.Operation {
	case Assign:
		// Assignment is only operation for strings, so we can return the string value directly
		if a.Operand.Kind == StringKind {
			return Value{Kind: StringKind, String: a.Operand.String}
		}

		if a.Operand.Kind != IntKind {
			return current
		}
	case Add:
		newValue = current.Int + a.Operand.Int

		// check overflow for addition
		if newValue < current.Min {
			newValue = current.Min
		}
	case Subtract:
		newValue = current.Int - a.Operand.Int

		// check underflow for subtraction
		if newValue < current.Min {
			newValue = current.Min
		}
	default:
		return current
	}

	current.Int = max(current.Min, min(current.Max, newValue))
	return current
}
