package rules

import (
	"fmt"
	"maps"
	"slices"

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

type operator struct {
	current  relation
	previous relation
}

var operators = map[string]operator{
	GreaterThan:        {current: numbers.GreaterThan},
	LessThan:           {current: numbers.LessThan},
	GreaterThanOrEqual: {current: numbers.GreaterThanOrEqual},
	LessThanOrEqual:    {current: numbers.LessThanOrEqual},
	CrossesAbove:       {current: numbers.GreaterThan, previous: numbers.LessThanOrEqual},
	CrossesBelow:       {current: numbers.LessThan, previous: numbers.GreaterThanOrEqual},
}

func OperatorNames() []string {
	return slices.Sorted(maps.Keys(operators))
}

func Compare(left Operand, name string, right Operand) (Condition, error) {
	operation, known := operators[name]
	if !known {
		return nil, fmt.Errorf(UnknownOperator, name)
	}

	return comparison{
		left:     left,
		right:    right,
		current:  operation.current,
		previous: operation.previous,
	}, nil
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
