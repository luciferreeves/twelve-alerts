package worker

import (
	"context"
	"time"

	market "alerts/app/market/service"
	"alerts/app/stream"
	"alerts/app/stream/service"
	"alerts/utils/logger"

	"golang.org/x/sync/errgroup"
)

const LogPrefix = "Stream"

type Worker struct {
	Engine  *service.Engine
	Client  *market.Client
	Address string
}

func (worker *Worker) Run(ctx context.Context) error {
	group, parent := errgroup.WithContext(ctx)
	queue := make(chan stream.Tick, 4096)

	group.Go(func() error {
		return worker.consume(parent, queue)
	})

	group.Go(func() error {
		return worker.reconnect(parent, queue)
	})

	group.Go(func() error {
		return worker.warm(parent)
	})

	return group.Wait()
}

func (worker *Worker) reconnect(ctx context.Context, queue chan<- stream.Tick) error {
	delay := time.Second

	for ctx.Err() == nil {
		wanted, changed := worker.subscriptions()
		if len(wanted) == 0 {
			select {
			case <-ctx.Done():
				return nil
			case <-changed:
				continue
			}
		}

		started := time.Now()
		connectionError := worker.connect(ctx, queue, wanted, changed)
		if ctx.Err() != nil {
			return nil
		}

		if connectionError != nil {
			logger.Warnf(LogPrefix, "Reconnecting after %v", connectionError)
		}

		if time.Since(started) >= 10*time.Second {
			delay = time.Second
		}

		select {
		case <-ctx.Done():
			return nil
		case <-time.After(delay):
			delay = min(delay*2, 5*time.Second)
		}
	}

	return nil
}

func (worker *Worker) consume(ctx context.Context, queue <-chan stream.Tick) error {
	const batchSize = 256
	batch := make([]stream.Tick, 0, batchSize)
	timer := time.NewTicker(5 * time.Millisecond)
	defer timer.Stop()

	for {
		select {
		case <-ctx.Done():
			return nil
		case tick := <-queue:
			batch = append(batch, tick)
			if len(batch) < batchSize {
				continue
			}
		case <-timer.C:
			if len(batch) == 0 {
				continue
			}
		}

		if saveError := worker.Engine.Process(ctx, batch); saveError != nil && ctx.Err() == nil {
			return saveError
		}

		batch = batch[:0]
	}
}
