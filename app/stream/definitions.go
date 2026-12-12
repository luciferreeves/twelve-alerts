package stream

import (
	"alerts/app/indicators"
	"alerts/app/rules"
	"time"
)

type Definitions map[string]indicators.Definition

type Intervals map[string]Definitions

func Group(plans []*rules.Plan) Intervals {
	groups := make(Intervals)

	for _, plan := range plans {
		groups.Add(plan)
	}

	return groups
}

func (groups Intervals) Add(plan *rules.Plan) {
	if !plan.Streams() {
		return
	}

	for key, definition := range plan.Indicators {
		if groups[definition.Interval] == nil {
			groups[definition.Interval] = make(Definitions)
		}

		groups[definition.Interval][key] = definition
	}
}

func (definitions Definitions) Duration() time.Duration {
	for _, definition := range definitions {
		return definition.Duration()
	}

	return 0
}

func (definitions Definitions) Lookback() int {
	length := 0
	for _, definition := range definitions {
		length = max(length, definition.Lookback())
	}

	return length
}
