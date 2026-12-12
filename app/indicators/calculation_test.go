package indicators

import (
	"encoding/json"
	"math"
	"testing"
)

func TestIndicators(t *testing.T) {
	prices := []float64{10, 12, 11, 15}
	width := 2 * math.Sqrt(26) / 3

	cases := []struct {
		name     string
		output   string
		expected float64
	}{
		{"sma", "sma", 38.0 / 3},
		{"ema", "ema", 13},
		{"rsi", "rsi", 600.0 / 7},
		{"roc", "roc", 50},
		{"macd", "macd", 5.0 / 6},
		{"macd", "macd_signal", 2.0 / 3},
		{"macd", "macd_hist", 1.0 / 6},
		{"bbands", "upper_band", 38.0/3 + width},
		{"bbands", "middle_band", 38.0 / 3},
		{"bbands", "lower_band", 38.0/3 - width},
	}

	for _, test := range cases {
		t.Run(test.output, func(t *testing.T) {
			definition := testDefinition(t, test.name, test.output)
			var calculator Calculator
			var value float64
			var ready bool

			for index, price := range prices {
				value, ready = calculator.Push(definition, price)
				if ready != (index+1 >= definition.Lookback()) {
					t.Fatalf("wrong readiness after %d prices", index+1)
				}
			}

			if math.Abs(value-test.expected) > 1e-10 {
				t.Errorf("got %.12f, want %.12f", value, test.expected)
			}
		})
	}
}

func testDefinition(t *testing.T, name, output string) Definition {
	t.Helper()

	parameters := map[string]any{
		"name":     name,
		"interval": Minute,
		"output":   output,
	}

	if name == "macd" {
		parameters["fast_period"] = 2
		parameters["slow_period"] = 3
		parameters["signal_period"] = 2
	} else {
		parameters["time_period"] = 3
	}

	body, encodeError := json.Marshal(parameters)
	if encodeError != nil {
		t.Fatal(encodeError)
	}

	definition, parseError := Parse(body)
	if parseError != nil {
		t.Fatal(parseError)
	}

	return definition
}

func TestWindowStaysBounded(t *testing.T) {
	definition := testDefinition(t, "bbands", "lower_band")
	var calculator Calculator

	for index := range 100000 {
		calculator.Push(definition, float64(index))
	}

	if size := len(calculator.Window.Prices); size != 3 {
		t.Fatalf("stored %d prices for a three-period window", size)
	}
}

func TestIdenticalWindowsHaveIdenticalAverages(t *testing.T) {
	for _, test := range []struct {
		name   string
		output string
	}{
		{"sma", "sma"},
		{"bbands", "middle_band"},
	} {
		t.Run(test.output, func(t *testing.T) {
			definition := testDefinition(t, test.name, test.output)
			var short, long Calculator
			for index := range 100 {
				long.Push(definition, 97.13+float64(index)*0.00271)
			}

			var left, right float64
			for _, price := range []float64{100.86991, 100.21505, 105.93696} {
				left, _ = short.Push(definition, price)
				right, _ = long.Push(definition, price)
			}

			if left != right {
				t.Errorf("the same prices produced unequal averages %.17g and %.17g", left, right)
			}
		})
	}
}

func TestInitialEMAEqualsSMA(t *testing.T) {
	simple := testDefinition(t, "sma", "sma")
	exponential := testDefinition(t, "ema", "ema")
	var sma, ema Calculator
	var left, right float64

	for _, price := range []float64{94.6473, 100.5006, 98.07415} {
		left, _ = sma.Push(simple, price)
		right, _ = ema.Push(exponential, price)
	}

	if left != right {
		t.Fatalf("initial EMA %.17g differs from SMA %.17g", right, left)
	}
}
