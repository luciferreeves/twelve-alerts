package repository

import (
	"fmt"
	"maps"
	"slices"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func (batch *Batch) Save() error {
	if saveError := persist(batch.transaction, batch.changes); saveError != nil {
		return saveError
	}

	return persist(batch.transaction, batch.States)
}

func persist[K comparable, T any](transaction *gorm.DB, changes map[K]*T) error {
	if len(changes) == 0 {
		return nil
	}

	records := slices.Collect(maps.Values(changes))
	saveError := transaction.
		Clauses(clause.OnConflict{UpdateAll: true}).
		Create(&records).Error

	if saveError != nil {
		return fmt.Errorf("persist %T: %w", records[0], saveError)
	}

	return nil
}
