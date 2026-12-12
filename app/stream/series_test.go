package stream

import (
	"testing"
	"time"

	"alerts/app/indicators"
	"alerts/app/rules"
)

func TestCorrectionRetainsRecursiveHistory(t *testing.T) {
	definition, parseError := indicators.Parse([]byte(`{"name":"ema","interval":"1min","time_period":14}`))
	if parseError != nil {
		t.Fatal(parseError)
	}

	definitions := Definitions{definition.Key: definition}
	var series Series
	values := make(rules.Values)
	var expected indicators.Calculator
	var final float64

	for index := range correctionWindow + 20 {
		minute := int64(index * 60)
		price := float64(index % 17)
		series.Append(Candle{
			Start: minute,
			Last:  minute,
			Close: price,
		}, definitions, values)

		if index == correctionWindow+15 {
			price = 100
		}

		final, _ = expected.Push(definition, price)
	}

	correction := Tick{
		Minute: time.Unix((correctionWindow+15)*60, 0).UTC(),
		Price:  100,
	}

	series.Correct(correction, definitions, values)
	if values[definition.Key] != final || len(series.Candles) != correctionWindow {
		t.Fatalf("got %v with %d candles, want %v", values, len(series.Candles), final)
	}
}

func TestWarmUsesOnlyEarlierCandles(t *testing.T) {
	definition, parseError := indicators.Parse([]byte(`{"name":"sma","interval":"1min","time_period":2}`))
	if parseError != nil {
		t.Fatal(parseError)
	}

	definitions := Definitions{definition.Key: definition}
	values := make(rules.Values)
	history := []Candle{
		{Start: 180, Close: 99},
		{Start: 120, Close: 8},
		{Start: 60, Close: 4},
	}
	var series Series
	series.Warm(history, 180, definitions, values)
	if values[definition.Key] != 6 {
		t.Fatalf("included the open candle: %v", values)
	}

	series.Append(Candle{Start: 180, Close: 10}, definitions, values)
	series.Warm(history, 240, definitions, values)
	if values[definition.Key] != 9 || len(series.Candles) != 3 {
		t.Fatalf("replaced local close or replayed a candle: %+v", series.Candles)
	}
}
