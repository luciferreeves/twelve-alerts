package indicators

import "math"

type strength struct {
	Started  bool
	Previous float64
	Count    int
	Gain     float64
	Loss     float64
}

func (strength *strength) update(price float64, period int) (float64, bool) {
	if !strength.Started {
		strength.Previous = price
		strength.Started = true
		return 0, false
	}

	delta := price - strength.Previous
	strength.Previous = price
	gain := math.Max(0, delta)
	loss := math.Max(0, -delta)
	length := float64(period)

	if strength.Count < period {
		strength.Gain += gain
		strength.Loss += loss
		strength.Count++

		if strength.Count < period {
			return 0, false
		}

		strength.Gain /= length
		strength.Loss /= length
	} else {
		strength.Gain += (gain - strength.Gain) / length
		strength.Loss += (loss - strength.Loss) / length
	}

	total := strength.Gain + strength.Loss
	if total == 0 {
		return 0, true
	}

	return 100 * strength.Gain / total, true
}
