package service

import (
	"alerts/app/alerts"
	"alerts/app/indicators"
	"alerts/app/rules"
	"alerts/app/stream"
	"alerts/app/stream/repository"
)

func advance(batch *repository.Batch, state *stream.State, tick stream.Tick, plans []*rules.Plan, groups stream.Intervals) error {
	if tick.Bucket().Before(state.Minute) {
		return correct(batch, state, tick, groups)
	}

	current, updateError := updateCandles(batch, state, tick, groups)
	if updateError != nil {
		return updateError
	}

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
			return createError
		}

		if saveError := batch.Record(record); saveError != nil {
			return saveError
		}
	}

	state.Last = tick.Timestamp
	state.Minute = tick.Bucket()
	state.Values = current
	state.Active = active
	return nil
}

func operands(plan *rules.Plan, current rules.Values) rules.Values {
	if len(current) == 1 {
		return current
	}

	values := rules.Values{
		rules.Price: current[rules.Price],
	}

	copyIndicators(values, current, plan.Indicators)
	return values
}

func copyIndicators(destination, source rules.Values, definitions map[string]indicators.Definition) {
	for key := range definitions {
		if value, present := source[key]; present {
			destination[key] = value
		}
	}
}
