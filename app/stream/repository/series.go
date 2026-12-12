package repository

import (
	"errors"
	"fmt"

	"alerts/app/stream"

	"gorm.io/gorm"
)

type key struct {
	symbol   string
	interval string
}

func (batch *Batch) Series(symbol, interval string) (*stream.Series, error) {
	identifier := key{
		symbol:   symbol,
		interval: interval,
	}

	if existing := batch.changes[identifier]; existing != nil {
		return existing, nil
	}

	record := &stream.Series{
		Symbol:   symbol,
		Interval: interval,
	}

	findError := batch.transaction.Take(record).Error
	if findError != nil && !errors.Is(findError, gorm.ErrRecordNotFound) {
		return nil, fmt.Errorf("read %s candles for %s: %w", interval, symbol, findError)
	}

	batch.changes[identifier] = record
	return record, nil
}
