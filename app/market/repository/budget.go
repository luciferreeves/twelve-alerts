package repository

import (
	"context"
	"fmt"
	"time"

	"gorm.io/gorm"
)

const reserveCredit = `
 INSERT INTO budgets (minute, spent) VALUES (?, 1)
 ON CONFLICT(minute) DO UPDATE SET spent = spent + 1
 WHERE spent < ?
`

func Reserve(ctx context.Context, store *gorm.DB, minute time.Time, limit int) (bool, error) {
	result := store.WithContext(ctx).Exec(reserveCredit, minute.Unix(), limit)
	if result.Error != nil {
		return false, fmt.Errorf("reserve API credit: %w", result.Error)
	}

	return result.RowsAffected == 1, nil
}

func Exhaust(ctx context.Context, store *gorm.DB, minute time.Time, limit int) error {
	result := store.WithContext(ctx).Exec("UPDATE budgets SET spent = ? WHERE minute = ?", limit, minute.Unix())
	if result.Error != nil {
		return fmt.Errorf("record provider rate limit: %w", result.Error)
	}

	return nil
}
