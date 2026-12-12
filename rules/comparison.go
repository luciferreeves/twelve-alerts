package rules

import (
	"fmt"

	"alerts/utils/numbers"
)

type Operand struct {
	key      string
	constant float64
}

func Constant(value float64) Operand {
	return Operand{
		constant: value,
	}
}

func Reference(key string) Operand {
	return Operand{
		key: key,
	}
}

func (operand Operand) resolve(values Values) (float64, bool) {
	if operand.key == "" {
		return operand.constant, true
	}

	value, found := values[operand.key]
	return value, found
}

type relation func(left, right float64) bool

type comparison struct {
	left     Operand
	right    Operand
	current  relation
	previous relation
}

func Compare(left Operand, operator string, right Operand) (Condition, error) {
	test := comparison{
		left:  left,
		right: right,
	}

	switch operator {
	case GreaterThan:
		test.current = numbers.GreaterThan
	case GreaterThanOrEqual:
		test.current = numbers.GreaterThanOrEqual
	case LessThan:
		test.current = numbers.LessThan
	case LessThanOrEqual:
		test.current = numbers.LessThanOrEqual
	case CrossesAbove:
		test.previous = numbers.LessThanOrEqual
		test.current = numbers.GreaterThan
	case CrossesBelow:
		test.previous = numbers.GreaterThanOrEqual
		test.current = numbers.LessThan
	default:
		return nil, fmt.Errorf(UnknownOperator, operator)
	}

	return test, nil
}

func (test comparison) Matches(previous, current Values) bool {
	if !test.check(current, test.current) {
		return false
	}

	if test.previous == nil {
		return true
	}

	return previous != nil && test.check(previous, test.previous)
}

func (test comparison) check(values Values, compare relation) bool {
	left, hasLeft := test.left.resolve(values)
	right, hasRight := test.right.resolve(values)

	return hasLeft && hasRight && compare(left, right)
}
