package market

import (
	"context"
	"errors"
	"fmt"
	"time"

	"alerts/models"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func Cached(ctx context.Context, store *gorm.DB, key string) (*models.Response, error) {
	var response models.Response
	findError := store.WithContext(ctx).
		Where("key = ? AND expires_at > ?", key, time.Now().UTC()).
		Take(&response).Error

	if errors.Is(findError, gorm.ErrRecordNotFound) {
		return nil, nil
	}

	if findError != nil {
		return nil, fmt.Errorf("read cached response: %w", findError)
	}

	return &response, nil
}

func Cache(ctx context.Context, store *gorm.DB, response *models.Response) error {
	saveError := store.WithContext(ctx).
		Clauses(clause.OnConflict{UpdateAll: true}).
		Create(response).Error

	if saveError != nil {
		return fmt.Errorf("cache market data: %w", saveError)
	}

	return nil
}

func Prune(ctx context.Context, store *gorm.DB, now time.Time) error {
	if pruneError := store.WithContext(ctx).Where("expires_at <= ?", now.UTC()).Delete(&models.Response{}).Error; pruneError != nil {
		return fmt.Errorf("prune market data: %w", pruneError)
	}

	if pruneError := store.WithContext(ctx).Where("minute < ?", now.Truncate(time.Minute).Unix()).Delete(&models.Budget{}).Error; pruneError != nil {
		return fmt.Errorf("prune expired budgets: %w", pruneError)
	}

	return nil
}
