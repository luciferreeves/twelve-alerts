package service

import (
	"time"

	"alerts/app/indicators"
	"alerts/app/market"
)

type resolution struct {
	interval string
	days     int
	months   int
	refresh  time.Duration
}

var ranges = map[string]resolution{
	"1D": {interval: indicators.FiveMinutes, days: 1, refresh: time.Minute},
	"1W": {interval: indicators.Hour, days: 7, refresh: 5 * time.Minute},
	"1M": {interval: indicators.Day, months: 1, refresh: 15 * time.Minute},
	"3M": {interval: indicators.Day, months: 3, refresh: 15 * time.Minute},
	"1Y": {interval: indicators.Day, months: 12, refresh: 15 * time.Minute},
}

func (span resolution) count() int {
	duration := time.Duration(span.days+span.months*31) * 24 * time.Hour
	return int(duration/indicators.Duration(span.interval)) + 1
}

func (span resolution) start(end time.Time) time.Time {
	if span.months == 0 {
		return end.AddDate(0, 0, -span.days)
	}

	first := end.AddDate(0, -span.months, 1-end.Day())
	last := first.AddDate(0, 1, -1)
	return first.AddDate(0, 0, min(end.Day(), last.Day())-1)
}

func (span resolution) window(bars []market.Bar) []market.Bar {
	if len(bars) == 0 {
		return nil
	}

	start := span.start(bars[len(bars)-1].Time)
	for index, bar := range bars {
		if !bar.Time.Before(start) {
			return bars[index:]
		}
	}

	return nil
}
