package alerts

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"time"

	"alerts/app/rules"
)

type Alert struct {
	ID          string          `gorm:"primaryKey" json:"alert_id"`
	UserID      string          `gorm:"index:history,priority:1" json:"-"`
	RuleID      string          `json:"rule_id"`
	Symbol      string          `json:"symbol"`
	TriggeredAt time.Time       `json:"triggered_at"`
	DetectedAt  time.Time       `gorm:"index:history,priority:2" json:"detected_at"`
	Values      json.RawMessage `gorm:"type:blob" json:"values"`
}

func New(plan *rules.Plan, symbol string, triggered time.Time, values any) (Alert, error) {
	body, encodeError := json.Marshal(values)
	if encodeError != nil {
		return Alert{}, fmt.Errorf("encode alert values: %w", encodeError)
	}

	return Alert{
		ID:          rand.Text(),
		UserID:      plan.UserID,
		RuleID:      plan.ID,
		Symbol:      symbol,
		TriggeredAt: triggered.UTC(),
		DetectedAt:  time.Now().UTC(),
		Values:      body,
	}, nil
}
