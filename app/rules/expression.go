package rules

import (
	"errors"
	"fmt"
)

func (node expression) hasComparison() bool {
	return node.Left != nil || node.Operator != "" || node.Right != nil
}

func (plan *Plan) compile(node expression) (Condition, error) {
	if node.News != nil {
		return nil, errors.New("news must be the entire condition")
	}

	if node.All == nil && node.Any == nil {
		return plan.compare(node)
	}

	if node.hasComparison() || (node.All != nil && node.Any != nil) {
		return nil, errors.New("choose exactly one of all, any or a comparison")
	}

	children, name := node.All, "all"
	if node.Any != nil {
		children, name = node.Any, "any"
	}

	if len(children) == 0 {
		return nil, fmt.Errorf("%s must contain at least one condition", name)
	}

	conditions := make([]Condition, len(children))

	for index, child := range children {
		condition, compileError := plan.compile(child)
		if compileError != nil {
			return nil, fmt.Errorf("%s[%d]: %w", name, index, compileError)
		}

		conditions[index] = condition
	}

	if node.All != nil {
		return All(conditions), nil
	}

	return Any(conditions), nil
}

func (plan *Plan) compare(node expression) (Condition, error) {
	left, leftError := plan.operand(node.Left)
	if leftError != nil {
		return nil, fmt.Errorf("left: %w", leftError)
	}

	right, rightError := plan.operand(node.Right)
	if rightError != nil {
		return nil, fmt.Errorf("right: %w", rightError)
	}

	return Compare(left, node.Operator, right)
}
