package repository

import (
	"context"
	"fmt"
	"time"

	"alerts/app/alerts"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func Save(transaction *gorm.DB, records []alerts.Alert) error {
	if len(records) == 0 {
		return nil
	}

	if saveError := transaction.Create(&records).Error; saveError != nil {
		return fmt.Errorf("save alerts: %w", saveError)
	}

	return nil
}

func SaveOnce(store *gorm.DB, records []alerts.Alert) error {
	conflict := clause.OnConflict{
		Columns:   []clause.Column{{Name: "id"}},
		DoNothing: true,
	}

	return Save(store.Clauses(conflict), records)
}

func List(ctx context.Context, store *gorm.DB, userID string, since time.Time) ([]alerts.Alert, error) {
	records := make([]alerts.Alert, 0)

	query := store.WithContext(ctx).Where("user_id = ?", userID)
	if !since.IsZero() {
		query = query.Where("detected_at >= ?", since.UTC())
	}

	if findError := query.Order("detected_at, rowid").Find(&records).Error; findError != nil {
		return nil, fmt.Errorf("list alerts: %w", findError)
	}

	return records, nil
}
