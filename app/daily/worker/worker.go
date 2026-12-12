package worker

import (
	"context"
	"errors"
	"fmt"
	"time"

	"alerts/app/daily"
	"alerts/app/daily/repository"
	"alerts/app/daily/service"
	"alerts/app/rules"
	registry "alerts/app/rules/service"

	"gorm.io/gorm"
)

type Worker struct {
	Registry *registry.Registry
	Daily    service.Service
	Store    *gorm.DB
}

func (worker Worker) Accepts(plan *rules.Plan) bool {
	return plan.Daily
}

func (worker Worker) Check(ctx context.Context, symbol string, plans []*rules.Plan) error {
	states, loadError := repository.Load(ctx, worker.Store, symbol)
	if loadError != nil {
		return loadError
	}

	var failures error
	for _, plan := range plans {
		if cancelError := ctx.Err(); cancelError != nil {
			return cancelError
		}

		state := states[plan.ID]
		if state.ClosedAt.IsZero() {
			state = daily.Progress{
				RuleID: plan.ID,
				Symbol: symbol,
			}
		}

		if processError := worker.refresh(ctx, plan, state); processError != nil {
			failures = errors.Join(failures, fmt.Errorf("rule %s: %w", plan.ID, processError))
		}
	}

	return failures
}

func (worker Worker) refresh(ctx context.Context, plan *rules.Plan, state daily.Progress) error {
	start := state.ClosedAt
	if start.IsZero() {
		start = plan.CreatedAt
	}

	days := 3 + int(time.Since(start)/(24*time.Hour))
	candles, loadError := worker.Daily.History(ctx, plan, state.Symbol, days)
	if loadError != nil {
		return loadError
	}

	updated, records, checkError := service.Advance(plan, state, candles)
	if checkError != nil || updated.ClosedAt.Equal(state.ClosedAt) {
		return checkError
	}

	return worker.Registry.Read(func(index registry.Index) error {
		if !index.Contains(plan) {
			return nil
		}

		return repository.Save(ctx, worker.Store, updated, records)
	})
}
