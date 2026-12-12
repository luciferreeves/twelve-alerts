package worker

import (
	"context"
	"time"

	"alerts/app/indicators"
	market "alerts/app/market/service"
	"alerts/app/stream"
)

type seriesKey struct {
	symbol   string
	interval string
}

func (worker *Worker) seed(ctx context.Context, key seriesKey, definitions stream.Definitions) error {
	duration := indicators.Duration(key.interval)
	lookback := min(market.MaximumPage, definitions.Lookback())
	size := min(market.MaximumPage, max(800, 20*lookback))

	expires := func(now time.Time, body []byte) time.Time {
		return now.Truncate(time.Minute).Add(time.Minute)
	}

	started := time.Now().UTC()
	history, loadError := worker.Client.History(ctx, key.symbol, key.interval, size, expires)
	if loadError != nil {
		return loadError
	}

	candles := make([]stream.Candle, len(history))
	for index, bar := range history {
		candles[index] = stream.Candle{
			Start: bar.Time.Unix(),
			Last:  bar.Time.Add(duration - time.Minute).Unix(),
			Open:  bar.Open,
			High:  bar.High,
			Low:   bar.Low,
			Close: bar.Close,
		}
	}

	return worker.Engine.Warm(ctx, key.symbol, key.interval, candles, started)
}
