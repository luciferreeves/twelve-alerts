package service

import (
	"testing"

	"alerts/app/indicators"
	"alerts/app/rules"
	"alerts/app/stream"
)

func TestResumeAfterFeedGap(t *testing.T) {
	definition, parseError := indicators.Parse([]byte(`{"name":"sma","interval":"1min","time_period":2}`))
	if parseError != nil {
		t.Fatal(parseError)
	}

	definitions := stream.Definitions{definition.Key: definition}
	history := []stream.Candle{
		{Start: 360, Close: 100},
		{Start: 300, Close: 18},
		{Start: 180, Close: 90},
		{Start: 120, Close: 6},
		{Start: 60, Close: 4},
	}
	for _, test := range []struct {
		name     string
		before   int64
		expected float64
		closed   int
		keepOpen bool
	}{
		{"same minute", 180, 5, 2, true},
		{"waiting for the next tick", 240, 5, 2, true},
		{"newest provider bar is open", 300, 5, 2, true},
		{"later close preserves local price", 360, 15, 4, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			series := stream.Series{Interval: indicators.Minute}
			state := stream.State{
				Open: map[string]*stream.Candle{
					indicators.Minute: {Start: 180, Last: 180, Close: 12},
				},
				Values: make(rules.Values),
			}

			restoreHistory(&series, &state, definitions, history, test.before)
			if got := state.Values[definition.Key]; got != test.expected {
				t.Fatalf("restored average %v, want %v", got, test.expected)
			}
			if len(series.Candles) != test.closed || (state.Open[series.Interval] != nil) != test.keepOpen {
				t.Fatalf("unexpected candles after recovery: closed %v, open %v", series.Candles, state.Open)
			}
		})
	}
}
