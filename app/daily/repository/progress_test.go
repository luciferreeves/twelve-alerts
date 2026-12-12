package repository

import (
	"path/filepath"
	"testing"
	"time"

	"alerts/app/alerts"
	history "alerts/app/alerts/repository"
	"alerts/app/daily"
	"alerts/database"
)

func TestSameCloseIsSavedOnce(t *testing.T) {
	store, openError := database.Open(filepath.Join(t.TempDir(), "daily.db"))
	if openError != nil {
		t.Fatal(openError)
	}

	handle, poolError := store.DB()
	if poolError != nil {
		t.Fatal(poolError)
	}
	t.Cleanup(func() {
		if closeError := handle.Close(); closeError != nil {
			t.Error(closeError)
		}
	})

	ctx := t.Context()
	state := daily.Progress{
		RuleID:   "rule",
		Symbol:   "AAPL",
		ClosedAt: time.Now().UTC(),
		Active:   true,
	}

	for _, identifier := range []string{"first", "replayed"} {
		record := alerts.Alert{
			ID:          identifier,
			UserID:      "user",
			RuleID:      state.RuleID,
			Symbol:      state.Symbol,
			TriggeredAt: state.ClosedAt,
			DetectedAt:  time.Now().UTC(),
		}

		if saveError := Save(ctx, store, state, []alerts.Alert{record}); saveError != nil {
			t.Fatal(saveError)
		}
	}

	states, loadError := Load(ctx, store, state.Symbol)
	if loadError != nil {
		t.Fatal(loadError)
	}

	records, listError := history.List(ctx, store, "user", time.Time{})
	if listError != nil {
		t.Fatal(listError)
	}

	if !states[state.RuleID].Active || len(records) != 1 || records[0].ID != "first" {
		t.Fatalf("replayed a close: %v, %v", states, records)
	}
}
