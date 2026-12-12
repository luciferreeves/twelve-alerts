package service

import (
	"context"
	"slices"

	"alerts/app/alerts"
	history "alerts/app/alerts/repository"
	market "alerts/app/market/service"
	"alerts/app/rules"
	registry "alerts/app/rules/service"

	"gorm.io/gorm"
)

type Service struct {
	Registry *registry.Registry
	Client   *market.Client
	Store    *gorm.DB
}

func (service Service) Accepts(plan *rules.Plan) bool {
	return plan.News
}

func (service Service) Check(ctx context.Context, symbol string, plans []*rules.Plan) error {
	earliest := slices.MinFunc(plans, func(left, right *rules.Plan) int {
		return left.CreatedAt.Compare(right.CreatedAt)
	})

	items, loadError := service.recent(ctx, symbol, earliest.CreatedAt)
	if loadError != nil || len(items) == 0 {
		return loadError
	}

	return service.Registry.Read(func(index registry.Index) error {
		var pending []alerts.Alert

		for _, item := range items {
			for _, plan := range index.ForSymbol(symbol) {
				if !plan.News || item.Published.Before(plan.CreatedAt) {
					continue
				}

				record, createError := item.Alert(plan, symbol)
				if createError != nil {
					return createError
				}

				pending = append(pending, record)
			}
		}

		return history.SaveOnce(service.Store.WithContext(ctx), pending)
	})
}
