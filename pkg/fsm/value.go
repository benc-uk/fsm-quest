package fsm

import (
	"fmt"
	"slices"
)

// Holds a value in the FSM memory, which can be either a string with allowed values or an integer with a range.
type Value struct {
	Kind   ValueKind // The kind of value (StringKind or IntKind)
	String string    // If Kind is StringKind, this holds the current string value
	Values []string  // Allowed values if Kind is StringKind
	Int    int       // If Kind is IntKind, this holds the current integer value
	Min    int       // Minimum allowed value if Kind is IntKind
	Max    int       // Maximum allowed value if Kind is IntKind
}

type ValueKind int

const (
	StringKind ValueKind = iota
	IntKind
)

func (v Value) Validate() error {
	switch v.Kind {
	case StringKind:
		if len(v.Values) == 0 {
			return fmt.Errorf("no values provided for string kind")
		}

		if !slices.Contains(v.Values, v.String) {
			return fmt.Errorf("initial value %q not in allowed values %v", v.String, v.Values)
		}

		return nil

	case IntKind:
		if v.Min > v.Max {
			return fmt.Errorf("minimum %d exceeds maximum %d", v.Min, v.Max)
		}

		if v.Int < v.Min || v.Int > v.Max {
			return fmt.Errorf("initial value %d outside [%d, %d]", v.Int, v.Min, v.Max)
		}

		return nil

	default:
		return fmt.Errorf("unknown value kind %d", v.Kind)
	}
}
