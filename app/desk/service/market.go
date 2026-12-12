package service

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"sync"

	"alerts/app/desk"
	"alerts/app/market"
	provider "alerts/app/market/service"
	"alerts/app/rules"
	"alerts/utils/logger"
)

func Chart(ctx context.Context, client *provider.Client, selection desk.Selection, watch []string) desk.Market {
	result := desk.Market{
		Selection: selection,
		List:      make([]desk.Quote, len(watch)),
		Enabled:   client != nil && client.Enabled(),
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

	return result
}

func quote(ctx context.Context, client *provider.Client, symbol, span string) desk.Quote {
	result := desk.Quote{Symbol: symbol}
	if client == nil || !client.Enabled() || rules.IsEvaluation(symbol) {
		return result
	}

	settings := ranges[span]
	bars, loadError := client.History(ctx, symbol, settings.interval, settings.count(), provider.After(settings.refresh))
	if loadError != nil {
		if ctx.Err() == nil {
			logger.Warnf("Chart", "Cannot load %s: %v", symbol, loadError)
		}
		return result
	}

	result.Points = settings.window(bars)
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

func sparkline(points []market.Bar) string {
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
