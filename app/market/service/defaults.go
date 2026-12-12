package service

import "time"

const (
	CreditsPerMinute      = 610
	RequestTimeout        = 15 * time.Second
	MaxConcurrentRequests = 20
	MaximumPage           = 5000
	DailyPage             = 64
	LogPrefix             = "TwelveData"
)
