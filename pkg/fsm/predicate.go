package fsm

import "fmt"

type Predicate struct {
	Operator Operator
	Operand  Value
}

type Operator int

const (
	Equal Operator = iota
	NotEqual
	GreaterThan
	LessThan
	GreaterOrEqual
	LessOrEqual
)

func (p Predicate) Evaluate(val Value) bool {
	if val.Kind != p.Operand.Kind {
		return false
	}

	if val.Kind == StringKind {
		switch p.Operator {
		case Equal:
			return val.String == p.Operand.String
		case NotEqual:
			return val.String != p.Operand.String
		default:
			return false
		}
	}

	if val.Kind == IntKind {
		switch p.Operator {
		case Equal:
			return val.Int == p.Operand.Int
		case NotEqual:
			return val.Int != p.Operand.Int
		case GreaterThan:
			return val.Int > p.Operand.Int
		case LessThan:
			return val.Int < p.Operand.Int
		case GreaterOrEqual:
			return val.Int >= p.Operand.Int
		case LessOrEqual:
			return val.Int <= p.Operand.Int
		default:
			return false
		}
	}

	return false
}

func (p Predicate) Validate(kind ValueKind) error {
	if p.Operand.Kind != kind {
		return fmt.Errorf("operand type mismatch")
	}

	switch p.Operator {
	case Equal, NotEqual:
		return nil
	case GreaterThan, LessThan, GreaterOrEqual, LessOrEqual:
		if kind != IntKind {
			return fmt.Errorf("comparison requires an integer")
		}

		return nil
	default:
		return fmt.Errorf("unknown operator %d", p.Operator)
	}
}
