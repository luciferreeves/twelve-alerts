package service

import (
	"context"
	"slices"
	"time"

	"alerts/app/indicators"
	"alerts/app/rules"
	registry "alerts/app/rules/service"
	"alerts/app/stream"
	"alerts/app/stream/repository"

	"gorm.io/gorm"
)

func (engine *Engine) Warm(ctx context.Context, symbol, interval string, history []stream.Candle, at time.Time) error {
	if rules.IsEvaluation(symbol) {
		return nil
	}

	return engine.Registry.Read(func(index registry.Index) error {
		definitions := stream.Group(index.ForSymbol(symbol))[interval]
		if len(definitions) == 0 {
			return nil
		}

		return engine.Store.WithContext(ctx).Transaction(func(transaction *gorm.DB) error {
			batch, loadError := repository.Load(transaction, []string{symbol})
			if loadError != nil {
				return loadError
			}

			series, seriesError := batch.Series(symbol, interval)
			if seriesError != nil {
				return seriesError
			}

			state := batch.States[symbol]
			if state.Values == nil {
				state.Values = make(rules.Values)
			}

			bucket := at.Truncate(time.Minute)
			if !state.Last.Before(bucket) && state.Minute.Before(bucket) {
				bucket = state.Minute
			}

			before := bucket.Truncate(indicators.Duration(interval)).Unix()
			restoreHistory(series, state, definitions, history, before)
			return batch.Save()
		})
	})
}

func restoreHistory(series *stream.Series, state *stream.State, definitions stream.Definitions, history []stream.Candle, before int64) {
	open := state.Open[series.Interval]
	if open != nil {
		hasLaterClose := slices.ContainsFunc(history, func(candle stream.Candle) bool {
			return candle.Start > open.Start && candle.Start < before
		})

		if hasLaterClose {
			series.Append(*open, definitions, state.Values)
			delete(state.Open, series.Interval)
		} else {
			before = min(before, open.Start)
		}
	}

	series.Warm(history, before, definitions, state.Values)
}
