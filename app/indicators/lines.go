package indicators

import "math"

func (calculator *Calculator) macd(definition Definition, price float64) (float64, bool) {
	periods := definition.settings

	if calculator.Slow.Count >= periods.Slow-periods.Fast {
		calculator.Fast.update(price, periods.Fast)
	}

	slow, ready := calculator.Slow.update(price, periods.Slow)
	if !ready {
		return 0, false
	}

	line := calculator.Fast.Value - slow
	signal, ready := calculator.Signal.update(line, periods.Signal)
	if !ready {
		return 0, false
	}

	switch definition.Output {
	case "macd_signal":
		return signal, true
	case "macd_hist":
		return line - signal, true
	default:
		return line, true
	}
}

func (calculator *Calculator) bands(definition Definition, price float64) (float64, bool) {
	period := definition.settings.Period
	count := float64(period)
	window := &calculator.Window
	window.add(price, period)

	middle := window.total() / count

	switch definition.Parameters.Get("ma_type") {
	case "EMA":
		middle, _ = calculator.Fast.update(price, period)
	case "WMA":
		middle = window.Weighted / (count * (count + 1) / 2)
	}

	if len(window.Prices) < period {
		return 0, false
	}

	deviation := math.Sqrt(math.Max(window.Deviation/count, 0))
	width := definition.settings.Deviation * deviation

	switch definition.Output {
	case "upper_band":
		return middle + width, true
	case "lower_band":
		return middle - width, true
	default:
		return middle, true
	}
}
