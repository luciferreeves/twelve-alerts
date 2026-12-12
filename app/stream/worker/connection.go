package worker

import (
	"context"
	"errors"
	"time"

	market "alerts/app/market/service"
	"alerts/app/stream"
	"alerts/utils/logger"

	"golang.org/x/sync/errgroup"
)

func (worker *Worker) connect(ctx context.Context, queue chan<- stream.Tick, wanted symbols, changed <-chan struct{}) (result error) {
	socket, openError := worker.Client.Connect(ctx, worker.Address)
	if openError != nil {
		return openError
	}

	defer func() {
		result = errors.Join(result, socket.Close())
	}()

	if sendError := wanted.update(ctx, socket, nil); sendError != nil {
		return sendError
	}

	logger.Infof(LogPrefix, "Connected for %d symbols", len(wanted))
	group, parent := errgroup.WithContext(ctx)
	incoming := make(chan market.Event)
	group.Go(func() error {
		return readEvents(parent, socket, incoming)
	})

	group.Go(func() error {
		var refresh <-chan time.Time

		heartbeat := time.NewTicker(10 * time.Second)
		defer heartbeat.Stop()

		for {
			select {
			case <-parent.Done():
				return parent.Err()
			case event := <-incoming:
				if dispatchError := dispatch(parent, event, wanted, queue); dispatchError != nil {
					return dispatchError
				}
			case <-heartbeat.C:
				if sendError := socket.Send(parent, "heartbeat", nil); sendError != nil {
					return sendError
				}
			case <-changed:
				changed = nil
				refresh = time.After(250 * time.Millisecond)
			case <-refresh:
				refresh = nil
				next, subscription := worker.subscriptions()
				if updateError := next.update(parent, socket, wanted); updateError != nil {
					return updateError
				}

				wanted, changed = next, subscription
			}
		}
	})

	return group.Wait()
}

func readEvents(ctx context.Context, socket *market.Socket, incoming chan<- market.Event) error {
	for {
		event, readError := socket.Read(ctx)
		if readError != nil {
			return readError
		}

		select {
		case incoming <- event:
		case <-ctx.Done():
			return ctx.Err()
		}
	}
}

func dispatch(ctx context.Context, event market.Event, wanted symbols, queue chan<- stream.Tick) error {
	if event.Kind != "price" {
		if event.Status == "error" || len(event.Failed) > 0 {
			logger.Warnf(LogPrefix, "Provider reported %s with %d failed symbols", event.Kind, len(event.Failed))
		}

		return nil
	}

	price, minute, quoteError := event.Quote()
	if quoteError != nil {
		logger.Warnf(LogPrefix, "Skipping event: %v", quoteError)
		return nil
	}

	for _, symbol := range []string{event.Symbol, event.Symbol + ":" + event.Exchange} {
		if !wanted[symbol] {
			continue
		}

		tick := stream.Tick{
			Symbol:    symbol,
			Price:     price,
			Timestamp: event.Arrival,
			Minute:    minute,
		}

		select {
		case queue <- tick:
		case <-ctx.Done():
			return ctx.Err()
		}
	}

	return nil
}
