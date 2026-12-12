package stream

import (
	"cmp"
	"slices"

	"alerts/app/rules"
)

func (series *Series) Warm(history []Candle, before int64, definitions Definitions, values rules.Values) {
	positions := make(map[int64]int, len(series.Candles))
	for index, candle := range series.Candles {
		positions[candle.Start] = index
	}

	earliest := before
	if len(series.Candles) > 0 {
		earliest = series.Candles[0].Start
	}

	extend := len(series.Candles) < max(correctionWindow, definitions.Lookback())
	for _, candle := range history {
		if candle.Start >= before {
			continue
		}

		candle.Seeded = true
		if index, found := positions[candle.Start]; found {
			if series.Candles[index].Seeded {
				series.Candles[index] = candle
			}
			continue
		}

		if candle.Start < earliest {
			if !extend {
				continue
			}

			series.Calculators = nil
		}

		positions[candle.Start] = len(series.Candles)
		series.Candles = append(series.Candles, candle)
	}

	slices.SortFunc(series.Candles, func(left, right Candle) int {
		return cmp.Compare(left.Start, right.Start)
	})
	series.initialize(definitions, values, true)
	series.trim(definitions)
}
