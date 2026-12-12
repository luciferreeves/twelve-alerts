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

func simpleAverage(t *testing.T) indicators.Definition {
	t.Helper()
	definition, parseError := indicators.Parse([]byte(`{"name":"sma","interval":"1min","time_period":2}`))
	if parseError != nil {
		t.Fatal(parseError)
	}

	return definition
}

func TestWarmUsesOnlyEarlierCandles(t *testing.T) {
	definition := simpleAverage(t)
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

func TestWarmReactivatesRetainedSeries(t *testing.T) {
	definition := simpleAverage(t)
	definitions := Definitions{definition.Key: definition}
	values := make(rules.Values)
	var series Series
	for index := range correctionWindow + 5 {
		series.Append(Candle{Start: int64(index * 60), Close: 10}, definitions, values)
	}

	next := int64((correctionWindow + 5) * 60)
	for _, test := range []struct {
		name     string
		before   int64
		expected float64
	}{
		{"same interval", next, 10},
		{"new close", next + 60, 12},
		{"gap", next + 240, 17},
		{"same history", next + 240, 17},
	} {
		t.Run(test.name, func(t *testing.T) {
			history := []Candle{
				{Start: next + 240, Close: 99},
				{Start: next + 180, Close: 20},
				{Start: next, Close: 14},
				{Start: next - 60, Close: 120},
			}
			clear(values)
			series.Warm(history, test.before, definitions, values)
			if values[definition.Key] != test.expected || len(series.Candles) != correctionWindow {
				t.Fatalf("reactivated average %v from %d candles, want %v from %d", values[definition.Key], len(series.Candles), test.expected, correctionWindow)
			}
		})
	}
}

func TestWarmAcceptsProviderRevisionsUntilStreamCorrection(t *testing.T) {
	definition := simpleAverage(t)
	definitions := Definitions{definition.Key: definition}
	values := make(rules.Values)
	history := []Candle{
		{Start: 60, Last: 60, Close: 10},
		{Start: 120, Last: 120, Close: 12},
	}
	var series Series
	series.Warm(history, 180, definitions, values)
	history[1].Close = 16
	series.Warm(history, 180, definitions, values)
	if values[definition.Key] != 13 {
		t.Fatalf("ignored a revised provider close: %v", values)
	}

	series.Correct(Tick{Minute: time.Unix(120, 0), Price: 20}, definitions, values)
	series.Warm(history, 180, definitions, values)
	if values[definition.Key] != 15 || len(series.Candles) != 2 {
		t.Fatalf("overwrote or duplicated a live close: %v", series.Candles)
	}
}

func TestWarmRepairsGapsBetweenLocalCloses(t *testing.T) {
	definition := simpleAverage(t)
	definitions := Definitions{definition.Key: definition}
	values := make(rules.Values)
	var series Series

	for index := range correctionWindow {
		series.Append(Candle{Start: int64(index * 60), Close: 10}, definitions, values)
	}
	next := int64(correctionWindow * 60)
	series.Append(Candle{Start: next + 180, Close: 24}, definitions, values)
	history := []Candle{
		{Start: next + 240, Close: 150},
		{Start: next + 180, Close: 99},
		{Start: next + 120, Close: 20},
		{Start: next + 120, Close: 20},
		{Start: next, Close: 14},
	}
	for range 2 {
		series.Warm(history, next+240, definitions, values)
	}

	if values[definition.Key] != 22 || len(series.Candles) != correctionWindow {
		t.Fatalf("recovered average %v from %d candles", values[definition.Key], len(series.Candles))
	}

	latest := series.Candles[len(series.Candles)-3:]
	for index, start := range []int64{next, next + 120, next + 180} {
		if latest[index].Start != start {
			t.Fatalf("expected only reported candles, got %+v", latest)
		}
	}
}
