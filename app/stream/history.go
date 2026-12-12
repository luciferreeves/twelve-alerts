package stream

import (
	"cmp"
	"slices"

	"alerts/app/rules"
)

func (series *Series) Warm(history []Candle, before int64, definitions Definitions, values rules.Values) {
	if len(series.Candles) > 0 {
		before = min(before, series.Candles[0].Start)
	}

	if len(series.Candles) < max(correctionWindow, definitions.Lookback()) {
		previous := make([]Candle, 0, len(history))
		for _, candle := range history {
			if candle.Start < before {
				previous = append(previous, candle)
			}
		}

		if len(previous) > 0 {
			slices.SortFunc(previous, func(left, right Candle) int {
				return cmp.Compare(left.Start, right.Start)
			})

			series.Candles = append(previous, series.Candles...)
			series.Calculators = nil
		}
	}

	series.initialize(definitions, values)
	series.trim(definitions)
}
