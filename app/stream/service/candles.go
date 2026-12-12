package service

import (
	"maps"

	"alerts/app/indicators"
	"alerts/app/rules"
	"alerts/app/stream"
	"alerts/app/stream/repository"
)

func updateCandles(batch *repository.Batch, state *stream.State, tick stream.Tick, groups stream.Intervals) (rules.Values, error) {
	if len(groups) == 0 {
		state.Open = nil
		return rules.Values{rules.Price: tick.Price}, nil
	}

	current := maps.Clone(state.Values)
	if current == nil {
		current = make(rules.Values)
	}

	current[rules.Price] = tick.Price

	if state.Open == nil {
		state.Open = make(map[string]*stream.Candle)
	}

	for interval, definitions := range groups {
		duration := indicators.Duration(interval)
		open := state.Open[interval]
		bucket := tick.Bucket().Truncate(duration).Unix()

		if open != nil && open.Start == bucket {
			open.Update(tick)
			continue
		}

		if open != nil {
			series, loadError := batch.Series(tick.Symbol, interval)
			if loadError != nil {
				return nil, loadError
			}

			series.Append(*open, definitions, current)
		}

		candle := stream.StartCandle(tick, duration)
		state.Open[interval] = &candle
	}

	return current, nil
}

func correct(batch *repository.Batch, state *stream.State, tick stream.Tick, groups stream.Intervals) error {
	for interval, definitions := range groups {
		series, loadError := batch.Series(tick.Symbol, interval)
		if loadError != nil {
			return loadError
		}

		series.Correct(tick, definitions, state.Values)
	}

	return nil
}
