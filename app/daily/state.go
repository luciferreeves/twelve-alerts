package daily

import (
	"time"

	"alerts/app/rules"
)

type Progress struct {
	RuleID   string `gorm:"primaryKey"`
	Symbol   string `gorm:"primaryKey"`
	ClosedAt time.Time
	Values   rules.Values `gorm:"serializer:json"`
	Active   bool
}
