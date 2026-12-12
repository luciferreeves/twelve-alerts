package models

import (
	"encoding/json"
	"time"
)

type Definition struct {
	Name      string          `json:"name"`
	Symbols   []string        `json:"symbols" gorm:"serializer:json"`
	Condition json.RawMessage `json:"condition" gorm:"type:blob"`
}

type Rule struct {
	ID        string    `json:"rule_id" gorm:"primaryKey"`
	UserID    string    `json:"-" gorm:"index"`
	CreatedAt time.Time `json:"-"`
	Definition
}
