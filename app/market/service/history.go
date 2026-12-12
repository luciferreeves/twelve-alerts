package service

import (
	"context"
	"fmt"
	"net/url"
	"slices"
	"strconv"
	"time"

	"alerts/app/indicators"
	"alerts/app/market"
	"alerts/utils/numbers"
)

func (client *Client) History(ctx context.Context, symbol, interval string, count int, expires Expiry) ([]market.Bar, error) {
	parameters := url.Values{
		"interval":   {interval},
		"timezone":   {"UTC"},
		"outputsize": {strconv.Itoa(count)},
		"order":      {"desc"},
		"dp":         {"8"},
	}

	series, loadError := client.Series(ctx, "time_series", symbol, parameters, expires)
	if loadError != nil {
		return nil, loadError
	}

	layout := time.DateTime
	if interval == indicators.Day {
		layout = time.DateOnly
	}

	bars := make([]market.Bar, 0, len(series.Values))
	for _, row := range slices.Backward(series.Values) {
		bar, parseError := row.bar(layout)
		if parseError != nil {
			return nil, parseError
		}

		bars = append(bars, bar)
	}

	return bars, nil
}

func (row Row) bar(layout string) (market.Bar, error) {
	timestamp, _ := row["datetime"].(string)
	start, parseError := time.Parse(layout, timestamp)
	if parseError != nil {
		return market.Bar{}, fmt.Errorf("parse candle time: %w", parseError)
	}

	closePrice, valid := numbers.Parse(row["close"])
	if !valid {
		return market.Bar{}, fmt.Errorf("missing closing price for %s", timestamp)
	}

	return market.Bar{
		Time:  start,
		Open:  row.Price("open", closePrice),
		High:  row.Price("high", closePrice),
		Low:   row.Price("low", closePrice),
		Close: closePrice,
	}, nil
}
