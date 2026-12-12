package repository

import (
	"context"
	"fmt"

	"alerts/app/alerts"
	history "alerts/app/alerts/repository"
	"alerts/app/daily"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func Load(ctx context.Context, store *gorm.DB, symbol string) (map[string]daily.Progress, error) {
	var rows []daily.Progress
	if findError := store.WithContext(ctx).Where("symbol = ?", symbol).Find(&rows).Error; findError != nil {
		return nil, fmt.Errorf("load daily progress: %w", findError)
	}

	states := make(map[string]daily.Progress, len(rows))
	for _, row := range rows {
		states[row.RuleID] = row
	}

	return states, nil
}

func Save(ctx context.Context, store *gorm.DB, state daily.Progress, records []alerts.Alert) error {
	return store.WithContext(ctx).Transaction(func(transaction *gorm.DB) error {
		result := transaction.Clauses(clause.OnConflict{
			UpdateAll: true,
			Where: clause.Where{
				Exprs: []clause.Expression{clause.Expr{SQL: "closed_at < excluded.closed_at"}},
			},
		}).Create(&state)

		if result.Error != nil {
			return fmt.Errorf("save daily progress: %w", result.Error)
		}

		if result.RowsAffected == 0 {
			return nil
		}

		return history.Save(transaction, records)
	})
}
