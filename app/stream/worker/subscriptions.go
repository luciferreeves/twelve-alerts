package worker

import (
	"context"
	"slices"

	market "alerts/app/market/service"
	"alerts/app/rules"
)

type symbols map[string]bool

func (worker *Worker) subscriptions() (symbols, <-chan struct{}) {
	plans, changed := worker.Engine.Registry.Watch()
	wanted := make(symbols)

	for _, plan := range plans {
		if !plan.Streams() {
			continue
		}

		for _, symbol := range plan.Symbols {
			if !rules.IsEvaluation(symbol) {
				wanted[symbol] = true
			}
		}
	}

	return wanted, changed
}

func (wanted symbols) difference(current symbols) []string {
	var changed []string

	for symbol := range wanted {
		if !current[symbol] {
			changed = append(changed, symbol)
		}
	}

	slices.Sort(changed)
	return changed
}

func (wanted symbols) update(ctx context.Context, socket *market.Socket, current symbols) error {
	if removed := current.difference(wanted); len(removed) > 0 {
		if sendError := socket.Send(ctx, "unsubscribe", removed); sendError != nil {
			return sendError
		}
	}

	if added := wanted.difference(current); len(added) > 0 {
		return socket.Send(ctx, "subscribe", added)
	}

	return nil
}
