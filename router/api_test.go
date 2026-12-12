package router

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"alerts/app/alerts"
	daily "alerts/app/daily/service"
	registry "alerts/app/rules/service"
	stream "alerts/app/stream/service"
	"alerts/database"
)

type api struct {
	engine  *stream.Engine
	handler http.Handler
	close   func() error
}

func openAPI(t *testing.T, path string) api {
	t.Helper()

	store, openError := database.Open(path)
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

	rules, restoreError := registry.Restore(t.Context(), store)
	if restoreError != nil {
		t.Fatal(restoreError)
	}

	engine := &stream.Engine{
		Store:    store,
		Registry: rules,
	}

	return api{
		engine:  engine,
		handler: Initialize(engine, daily.Service{}),
		close:   handle.Close,
	}
}

func (server api) request(t *testing.T, method, path, body string, status int) string {
	t.Helper()

	request := httptest.NewRequestWithContext(t.Context(), method, path, strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	server.handler.ServeHTTP(response, request)

	if response.Code != status {
		t.Fatalf("%s %s returned %d, want %d: %s", method, path, response.Code, status, response.Body.String())
	}

	return response.Body.String()
}

func (server api) alerts(t *testing.T, user, query string) []alerts.Alert {
	t.Helper()

	path := "/users/" + user + "/alerts" + query
	body := server.request(t, http.MethodGet, path, "", http.StatusOK)
	var response struct {
		Alerts []alerts.Alert `json:"alerts"`
	}

	if decodeError := json.Unmarshal([]byte(body), &response); decodeError != nil {
		t.Fatal(decodeError)
	}

	if response.Alerts == nil {
		t.Fatal("expected an alerts array")
	}

	return response.Alerts
}

func testAPI(t *testing.T) api {
	t.Helper()
	return openAPI(t, filepath.Join(t.TempDir(), "engine.db"))
}
