package indicators

type average struct {
	Count int
	Value float64
}

func (average *average) update(price float64, period int) (float64, bool) {
	if average.Count < period {
		average.Count++
		average.Value += price

		if average.Count < period {
			return 0, false
		}

		average.Value /= float64(period)
		return average.Value, true
	}

	weight := 2 / (float64(period) + 1)
	average.Value += weight * (price - average.Value)

	return average.Value, true
}

type window struct {
	Prices    []float64
	Next      int
	Sum       float64
	Weighted  float64
	Mean      float64
	Deviation float64
}

func (window *window) add(price float64, period int) (float64, bool) {
	if len(window.Prices) < period {
		window.Prices = append(window.Prices, price)
		count := float64(len(window.Prices))
		window.Weighted += price * count
		window.Sum += price

		delta := price - window.Mean
		window.Mean += delta / count
		window.Deviation += delta * (price - window.Mean)
		return 0, false
	}

	previous := window.Prices[window.Next]
	window.Prices[window.Next] = price
	window.Next = (window.Next + 1) % period
	window.Weighted += float64(period)*price - window.Sum
	window.Sum += price - previous

	oldMean := window.Mean
	window.Mean += (price - previous) / float64(period)
	window.Deviation += (price - previous) * (price - window.Mean + previous - oldMean)

	return previous, true
}
