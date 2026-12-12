package stream

import (
	"cmp"
	"slices"

	"alerts/app/rules"
)

func (series *Series) Warm(history []Candle, before int64, definitions Definitions, values rules.Values) {
	first, last := before, before
	if len(series.Candles) > 0 {
		first = series.Candles[0].Start
		last = series.Candles[len(series.Candles)-1].Start
	}

	seeded := make(map[int64]int)
	for index, candle := range series.Candles {
		if candle.Seeded {
			seeded[candle.Start] = index
		}
	}

	var earlier, recent []Candle
	extend := len(series.Candles) < max(correctionWindow, definitions.Lookback())
	for _, candle := range history {
		if candle.Start >= before {
			continue
		}

		candle.Seeded = true
		index, replace := seeded[candle.Start]
		switch {
		case replace:
			series.Candles[index] = candle
		case extend && candle.Start < first:
			earlier = append(earlier, candle)
		case candle.Start > last:
			recent = append(recent, candle)
		}
	}

	if len(earlier) > 0 {
		slices.SortFunc(earlier, chronological)
		series.Candles = append(earlier, series.Candles...)
		series.Calculators = nil
	}

	slices.SortFunc(recent, chronological)
	series.Candles = append(series.Candles, recent...)
	series.initialize(definitions, values, true)
	series.trim(definitions)
}

func chronological(left, right Candle) int {
	return cmp.Compare(left.Start, right.Start)
}
