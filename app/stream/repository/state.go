package repository

import (
	"fmt"
	"slices"

	"alerts/app/alerts"
	"alerts/app/stream"

	"gorm.io/gorm"
)

type Batch struct {
	States      map[string]*stream.State
	transaction *gorm.DB
	changes     map[key]*stream.Series
	pending     []alerts.Alert
}

func Load(transaction *gorm.DB, symbols []string) (*Batch, error) {
	states := make(map[string]*stream.State, len(symbols))

	for batch := range slices.Chunk(symbols, 500) {
		var records []*stream.State

		if loadError := transaction.Where("symbol IN ?", batch).Find(&records).Error; loadError != nil {
			return nil, fmt.Errorf("load tick state: %w", loadError)
		}

		for _, record := range records {
			states[record.Symbol] = record
		}
	}

	for _, symbol := range symbols {
		if states[symbol] == nil {
			states[symbol] = &stream.State{
				Symbol: symbol,
			}
		}
	}

	return &Batch{
		States:      states,
		transaction: transaction,
		changes:     make(map[key]*stream.Series),
	}, nil
}
