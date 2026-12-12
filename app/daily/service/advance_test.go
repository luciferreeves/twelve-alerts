package service

import (
	"testing"
	"time"

	"alerts/app/daily"
	"alerts/app/rules"
)

func TestDailyProgress(t *testing.T) {
	start := time.Date(2026, 10, 15, 20, 0, 0, 0, time.UTC)
	candles := make([]Candle, 0)
	for day, price := range []float64{12, 8, 11, 13, 8, 16} {
		candles = append(candles, Candle{
			ClosedAt: start.AddDate(0, 0, day),
			Values:   rules.Values{rules.Price: price},
		})
	}

	for _, operator := range []string{rules.GreaterThan, rules.CrossesAbove} {
		t.Run(operator, func(t *testing.T) {
			test, compareError := rules.Compare(rules.Reference(rules.Price), operator, rules.Constant(10))
			if compareError != nil {
				t.Fatal(compareError)
			}

			plan := &rules.Plan{
				Rule: &rules.Rule{
					ID:        "daily",
					CreatedAt: start.Add(time.Hour),
				},
				Test: test,
			}

			state := daily.Progress{
				Symbol: "AAPL",
				RuleID: plan.ID,
			}

			saved, first, firstError := Advance(plan, state, candles[:3])
			if firstError != nil {
				t.Fatal(firstError)
			}

			if len(first) != 1 || !first[0].TriggeredAt.Equal(candles[2].ClosedAt) {
				t.Fatalf("first refresh delivered historical alerts: %+v", first)
			}

			updated, next, nextError := Advance(plan, saved, candles)
			if nextError != nil {
				t.Fatal(nextError)
			}

			if len(next) != 1 || !next[0].TriggeredAt.Equal(candles[5].ClosedAt) || !updated.Active {
				t.Fatalf("wrong alerts on overlapping data: %+v", next)
			}
		})
	}
}
