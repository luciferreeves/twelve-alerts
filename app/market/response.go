package market

import "time"

type Response struct {
	Key       string `gorm:"primaryKey"`
	Body      []byte
	Status    int
	ExpiresAt time.Time `gorm:"index"`
}

type Budget struct {
	Minute int64 `gorm:"primaryKey;autoIncrement:false"`
	Spent  int
}
