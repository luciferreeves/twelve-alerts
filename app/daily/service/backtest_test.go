package service

import (
	"slices"
	"testing"

	"alerts/app/rules"
)

func TestBacktestWindow(t *testing.T) {
	history := []Candle{
		{"2026-10-29", rules.Values{rules.Price: 9}},
		{"2026-10-30", rules.Values{rules.Price: 10}},
		{"2026-11-02", rules.Values{rules.Price: 11}},
		{"2026-11-03", rules.Values{rules.Price: 11}},
		{"2026-11-04", rules.Values{rules.Price: 8}},
		{"2026-11-05", rules.Values{rules.Price: 12}},
	}

	cases := []struct {
		operator string
		dates    []string
	}{
		{rules.CrossesAbove, []string{"2026-11-02", "2026-11-05"}},
		{rules.CrossesBelow, []string{"2026-11-04"}},
		{rules.GreaterThanOrEqual, []string{"2026-11-05"}},
	}

	for _, test := range cases {
		t.Run(test.operator, func(t *testing.T) {
			condition, compileError := rules.Compare(rules.Reference(rules.Price), test.operator, rules.Constant(10))
			if compileError != nil {
				t.Fatal(compileError)
			}

			var dates []string
			for _, alert := range simulate(condition, "A", history, 4) {
				dates = append(dates, alert.TriggeredAt)
			}

			if !slices.Equal(dates, test.dates) {
				t.Errorf("fired on %v, want %v", dates, test.dates)
			}
		})
	}
}
