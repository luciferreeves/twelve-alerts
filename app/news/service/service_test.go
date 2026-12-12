package service

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	history "alerts/app/alerts/repository"
	market "alerts/app/market/service"
	"alerts/app/news"
	"alerts/app/rules"
	registry "alerts/app/rules/service"
	"alerts/config"
	"alerts/database"
)

func TestFreshReleases(t *testing.T) {
	var requests atomic.Int32
	var published time.Time
	feed := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		requests.Add(1)
		if request.URL.Path != "/press_releases" || request.URL.Query().Get("symbol") != "AAPL" {
			t.Errorf("unexpected feed request: %s", request.URL)
		}

		items := []news.Item{
			{ID: "second", Published: published, Title: "Second"},
			{ID: "first", Published: published, Title: "First"},
			{ID: "first", Published: published, Title: "Revised"},
			{ID: "old", Published: published.Add(-time.Hour)},
			{ID: "future", Published: published.Add(time.Hour)},
		}

		if encodeError := json.NewEncoder(writer).Encode(map[string]any{"press_releases": items}); encodeError != nil {
			t.Error(encodeError)
		}
	}))
	defer feed.Close()

	store, openError := database.Open(filepath.Join(t.TempDir(), "news.db"))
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
	active, restoreError := registry.Restore(ctx, store)
	if restoreError != nil {
		t.Fatal(restoreError)
	}

	users := []string{"first", "second"}
	for _, user := range users {
		definition := rules.Definition{
			Name:      "Company news",
			Symbols:   []string{"AAPL"},
			Condition: json.RawMessage(`{"news":{}}`),
		}

		if _, createError := active.Create(ctx, user, definition); createError != nil {
			t.Fatal(createError)
		}
	}
	published = time.Now().UTC()

	settings := config.Settings{
		RESTURL: feed.URL,
		APIKey:  t.Name(),
	}

	for range 2 {
		restored, restoreError := registry.Restore(ctx, store)
		if restoreError != nil {
			t.Fatal(restoreError)
		}

		service := Service{
			Registry: restored,
			Client:   market.New(settings, store),
			Store:    store,
		}

		plans, _ := restored.Watch()
		if refreshError := service.Check(ctx, "AAPL", plans); refreshError != nil {
			t.Fatal(refreshError)
		}
	}

	if requests.Load() != 1 {
		t.Fatalf("used %d requests instead of one shared page", requests.Load())
	}

	for _, user := range users {
		records, listError := history.List(ctx, store, user, time.Time{})
		if listError != nil {
			t.Fatal(listError)
		}

		if len(records) != 2 || records[0].ID == records[1].ID || !records[0].TriggeredAt.Equal(published) {
			t.Fatalf("expected one record per fresh item for %s: %+v", user, records)
		}
	}
}
