package service

import (
	"context"
	"fmt"
	"time"

	registry "alerts/app/rules/service"
	"alerts/app/stream"
	"alerts/app/stream/repository"
	"alerts/utils/collections"

	"gorm.io/gorm"
)

type Engine struct {
	Store    *gorm.DB
	Registry *registry.Registry
}

type OutOfOrder struct {
	Index int
	Tick  stream.Tick
}

func (failure OutOfOrder) Error() string {
	return fmt.Sprintf("ticks[%d]: %s timestamp %s is before the previous tick",
		failure.Index, failure.Tick.Symbol, failure.Tick.Timestamp.Format(time.RFC3339Nano))
}

func (engine *Engine) Process(ctx context.Context, ticks []stream.Tick) error {
	if len(ticks) == 0 {
		return nil
	}

	symbols := make([]string, len(ticks))
	for index, tick := range ticks {
		symbols[index] = tick.Symbol
	}

	return engine.Registry.Read(func(index registry.Index) error {
		return engine.Store.WithContext(ctx).Transaction(func(transaction *gorm.DB) error {
			batch, loadError := repository.Load(transaction, collections.Unique(symbols))
			if loadError != nil {
				return loadError
			}

			groups := make(map[string]stream.Intervals, len(batch.States))
			for symbol := range batch.States {
				groups[symbol] = stream.Group(index.ForSymbol(symbol))
			}

			for position, tick := range ticks {
				if cancelError := ctx.Err(); cancelError != nil {
					return cancelError
				}

				state := batch.States[tick.Symbol]
				if tick.Minute.IsZero() && tick.Timestamp.Before(state.Last) {
					return OutOfOrder{
						Index: position,
						Tick:  tick,
					}
				}

				plans := index.ForSymbol(tick.Symbol)
				if processError := advance(batch, state, tick, plans, groups[tick.Symbol]); processError != nil {
					return processError
				}
			}

			return batch.Save()
		})
	})
}
