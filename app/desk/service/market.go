package service

import (
	"context"
	"fmt"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"alerts/app/desk"
	market "alerts/app/market/service"
	"alerts/app/rules"
	"alerts/utils/logger"
	"alerts/utils/numbers"
)

type resolution struct {
	interval string
	count    int
	refresh  time.Duration
}

var ranges = map[string]resolution{
	"1D": {"5min", 289, time.Minute},
	"1W": {"1h", 169, 5 * time.Minute},
	"1M": {"1day", 31, 15 * time.Minute},
	"3M": {"1day", 91, 15 * time.Minute},
	"1Y": {"1day", 366, 15 * time.Minute},
}

func Chart(ctx context.Context, client *market.Client, selection desk.Selection, watch []string) desk.Market {
	result := desk.Market{
		Selection: selection,
		List:      make([]desk.Quote, len(watch)),
		Enabled:   client != nil && client.Enabled(),
		Watch:     strings.Join(watch, ", "),
	}

	var group sync.WaitGroup
	for index, symbol := range watch {
		group.Go(func() {
			result.List[index] = quote(ctx, client, symbol, "1D")
		})
	}

	position := slices.Index(watch, selection.Symbol)
	if position < 0 || selection.Span != "1D" {
		result.Quote = quote(ctx, client, selection.Symbol, selection.Span)
	}

	group.Wait()
	if position >= 0 && selection.Span == "1D" {
		result.Quote = result.List[position]
	}

	result.Updated = time.Now().UTC()
	return result
}

func quote(ctx context.Context, client *market.Client, symbol, span string) desk.Quote {
	result := desk.Quote{Symbol: symbol}
	if client == nil || !client.Enabled() || rules.IsEvaluation(symbol) {
		return result
	}

	settings := ranges[span]
	parameters := url.Values{
		"interval":   {settings.interval},
		"outputsize": {strconv.Itoa(settings.count)},
		"order":      {"desc"},
		"timezone":   {"UTC"},
		"dp":         {"8"},
	}

	series, loadError := client.Series(ctx, "time_series", symbol, parameters, market.After(settings.refresh))
	if loadError != nil {
		if ctx.Err() == nil {
			logger.Warnf("Chart", "Cannot load %s: %v", symbol, loadError)
		}
		return result
	}

	result.Points = make([]desk.Point, 0, len(series.Values))
	for _, row := range slices.Backward(series.Values) {
		point, valid := readPoint(row)
		if valid {
			result.Points = append(result.Points, point)
		}
	}

	if len(result.Points) == 0 {
		return result
	}

	first := result.Points[0].Close
	result.Latest = result.Points[len(result.Points)-1].Close
	result.Change = result.Latest - first
	if first != 0 {
		result.Percent = result.Change / first * 100
	}
	result.Line = sparkline(result.Points)
	return result
}

func readPoint(row market.Row) (desk.Point, bool) {
	date, _ := row["datetime"].(string)
	closePrice, valid := numbers.Parse(row["close"])
	if date == "" || !valid {
		return desk.Point{}, false
	}

	return desk.Point{
		Date:  date,
		Open:  row.Price("open", closePrice),
		High:  row.Price("high", closePrice),
		Low:   row.Price("low", closePrice),
		Close: closePrice,
	}, true
}

func sparkline(points []desk.Point) string {
	low, high := points[0].Close, points[0].Close
	for _, point := range points {
		low = min(low, point.Close)
		high = max(high, point.Close)
	}

	var line strings.Builder
	for index := 0; index < 44; index++ {
		price := points[index*(len(points)-1)/43].Close
		height := 14.0
		if high > low {
			height = 26 - 24*(price-low)/(high-low)
		}

		fmt.Fprintf(&line, "%d,%.1f ", index*2, height)
	}
	return line.String()
}
