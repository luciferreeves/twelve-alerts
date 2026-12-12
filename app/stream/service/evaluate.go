package service

import (
	"alerts/app/alerts"
	"alerts/app/rules"
	"alerts/app/stream"
)

func advance(state *stream.State, tick stream.Tick, plans []*rules.Plan) ([]alerts.Alert, error) {
	if tick.Bucket().Before(state.Minute) {
		return nil, nil
	}

	current := rules.Values{
		rules.Price: tick.Price,
	}

	var records []alerts.Alert
	active := make(map[string]bool)

	for _, plan := range plans {
		if !plan.Streams() {
			continue
		}

		result := rules.Evaluate(plan.Test, state.Values, current, state.Active[plan.ID])
		if result.Active {
			active[plan.ID] = true
		}

		if !result.Fired {
			continue
		}

		record, createError := alerts.New(plan, tick.Symbol, tick.Timestamp, current)
		if createError != nil {
			return nil, createError
		}

		records = append(records, record)
	}

	state.Last = tick.Timestamp
	state.Minute = tick.Bucket()
	state.Values = current
	state.Active = active
	return records, nil
}
