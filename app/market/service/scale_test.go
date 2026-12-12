package service

import (
	"fmt"
	"net/http"
	"testing"
	"testing/synctest"
	"time"
)

func TestThousandsOfInstruments(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		calls := make(map[time.Time]int)
		client := newClient(t, func(request *http.Request) string {
			minute := time.Now().Truncate(time.Minute)
			calls[minute]++
			return `{"earnings":[{"actual":"2.25"}]}`
		})

		const instruments = 2000
		for index := range instruments {
			symbol := fmt.Sprintf("S%d", index)
			if _, loadError := client.Fields(t.Context(), symbol, "earnings", nil); loadError != nil {
				t.Fatal(loadError)
			}
		}

		total := 0
		for minute, count := range calls {
			if count > CreditsPerMinute {
				t.Errorf("used %d credits at %s", count, minute)
			}
			total += count
		}

		if total != instruments || len(calls) != 4 {
			t.Fatalf("made %d requests in %d minutes", total, len(calls))
		}
	})
}
