package rules

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

func TestCompile(t *testing.T) {
	const (
		price         = `{"price":{}}`
		daily         = `{"indicator":{"name":"rsi","interval":"1day"}}`
		hourly        = `{"indicator":{"name":"ema","interval":"1h"}}`
		invalidLine   = `{"indicator":{"name":"macd","interval":"1day","output":"bad"}}`
		invalidPeriod = `{"indicator":{"name":"ema","interval":"1h","time_period":-2}}`
	)

	cases := []struct {
		name   string
		left   string
		right  string
		reason string
	}{
		{"unknown line", invalidLine, price, "output"},
		{"missing field path", `{"field":"statistics"}`, price, "path"},
		{"null", `{"value":null}`, price, "value"},
		{"zero", `{"value":0}`, price, ""},
		{"mixed intervals", hourly, daily, "separate"},
		{"mixed fields", hourly, `{"field":"earnings.earnings.0.eps_actual"}`, "separate"},
		{"bad period", invalidPeriod, price, "time_period"},
	}

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			raw := fmt.Sprintf(`{"left":%s,"op":"gt","right":%s}`, test.left, test.right)

			for range 50 {
				raw = `{"any":[{"all":[` + raw + `]}]}`
			}

			record := &Rule{
				Definition: Definition{
					Symbols:   []string{"EVAL:A"},
					Condition: json.RawMessage(raw),
				},
			}

			_, compileError := Compile(record)
			if test.reason == "" {
				if compileError != nil {
					t.Error(compileError)
				}

				return
			}

			if compileError == nil || !strings.Contains(compileError.Error(), test.reason) {
				t.Errorf("got %v, expected %q", compileError, test.reason)
			}
		})
	}
}
