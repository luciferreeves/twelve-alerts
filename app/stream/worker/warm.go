package worker

import (
	"context"
	"fmt"
	"sync"
	"time"

	"alerts/app/rules"
	"alerts/app/stream"
	"alerts/utils/logger"

	"golang.org/x/sync/errgroup"
)

type subscriptions map[seriesKey]stream.Definitions

func indicatorsFor(plans []*rules.Plan) subscriptions {
	wanted := make(subscriptions)
	for _, plan := range plans {
		if !plan.Streams() || len(plan.Indicators) == 0 {
			continue
		}

		for _, symbol := range plan.Symbols {
			if rules.IsEvaluation(symbol) {
				continue
			}

			for id, definition := range plan.Indicators {
				key := seriesKey{
					symbol:   symbol,
					interval: definition.Interval,
				}

				if wanted[key] == nil {
					wanted[key] = make(stream.Definitions)
				}

				wanted[key][id] = definition
			}
		}
	}

	return wanted
}

func (ready subscriptions) contains(key seriesKey, definitions stream.Definitions) bool {
	for id := range definitions {
		if _, present := ready[key][id]; !present {
			return false
		}
	}

	return true
}

func (worker *Worker) warm(ctx context.Context) error {
	var ready subscriptions
	for ctx.Err() == nil {
		plans, changed := worker.Engine.Registry.Watch()
		wanted := indicatorsFor(plans)
		ready = worker.warmMissing(ctx, wanted, ready)

		var retry <-chan time.Time
		if len(ready) < len(wanted) {
			retry = time.After(15 * time.Second)
		}

		select {
		case <-ctx.Done():
			return nil
		case <-retry:
		case <-changed:
			select {
			case <-ctx.Done():
				return nil
			case <-time.After(150 * time.Millisecond):
			}
		}
	}

	return nil
}

func (worker *Worker) warmMissing(ctx context.Context, wanted, ready subscriptions) subscriptions {
	var group errgroup.Group
	group.SetLimit(8)
	loaded := make(subscriptions)
	var mutex sync.Mutex

	for key, definitions := range wanted {
		if ctx.Err() != nil {
			break
		}

		group.Go(func() error {
			if !ready.contains(key, definitions) {
				if loadError := worker.seed(ctx, key, definitions); loadError != nil {
					return fmt.Errorf("warm %s %s: %w", key.symbol, key.interval, loadError)
				}
			}

			mutex.Lock()
			loaded[key] = definitions
			mutex.Unlock()
			return nil
		})
	}

	if warmError := group.Wait(); warmError != nil && ctx.Err() == nil {
		logger.Warnf(LogPrefix, "Retrying %d candle histories after %v", len(wanted)-len(loaded), warmError)
	}

	return loaded
}
