package service

import (
	"context"
	"time"

	repository "alerts/app/market/repository"
	"alerts/utils/logger"
)

func (client *Client) Prune(ctx context.Context) {
	timer := time.NewTicker(time.Hour)
	defer timer.Stop()

	for {
		if pruneError := repository.Prune(ctx, client.store, time.Now()); pruneError != nil && ctx.Err() == nil {
			logger.Errorf(LogPrefix, "Cache cleanup failed: %v", pruneError)
		}

		select {
		case <-ctx.Done():
			return
		case <-timer.C:
		}
	}
}
