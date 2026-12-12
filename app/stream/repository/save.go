package repository

import (
	"fmt"
	"maps"
	"slices"

	"alerts/app/alerts"
	history "alerts/app/alerts/repository"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func (batch *Batch) Record(alert alerts.Alert) error {
	batch.pending = append(batch.pending, alert)
	if len(batch.pending) < batch.transaction.CreateBatchSize {
		return nil
	}

	return batch.flush()
}

func (batch *Batch) flush() error {
	if saveError := history.Save(batch.transaction, batch.pending); saveError != nil {
		return saveError
	}

	batch.pending = batch.pending[:0]
	return nil
}

func (batch *Batch) Save() error {
	if flushError := batch.flush(); flushError != nil {
		return flushError
	}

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
