package indicators

import (
	"math"
	"slices"
)

type Calculator struct {
	Window   window
	Fast     average
	Slow     average
	Signal   average
	Strength strength
}

func (calculator Calculator) Clone() *Calculator {
	calculator.Window.Prices = slices.Clone(calculator.Window.Prices)
	return &calculator
}

func (calculator *Calculator) Push(definition Definition, price float64) (float64, bool) {
	value, ready := calculator.step(definition, price)
	return value, ready && !math.IsInf(value, 0) && !math.IsNaN(value)
}

func (calculator *Calculator) step(definition Definition, price float64) (float64, bool) {
	period := definition.settings.Period

	switch definition.Name {
	case "sma":
		calculator.Window.add(price, period)
		return calculator.Window.total() / float64(period), len(calculator.Window.Prices) == period
	case "ema":
		return calculator.Fast.update(price, period)
	case "rsi":
		return calculator.Strength.update(price, period)
	case "roc":
		previous, ready := calculator.Window.add(price, period)
		if !ready || previous == 0 {
			return 0, ready
		}

		return (price/previous - 1) * 100, true
	case "macd":
		return calculator.macd(definition, price)
	case "bbands":
		return calculator.bands(definition, price)
	default:
		return 0, false
	}
}

func (definition Definition) Lookback() int {
	if definition.Name == "macd" {
		return definition.settings.Slow + definition.settings.Signal - 1
	}

	if definition.Name == "rsi" || definition.Name == "roc" {
		return definition.settings.Period + 1
	}

	return definition.settings.Period
}
