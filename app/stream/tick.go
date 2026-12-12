package stream

import "time"

type Tick struct {
	Symbol    string
	Price     float64
	Timestamp time.Time
	Minute    time.Time
}

func (tick Tick) Bucket() time.Time {
	if tick.Minute.IsZero() {
		return tick.Timestamp.UTC().Truncate(time.Minute)
	}

	return tick.Minute
}
