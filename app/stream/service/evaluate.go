package service

import (
	"alerts/app/alerts"
	"alerts/app/rules"
	"alerts/app/stream"
	"alerts/app/stream/repository"
)

func advance(batch *repository.Batch, state *stream.State, tick stream.Tick, plans []*rules.Plan, groups stream.Intervals) ([]alerts.Alert, error) {
	if tick.Bucket().Before(state.Minute) {
		return nil, correct(batch, state, tick, groups)
	}

	current, updateError := updateCandles(batch, state, tick, groups)
	if updateError != nil {
		return nil, updateError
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

		record, createError := alerts.New(plan, tick.Symbol, tick.Timestamp, operands(plan, current))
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

func operands(plan *rules.Plan, current rules.Values) rules.Values {
	if len(current) == 1 {
		return current
	}

	values := rules.Values{
		rules.Price: current[rules.Price],
	}

	for key := range plan.Indicators {
		if value, present := current[key]; present {
			values[key] = value
		}
	}

	return values
}
