package news

import (
	"crypto/sha256"
	"fmt"
	"time"

	"alerts/app/alerts"
	"alerts/app/rules"
)

type Item struct {
	ID        string    `json:"id"`
	Published time.Time `json:"datetime"`
	Title     string    `json:"title"`
	Source    string    `json:"source"`
}

func (item Item) Alert(plan *rules.Plan, symbol string) (alerts.Alert, error) {
	record, createError := alerts.New(plan, symbol, item.Published, item)
	if createError != nil {
		return alerts.Alert{}, createError
	}

	key := fmt.Sprintf("%q/%q/%q", plan.ID, symbol, item.ID)
	record.ID = fmt.Sprintf("%x", sha256.Sum256([]byte(key)))
	return record, nil
}
