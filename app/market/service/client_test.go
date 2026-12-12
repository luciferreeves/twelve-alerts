package service

import (
	"context"
	"errors"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"alerts/app/market"
	"alerts/config"
	"alerts/database"
)

type transport func(*http.Request) string

func (respond transport) RoundTrip(request *http.Request) (*http.Response, error) {
	return &http.Response{
		StatusCode: http.StatusOK,
		Body:       io.NopCloser(strings.NewReader(respond(request))),
	}, nil
}

func newClient(t *testing.T, respond transport) *Client {
	t.Helper()

	store, openError := database.Open(filepath.Join(t.TempDir(), "market.db"))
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

	settings := config.Settings{
		RESTURL: "https://provider.invalid",
		APIKey:  t.Name(),
	}

	client := New(settings, store)
	client.http.Transport = respond
	return client
}

func TestSharedEarnings(t *testing.T) {
	var requests atomic.Int32
	client := newClient(t, func(request *http.Request) string {
		requests.Add(1)
		if request.Header.Get("Authorization") != "apikey "+t.Name() || request.URL.Query().Has("apikey") {
			t.Error("provider key must travel in the authorization header")
		}

		return `{"earnings":[{"actual":"1.25"}]}`
	})

	paths := []string{"earnings.0.actual", "earnings.1.missing"}
	var group sync.WaitGroup

	for range 300 {
		group.Go(func() {
			fields, loadError := client.Fields(t.Context(), "TEST", "earnings", paths)
			if loadError != nil {
				t.Error(loadError)
				return
			}

			if len(fields) != 1 || fields["earnings.earnings.0.actual"] != 1.25 {
				t.Errorf("unexpected earnings fields: %v", fields)
			}
		})
	}

	group.Wait()

	if requests.Load() != 1 {
		t.Errorf("made %d calls, want one", requests.Load())
	}
}

func TestCreditLimit(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		client := newClient(t, func(request *http.Request) string {
			return `{"statistics":{}}`
		})

		budget := market.Budget{
			Minute: time.Now().Truncate(time.Minute).Unix(),
			Spent:  CreditsPerMinute - 1,
		}

		if saveError := client.store.Create(&budget).Error; saveError != nil {
			t.Fatal(saveError)
		}

		if _, fetchError := client.Fields(t.Context(), "A", "statistics", nil); fetchError != nil {
			t.Fatal(fetchError)
		}

		ctx, cancel := context.WithTimeout(t.Context(), time.Second)
		defer cancel()

		_, fetchError := client.Fields(ctx, "B", "statistics", nil)
		if !errors.Is(fetchError, context.DeadlineExceeded) {
			t.Fatalf("expected to wait for credits until cancellation, got %v", fetchError)
		}
	})
}

func TestSharedRequestSurvivesCancellation(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var calls atomic.Int32
		client := newClient(t, func(request *http.Request) string {
			if calls.Add(1) == 1 {
				<-request.Context().Done()
				return ""
			}

			return `{"earnings":[{"actual":2.5}]}`
		})

		owner, cancel := context.WithCancel(t.Context())
		defer cancel()

		fetch := func(ctx context.Context) error {
			paths := []string{"earnings.0.actual"}
			fields, fetchError := client.Fields(ctx, "TEST", "earnings", paths)
			if fetchError == nil && fields["earnings.earnings.0.actual"] != 2.5 {
				t.Errorf("unexpected result %v", fields)
			}

			return fetchError
		}

		first := make(chan error, 1)
		go func() {
			first <- fetch(owner)
		}()
		synctest.Wait()

		waiting := make(chan error, 10)
		for range cap(waiting) {
			go func() {
				waiting <- fetch(t.Context())
			}()
		}
		synctest.Wait()
		cancel()

		if fetchError := <-first; !errors.Is(fetchError, context.Canceled) {
			t.Fatalf("owner got %v, want cancellation", fetchError)
		}
		for range cap(waiting) {
			if fetchError := <-waiting; fetchError != nil {
				t.Errorf("waiting caller failed: %v", fetchError)
			}
		}

		if calls.Load() != 2 {
			t.Fatalf("got %d calls, want one canceled and one shared", calls.Load())
		}
	})
}

func TestMinuteBoundary(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var calls atomic.Int32
		client := newClient(t, func(request *http.Request) string {
			if calls.Add(1) == 1 {
				return `{"status":"error","code":429}`
			}

			return `{"earnings":[]}`
		})

		time.Sleep(18 * time.Second)
		expected := time.Now().Truncate(time.Minute).Add(time.Minute)

		if _, fetchError := client.Fields(t.Context(), "A", "earnings", nil); fetchError != nil {
			t.Fatal(fetchError)
		}

		if calls.Load() != 2 || !time.Now().Equal(expected) {
			t.Fatalf("got %d calls ending at %s, expected one retry at %s", calls.Load(), time.Now(), expected)
		}
	})
}
