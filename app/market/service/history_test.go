package service

import (
	"net/http"
	"testing"
	"time"

	"alerts/app/indicators"
)

func TestHistory(t *testing.T) {
	for _, test := range []struct {
		interval string
		values   string
		valid    bool
	}{
		{indicators.Minute, `[{"datetime":"2026-06-12 10:01:00","close":"11"},{"datetime":"2026-06-12 10:00:00","open":"9","close":"10"}]`, true},
		{indicators.Day, `[{"datetime":"2026-06-12","close":11},{"datetime":"2026-06-11","open":9,"close":10}]`, true},
		{indicators.Hour, `[{"datetime":"bad","close":"123"}]`, false},
		{indicators.Day, `[{"datetime":"2026-06-12","close":null}]`, false},
	} {
		t.Run(test.interval, func(t *testing.T) {
			client := newClient(t, func(request *http.Request) string {
				parameters := request.URL.Query()
				if parameters.Get("interval") != test.interval || parameters.Get("order") != "desc" || parameters.Get("timezone") != "UTC" {
					t.Errorf("unexpected request %v", parameters)
				}

				return `{"values":` + test.values + `}`
			})

			bars, fetchError := client.History(t.Context(), "TEST", test.interval, 2, After(time.Minute))
			if !test.valid {
				if fetchError == nil {
					t.Fatal("invalid candle accepted")
				}
				return
			}

			if fetchError != nil {
				t.Fatal(fetchError)
			}

			if len(bars) != 2 || !bars[0].Time.Before(bars[1].Time) || bars[0].Open != 9 || bars[0].Close != 10 || bars[1].High != 11 || bars[1].Low != 11 {
				t.Fatalf("unexpected candles: %+v", bars)
			}
		})
	}
}
