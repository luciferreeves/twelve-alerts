package service

import (
	"context"
	"maps"
	"slices"
	"sync"
	"time"

	market "alerts/app/market/service"
	"alerts/app/rules"
	"alerts/utils/numbers"

	"golang.org/x/sync/errgroup"
)

type Service struct {
	Client *market.Client
}

type Candle struct {
	Date     string
	ClosedAt time.Time
	Values   rules.Values
}

func (service Service) History(ctx context.Context, plan *rules.Plan, symbol string, count int) ([]Candle, error) {
	prices, loadError := service.Client.Daily(ctx, symbol, "time_series", nil, count)
	if loadError != nil {
		return nil, loadError
	}

	dates := slices.Sorted(maps.Keys(prices))
	if len(dates) > count {
		dates = dates[len(dates)-count:]
	}

	candles := make([]Candle, 0, len(dates))
	for _, date := range dates {
		price, valid := numbers.Parse(prices[date].Values["close"])
		if !valid {
			continue
		}

		candles = append(candles, Candle{
			Date:     date,
			ClosedAt: prices[date].ClosedAt,
			Values: rules.Values{
				rules.Price: price,
			},
		})
	}

	if len(candles) == 0 {
		return candles, nil
	}

	if joinError := service.join(ctx, plan, symbol, candles, count); joinError != nil {
		return nil, joinError
	}

	return candles, nil
}

func (service Service) join(ctx context.Context, plan *rules.Plan, symbol string, candles []Candle, count int) error {
	group, parent := errgroup.WithContext(ctx)
	group.SetLimit(6)
	fields := make(rules.Values)
	series := make(map[string]map[string]market.Day)
	var mutex sync.Mutex

	for source, paths := range plan.Fields {
		group.Go(func() error {
			values, loadError := service.Client.Fields(parent, symbol, source, paths)
			if loadError != nil {
				return loadError
			}

			mutex.Lock()
			maps.Copy(fields, values)
			mutex.Unlock()

			return nil
		})
	}

	for key, indicator := range plan.Indicators {
		group.Go(func() error {
			rows, loadError := service.Client.Daily(parent, symbol, indicator.Name, indicator.Parameters, count)
			if loadError != nil {
				return loadError
			}

			mutex.Lock()
			series[key] = rows
			mutex.Unlock()

			return nil
		})
	}

	if fetchError := group.Wait(); fetchError != nil {
		return fetchError
	}

	for _, candle := range candles {
		maps.Copy(candle.Values, fields)

		for key, indicator := range plan.Indicators {
			value := series[key][candle.Date].Values[indicator.Output]
			if number, present := numbers.Parse(value); present {
				candle.Values[key] = number
			}
		}
	}

	return nil
}
