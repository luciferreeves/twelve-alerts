package service

import (
	"context"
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

			before := at.Truncate(indicators.Duration(interval)).Unix()
			if open := state.Open[interval]; open != nil {
				before = min(before, open.Start)
			}

			series.Warm(history, before, definitions, state.Values)
			return batch.Save()
		})
	})
}
