package stream

import (
	"time"

	"alerts/app/rules"
)

type State struct {
	Symbol string `gorm:"primaryKey"`
	Last   time.Time
	Minute time.Time
	Values rules.Values    `gorm:"serializer:json"`
	Active map[string]bool `gorm:"serializer:json"`
}
