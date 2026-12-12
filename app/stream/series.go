package stream

import (
	"alerts/app/indicators"
	"alerts/app/rules"
)

const correctionWindow = 512

type Series struct {
	Symbol      string                            `gorm:"primaryKey"`
	Interval    string                            `gorm:"primaryKey"`
	Candles     []Candle                          `gorm:"serializer:json"`
	Calculators map[string]*indicators.Calculator `gorm:"serializer:json"`
	Baseline    map[string]*indicators.Calculator `gorm:"serializer:json"`
}

func (series *Series) Append(candle Candle, definitions Definitions, values rules.Values) {
	series.initialize(definitions, values, false)

	for key, definition := range definitions {
		push(series.Calculators[key], definition, candle, values)
	}

	series.Candles = append(series.Candles, candle)
	series.trim(definitions)
}

func (series *Series) initialize(definitions Definitions, values rules.Values, replay bool) {
	if series.Calculators == nil {
		series.Calculators = make(map[string]*indicators.Calculator)
		series.Baseline = make(map[string]*indicators.Calculator)
	}

	for key := range series.Calculators {
		if _, found := definitions[key]; !found {
			delete(series.Calculators, key)
			delete(series.Baseline, key)
			delete(values, key)
		}
	}

	for key, definition := range definitions {
		missing := series.Calculators[key] == nil
		if missing {
			series.Baseline[key] = new(indicators.Calculator)
		}

		if replay || missing {
			series.replay(definition, values)
		}
	}
}

func (series *Series) trim(definitions Definitions) {
	limit := max(correctionWindow, definitions.Lookback())
	if len(series.Candles) <= limit {
		return
	}

	excess := len(series.Candles) - limit

	// Preserve the recursive averages immediately before the correction window.
	for key, definition := range definitions {
		calculator := series.Baseline[key]
		for _, candle := range series.Candles[:excess] {
			calculator.Push(definition, candle.Price(definition.Parameters.Get("series_type")))
		}
	}

	series.Candles = series.Candles[excess:]
}

func (series *Series) Correct(tick Tick, definitions Definitions, values rules.Values) {
	minute := tick.Bucket().Unix()
	for index := len(series.Candles) - 1; index >= 0; index-- {
		candle := &series.Candles[index]
		if candle.Last < minute {
			break
		}

		if candle.Last == minute {
			candle.Close = tick.Price
			candle.Seeded = false
			series.initialize(definitions, values, true)
			return
		}
	}
}

func (series *Series) replay(definition indicators.Definition, values rules.Values) {
	calculator := series.Baseline[definition.Key].Clone()
	series.Calculators[definition.Key] = calculator

	delete(values, definition.Key)
	for _, candle := range series.Candles {
		push(calculator, definition, candle, values)
	}
}

func push(calculator *indicators.Calculator, definition indicators.Definition, candle Candle, values rules.Values) {
	price := candle.Price(definition.Parameters.Get("series_type"))
	value, ready := calculator.Push(definition, price)

	if ready {
		values[definition.Key] = value
	} else {
		delete(values, definition.Key)
	}
}
