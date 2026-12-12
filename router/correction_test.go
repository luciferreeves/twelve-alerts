package router

import (
	"net/http"
	"testing"
	"time"

	"alerts/app/stream"
)

func TestCorrectionRevisesHistoryWithoutATick(t *testing.T) {
	server := testAPI(t)
	rule := `{
        "name":"Corrected close",
        "symbols":["BTC/USD"],
        "condition":{"any":[
            {"left":{"price":{}},"op":"gt","right":{"value":20}},
            {"left":{"indicator":{"name":"sma","interval":"1min","time_period":2}},"op":"gt","right":{"value":10}}
        ]}
    }`
	server.request(t, http.MethodPost, createPath, rule, http.StatusCreated)

	start := time.Date(2026, 1, 10, 10, 0, 0, 0, time.UTC)
	tick := func(minute, price, arrival int) stream.Tick {
		return stream.Tick{
			Symbol:    "BTC/USD",
			Price:     float64(price),
			Minute:    start.Add(time.Duration(minute) * time.Minute),
			Timestamp: start.Add(time.Duration(arrival) * time.Second),
		}
	}

	quotes := []stream.Tick{
		tick(0, 2, 1),
		tick(1, 4, 63),
		tick(0, 22, 70),
	}
	if processError := server.engine.Process(t.Context(), quotes); processError != nil {
		t.Fatal(processError)
	}

	if records := server.alerts(t, "one", ""); len(records) != 0 {
		t.Fatalf("correction treated as a quote: %v", records)
	}

	next := tick(2, 5, 128)
	if processError := server.engine.Process(t.Context(), []stream.Tick{next}); processError != nil {
		t.Fatal(processError)
	}

	records := server.alerts(t, "one", "")
	if len(records) != 1 || !records[0].TriggeredAt.Equal(next.Timestamp) {
		t.Fatalf("expected one firing at the next arrival: %+v", records)
	}
}
