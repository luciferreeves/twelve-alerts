package router

import (
	"fmt"
	"net/http"
	"path/filepath"
	"testing"
	"time"
)

func quote(at time.Time, price int) string {
	return fmt.Sprintf(`{"symbol":"EVAL:A","timestamp":"%s","price":%d}`, at.Format(time.RFC3339Nano), price)
}

func TestClosedCandles(t *testing.T) {
	cases := []struct {
		interval string
		length   time.Duration
	}{
		{"1min", time.Minute},
		{"5min", 5 * time.Minute},
		{"1h", time.Hour},
	}

	for _, test := range cases {
		t.Run(test.interval, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "candles.db")
			server := openAPI(t, path)
			rule := fmt.Sprintf(`{
                "name": "Rising average",
                "symbols": ["EVAL:A"],
                "condition": {
                    "left": {"indicator": {"name":"sma","interval":"%s","time_period":2}},
                    "op": "crosses_above",
                    "right": {"value":10}
                }
            }`, test.interval)

			server.request(t, http.MethodPost, createPath, rule, http.StatusCreated)
			start := time.Date(2026, 1, 10, 10, 0, 0, 0, time.UTC)
			at := func(bucket int) time.Time {
				return start.Add(time.Duration(bucket)*test.length + 125*time.Millisecond)
			}

			server.accept(t,
				quote(at(0), 20),
				quote(at(0).Add(time.Second), 8),
				quote(at(1), 12),
				quote(at(7), 16),
			)

			if records := server.alerts(t, "one", ""); len(records) > 0 {
				t.Fatalf("fired on a gap or an open candle: %v", records)
			}

			if closeError := server.close(); closeError != nil {
				t.Fatal(closeError)
			}

			server = openAPI(t, path)
			server.accept(t,
				quote(at(8), 3),
				quote(at(8).Add(time.Second), 4),
				quote(at(9), 19),
				quote(at(10), 21),
			)

			records := server.alerts(t, "one", "")
			if len(records) != 2 || !records[0].TriggeredAt.Equal(at(8)) || !records[1].TriggeredAt.Equal(at(10)) {
				t.Fatalf("wrong crossover events: %+v", records)
			}
		})
	}
}

func TestCrossingExpiresOnNextTick(t *testing.T) {
	server := testAPI(t)
	rule := `{
        "name": "Price confirmed by RSI",
        "symbols": ["EVAL:A"],
        "condition": {"all": [
            {"left":{"price":{}},"op":"gt","right":{"value":5}},
            {"left":{"indicator":{"name":"rsi","interval":"1min","time_period":2}},"op":"crosses_above","right":{"value":50}}
        ]}
    }`
	server.request(t, http.MethodPost, createPath, rule, http.StatusCreated)

	start := time.Date(2026, 1, 10, 10, 0, 0, 0, time.UTC)
	server.accept(t,
		quote(start, 10),
		quote(start.Add(time.Minute), 9),
		quote(start.Add(2*time.Minute), 8),
		quote(start.Add(3*time.Minute), 12),
		quote(start.Add(4*time.Minute), 4),
		quote(start.Add(4*time.Minute+time.Second), 20),
	)

	if records := server.alerts(t, "one", ""); len(records) != 0 {
		t.Fatalf("crossing persisted past its closing tick: %v", records)
	}
}

func TestIndicatorRollback(t *testing.T) {
	server := testAPI(t)

	rule := `{
        "name": "Warmed average",
        "symbols": ["EVAL:A"],
        "condition": {
            "left":{"indicator":{"name":"sma","interval":"1min","time_period":2}},
            "op":"gt","right":{"value":5}
        }
    }`
	server.request(t, http.MethodPost, createPath, rule, http.StatusCreated)
	start := time.Date(2026, 1, 10, 10, 0, 0, 0, time.UTC)
	server.accept(t, quote(start, 8))
	invalid := fmt.Sprintf(`{"ticks":[%s,%s,%s]}`,
		quote(start.Add(time.Minute), 8),
		quote(start.Add(2*time.Minute), 8),
		quote(start, 0),
	)

	server.request(t, http.MethodPost, evalPath, invalid, http.StatusBadRequest)
	server.accept(t, quote(start.Add(4*time.Minute), 8))
	if records := server.alerts(t, "one", ""); len(records) != 0 {
		t.Fatalf("aborted batch changed candle history: %v", records)
	}

	server.accept(t, quote(start.Add(5*time.Minute), 8))
	if records := server.alerts(t, "one", ""); len(records) != 1 {
		t.Fatalf("missing firing after two actual closes: %v", records)
	}
}
