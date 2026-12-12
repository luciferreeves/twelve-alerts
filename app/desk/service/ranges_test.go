package service

import (
	"testing"
	"time"

	"alerts/app/desk"
	"alerts/app/indicators"
	"alerts/app/market"
)

func TestChartRanges(t *testing.T) {
	for _, name := range desk.Ranges {
		if _, exists := ranges[name]; !exists {
			t.Fatalf("no candle resolution for %q", name)
		}
	}

	for _, test := range []struct {
		name  string
		end   string
		start string
	}{
		{"1D", "2026-12-11 20:55:00", "2026-12-10 20:55:00"},
		{"1W", "2026-01-03 14:00:00", "2025-12-27 14:00:00"},
		{"1M", "2026-03-31 00:00:00", "2026-02-28 00:00:00"},
		{"3M", "2026-05-31 00:00:00", "2026-02-28 00:00:00"},
		{"1Y", "2024-02-29 00:00:00", "2023-02-28 00:00:00"},
	} {
		t.Run(test.name, func(t *testing.T) {
			end, parseError := time.Parse(time.DateTime, test.end)
			if parseError != nil {
				t.Fatal(parseError)
			}

			start, parseError := time.Parse(time.DateTime, test.start)
			if parseError != nil {
				t.Fatal(parseError)
			}

			span := ranges[test.name]
			step := indicators.Duration(span.interval)
			if time.Duration(span.count()-1)*step < end.Sub(start) {
				t.Fatal("requested candle count does not cover the range")
			}

			bars := []market.Bar{
				{Time: start.Add(-step)},
				{Time: start},
				{Time: end},
			}
			selected := span.window(bars)
			if len(selected) != 2 || selected[0].Time != start || selected[1].Time != end {
				t.Fatalf("unexpected calendar range: %v", selected)
			}
		})
	}
}
