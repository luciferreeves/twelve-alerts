package service

import (
	"encoding/json"
	"strings"
	"time"
	_ "time/tzdata"
)

type Metadata struct {
	Type     string `json:"type"`
	Timezone string `json:"exchange_timezone"`
}

func (metadata Metadata) closeOn(date time.Time) time.Time {
	kind := strings.ToLower(metadata.Type)
	if metadata.Timezone == "" || kind == "digital currency" || kind == "physical currency" {
		return date.AddDate(0, 0, 1)
	}

	location, loadError := time.LoadLocation(metadata.Timezone)
	if loadError != nil {
		return date.AddDate(0, 0, 1)
	}

	year, month, day := date.Date()
	return time.Date(year, month, day, 16, 0, 0, 0, location).UTC()
}

func dailyExpiry(now time.Time, body []byte) time.Time {
	var header struct {
		Metadata Metadata `json:"meta"`
	}

	if decodeError := json.Unmarshal(body, &header); decodeError != nil {
		return now
	}

	today := now.Truncate(24 * time.Hour)
	next := header.Metadata.closeOn(today)
	if !now.Before(next) {
		next = header.Metadata.closeOn(today.AddDate(0, 0, 1))
	}

	return next
}

func After(duration time.Duration) Expiry {
	return func(now time.Time, body []byte) time.Time {
		return now.Add(duration)
	}
}
