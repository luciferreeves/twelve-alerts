package stream

import (
	"time"

	"alerts/app/rules"
)

type State struct {
	Symbol string             `gorm:"primaryKey"`
	Open   map[string]*Candle `gorm:"serializer:json"`
	Last   time.Time
	Minute time.Time
	Values rules.Values    `gorm:"serializer:json"`
	Active map[string]bool `gorm:"serializer:json"`
}
