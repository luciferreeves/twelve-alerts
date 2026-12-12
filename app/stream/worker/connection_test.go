package worker

import (
	"testing"
	"time"

	market "alerts/app/market/service"
	"alerts/app/stream"
)

func TestDispatch(t *testing.T) {
	arrival := time.Date(2026, 12, 12, 15, 5, 43, 500000000, time.UTC)
	minute := arrival.Truncate(time.Minute)

	cases := []struct {
		name      string
		event     string
		symbol    string
		delivered bool
	}{
		{"subscribed quote", "price", "BTC/USD", true},
		{"unknown symbol", "price", "ETH/USD", false},
		{"status message", "subscribe-status", "BTC/USD", false},
		{"evaluation symbol", "price", "EVAL:A", false},
	}

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			event := market.Event{
				Kind:      test.event,
				Symbol:    test.symbol,
				Timestamp: minute.Unix(),
				Arrival:   arrival,
				Price:     "12.5",
			}

			queue := make(chan stream.Tick, 1)
			wanted := symbols{"BTC/USD": true}

			if dispatchError := dispatch(t.Context(), event, wanted, queue); dispatchError != nil {
				t.Fatal(dispatchError)
			}

			if (len(queue) == 1) != test.delivered {
				t.Fatalf("received %d quotes, expected delivery %t", len(queue), test.delivered)
			}

			if test.delivered {
				tick := <-queue
				if tick.Price != 12.5 || !tick.Timestamp.Equal(arrival) || !tick.Bucket().Equal(minute) {
					t.Fatalf("wrong event time, bucket or price: %+v", tick)
				}
			}
		})
	}
}
