package rules

import (
	"bytes"
	"errors"
	"fmt"
	"slices"
	"strings"

	"alerts/app/indicators"
	"alerts/utils/payload"
)

func Compile(record *Rule) (*Plan, error) {
	if len(record.Symbols) == 0 {
		return nil, errors.New("symbols must contain at least one instrument")
	}

	for index, symbol := range record.Symbols {
		if strings.TrimSpace(symbol) == "" || strings.ContainsAny(symbol, ",\r\n") {
			return nil, fmt.Errorf("symbols[%d] must be a nonempty instrument", index)
		}
	}

	root, parseError := payload.Decode[expression](bytes.NewReader(record.Condition))
	if parseError != nil {
		return nil, fmt.Errorf("condition: %w", parseError)
	}

	plan := &Plan{
		Rule:       record,
		Indicators: make(map[string]indicators.Definition),
		Fields:     make(map[string][]string),
	}

	if root.News != nil {
		if !emptyObject(root.News) || root.hasComparison() || root.Any != nil || root.All != nil {
			return nil, errors.New("use news with an empty object as the entire condition")
		}

		plan.News = true
		return plan, nil
	}

	test, compileError := plan.compile(root)
	if compileError != nil {
		return nil, fmt.Errorf("condition: %w", compileError)
	}

	plan.Test = test
	plan.Daily = len(plan.Fields) > 0
	intraday := false

	for _, indicator := range plan.Indicators {
		if indicator.Interval == indicators.Day {
			plan.Daily = true
		} else {
			intraday = true
		}
	}

	if plan.Daily && intraday {
		return nil, errors.New("separate intraday indicators from daily indicators and fields")
	}

	return plan, nil
}

func (plan *Plan) Streams() bool {
	return !plan.Daily && !plan.News
}

func IsEvaluation(symbol string) bool {
	return strings.HasPrefix(symbol, "EVAL:")
}

func (plan *Plan) CanBacktest() bool {
	return !plan.News && (plan.Daily || len(plan.Indicators) == 0) && !slices.ContainsFunc(plan.Symbols, IsEvaluation)
}
