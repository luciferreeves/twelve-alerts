package worker

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
	"time"

	market "alerts/app/market/service"
	"alerts/app/stream"
	"alerts/utils/numbers"
)

type seriesKey struct {
	symbol   string
	interval string
}

func (worker *Worker) seed(ctx context.Context, key seriesKey, definitions stream.Definitions) error {
	duration := definitions.Duration()
	lookback := min(market.MaximumPage, definitions.Lookback())
	size := min(market.MaximumPage, max(800, 20*lookback))
	parameters := url.Values{
		"interval":   {key.interval},
		"timezone":   {"UTC"},
		"outputsize": {strconv.Itoa(size)},
		"order":      {"desc"},
		"dp":         {"8"},
	}

	expires := func(now time.Time, body []byte) time.Time {
		return now.Truncate(duration).Add(duration)
	}

	started := time.Now().UTC()
	history, loadError := worker.Client.Series(ctx, "time_series", key.symbol, parameters, expires)
	if loadError != nil {
		return loadError
	}

	candles := make([]stream.Candle, 0, len(history.Values))
	for _, row := range history.Values {
		candle, parseError := readCandle(row, duration)
		if parseError != nil {
			return parseError
		}

		candles = append(candles, candle)
	}

	return worker.Engine.Warm(ctx, key.symbol, key.interval, candles, started)
}

func readCandle(row market.Row, duration time.Duration) (stream.Candle, error) {
	timestamp, _ := row["datetime"].(string)
	start, parseError := time.Parse(time.DateTime, timestamp)
	if parseError != nil {
		return stream.Candle{}, fmt.Errorf("parse candle time: %w", parseError)
	}

	closePrice, valid := numbers.Parse(row["close"])
	if !valid {
		return stream.Candle{}, fmt.Errorf("missing closing price for %s", timestamp)
	}

	price := func(field string) float64 {
		value, found := numbers.Parse(row[field])
		if !found {
			return closePrice
		}

		return value
	}

	return stream.Candle{
		Start: start.Unix(),
		Last:  start.Add(duration - time.Minute).Unix(),
		Open:  price("open"),
		High:  price("high"),
		Low:   price("low"),
		Close: closePrice,
	}, nil
}
