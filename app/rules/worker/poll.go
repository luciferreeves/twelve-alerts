package worker

import (
	"context"
	"fmt"
	"time"

	"alerts/app/rules"
	"alerts/app/rules/service"
	"alerts/utils/logger"

	"golang.org/x/sync/errgroup"
)

type Source interface {
	Accepts(*rules.Plan) bool
	Check(context.Context, string, []*rules.Plan) error
}

type Poller struct {
	Registry *service.Registry
	Source   Source
	Period   time.Duration
}

func (poller Poller) Run(ctx context.Context) error {
	refresh := time.NewTicker(poller.Period)
	defer refresh.Stop()

	var previous map[string]bool
	for ctx.Err() == nil {
		plans, changed := poller.Registry.Watch()
		requests, current := poller.pending(plans, previous)
		poller.check(ctx, requests)
		previous = current

		select {
		case <-ctx.Done():
			return nil
		case <-refresh.C:
			previous = nil
		case <-changed:
			select {
			case <-ctx.Done():
				return nil
			case <-time.After(250 * time.Millisecond):
			}
		}
	}

	return nil
}

func (poller Poller) pending(plans []*rules.Plan, previous map[string]bool) (map[string][]*rules.Plan, map[string]bool) {
	requests := make(map[string][]*rules.Plan)
	current := make(map[string]bool)
	for _, plan := range plans {
		if !poller.Source.Accepts(plan) {
			continue
		}

		current[plan.ID] = true
		if previous[plan.ID] {
			continue
		}

		for _, symbol := range plan.Symbols {
			if !rules.IsEvaluation(symbol) {
				requests[symbol] = append(requests[symbol], plan)
			}
		}
	}

	return requests, current
}

func (poller Poller) check(ctx context.Context, requests map[string][]*rules.Plan) {
	var group errgroup.Group
	group.SetLimit(8)

	for symbol, plans := range requests {
		if ctx.Err() != nil {
			break
		}

		group.Go(func() error {
			if checkError := poller.Source.Check(ctx, symbol, plans); checkError != nil {
				return fmt.Errorf("check %s: %w", symbol, checkError)
			}

			return nil
		})
	}

	if checkError := group.Wait(); checkError != nil && ctx.Err() == nil {
		logger.Warnf("Rules", "Refresh failed, retrying next interval: %v", checkError)
	}
}
