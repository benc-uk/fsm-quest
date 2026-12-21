package fsm

import "fmt"

type ValueKind int

const (
	StringKind ValueKind = iota
	IntKind
)

type Value struct {
	Kind   ValueKind
	String string
	Int    int
	Min    int
	Max    int
}

func (v Value) Validate() error {
	switch v.Kind {
	case StringKind:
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
