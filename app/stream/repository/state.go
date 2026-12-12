package repository

import (
	"fmt"
	"slices"

	"alerts/app/stream"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func Load(transaction *gorm.DB, symbols []string) (map[string]*stream.State, error) {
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

	return states, nil
}

func Save(transaction *gorm.DB, states map[string]*stream.State) error {
	records := make([]*stream.State, 0, len(states))
	for _, record := range states {
		records = append(records, record)
	}

	saveError := transaction.
		Clauses(clause.OnConflict{UpdateAll: true}).
		Create(&records).Error

	if saveError != nil {
		return fmt.Errorf("save tick state: %w", saveError)
	}

	return nil
}
