package service

import (
	"alerts/app/alerts"
	"alerts/app/daily"
	"alerts/app/rules"
)

func Advance(plan *rules.Plan, state daily.Progress, candles []Candle) (daily.Progress, []alerts.Alert, error) {
	var records []alerts.Alert
	for _, candle := range candles {
		if !candle.ClosedAt.After(state.ClosedAt) {
			continue
		}

		result := rules.Evaluate(plan.Test, state.Values, candle.Values, state.Active)
		state.Values = candle.Values
		state.ClosedAt = candle.ClosedAt
		state.Active = result.Active

		if !result.Fired || candle.ClosedAt.Before(plan.CreatedAt) {
			continue
		}

		record, createError := alerts.New(plan, state.Symbol, candle.ClosedAt, candle.Values)
		if createError != nil {
			return state, nil, createError
		}

		records = append(records, record)
	}

	return state, records, nil
}
