package stream

import "time"

type Candle struct {
	Start  int64
	Last   int64
	Open   float64
	High   float64
	Low    float64
	Close  float64
	Seeded bool `json:",omitempty"`
}

func StartCandle(tick Tick, duration time.Duration) Candle {
	minute := tick.Bucket()

	return Candle{
		Start: minute.Truncate(duration).Unix(),
		Last:  minute.Unix(),
		Open:  tick.Price,
		High:  tick.Price,
		Low:   tick.Price,
		Close: tick.Price,
	}
}

func (candle *Candle) Update(tick Tick) {
	candle.Last = tick.Bucket().Unix()
	candle.High = max(candle.High, tick.Price)
	candle.Low = min(candle.Low, tick.Price)
	candle.Close = tick.Price
}

func (candle Candle) Price(series string) float64 {
	switch series {
	case "open":
		return candle.Open
	case "high":
		return candle.High
	case "low":
		return candle.Low
	default:
		return candle.Close
	}
}
