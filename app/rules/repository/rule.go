package repository

import (
	"context"
	"fmt"

	"alerts/app/rules"

	"gorm.io/gorm"
)

func All(ctx context.Context, store *gorm.DB) ([]rules.Rule, error) {
	records := make([]rules.Rule, 0)

	if findError := store.WithContext(ctx).Order("rowid").Find(&records).Error; findError != nil {
		return nil, fmt.Errorf("read rules: %w", findError)
	}

	return records, nil
}

func Create(ctx context.Context, store *gorm.DB, record *rules.Rule) error {
	if createError := store.WithContext(ctx).Create(record).Error; createError != nil {
		return fmt.Errorf("save rule: %w", createError)
	}

	return nil
}

func Delete(ctx context.Context, store *gorm.DB, record *rules.Rule) error {
	if deleteError := store.WithContext(ctx).Delete(record).Error; deleteError != nil {
		return fmt.Errorf("delete rule: %w", deleteError)
	}

	return nil
}
