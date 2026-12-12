package service

import (
	"cmp"
	"context"
	"errors"
	"slices"

	"alerts/app/rules"

	"golang.org/x/sync/errgroup"
)

type Alert struct {
	Symbol      string       `json:"symbol"`
	TriggeredAt string       `json:"triggered_at"`
	Values      rules.Values `json:"values"`
}

var ErrIntraday = errors.New("backtests require a daily or price-only rule on provider symbols")

func (service Service) Backtest(ctx context.Context, plan *rules.Plan, days int) ([]Alert, error) {
	if plan.News || (plan.Streams() && len(plan.Indicators) > 0) || slices.ContainsFunc(plan.Symbols, rules.IsEvaluation) {
		return nil, ErrIntraday
	}

	group, parent := errgroup.WithContext(ctx)
	group.SetLimit(12)
	perSymbol := make([][]Alert, len(plan.Symbols))

	for index, symbol := range plan.Symbols {
		group.Go(func() error {
			history, loadError := service.History(parent, plan, symbol, days+2)
			if loadError != nil {
				return loadError
			}

			perSymbol[index] = simulate(plan.Test, symbol, history, days)
			return nil
		})
	}

	if loadError := group.Wait(); loadError != nil {
		return nil, loadError
	}

	alerts := make([]Alert, 0)
	for _, results := range perSymbol {
		alerts = append(alerts, results...)
	}

	slices.SortStableFunc(alerts, func(left, right Alert) int {
		return cmp.Compare(left.TriggeredAt, right.TriggeredAt)
	})

	return alerts, nil
}

func simulate(condition rules.Condition, symbol string, history []Candle, days int) []Alert {
	alerts := make([]Alert, 0)
	var previous rules.Values
	var result rules.Result

	for index, candle := range history {
		result = rules.Evaluate(condition, previous, candle.Values, result.Active)
		previous = candle.Values

		if result.Fired && index >= len(history)-days {
			alerts = append(alerts, Alert{
				Symbol:      symbol,
				TriggeredAt: candle.Date,
				Values:      candle.Values,
			})
		}
	}

	return alerts
}
