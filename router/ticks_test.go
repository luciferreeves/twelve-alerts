package router

import (
	"fmt"
	"net/http"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const (
	createPath = "/users/one/rules"
	evalPath   = "/eval/ticks"
	threshold  = `{
  "name": "Above ten",
  "symbols": ["EVAL:A","EVAL:B"],
  "condition": {"left":{"price":{}},"op":"gt","right":{"value":10}}
 }`
)

func (server api) accept(t *testing.T, ticks ...string) {
	t.Helper()

	body := `{"ticks":[` + strings.Join(ticks, ",") + `]}`
	response := server.request(t, http.MethodPost, evalPath, body, http.StatusOK)
	expected := fmt.Sprintf(`{"accepted":%d}`, len(ticks))

	if response != expected {
		t.Fatalf("got %q, want %q", response, expected)
	}
}

func TestAtomicBatch(t *testing.T) {
	server := testAPI(t)
	server.request(t, http.MethodPost, createPath, threshold, http.StatusCreated)
	server.accept(t, `{"symbol":"EVAL:A","price":10,"timestamp":"2026-12-12T10:00:00Z"}`)

	rejected := `{"ticks":[
  {"symbol":"EVAL:B","price":12,"timestamp":"2026-12-12T11:00:00Z"},
  {"symbol":"EVAL:A","price":13,"timestamp":"2026-12-12T10:00:00.12Z"},
  {"symbol":"EVAL:A","price":8,"timestamp":"2026-12-12T10:00:00.11Z"}
 ]}`

	reason := server.request(t, http.MethodPost, evalPath, rejected, http.StatusBadRequest)
	if !strings.Contains(reason, "ticks[2]") || !strings.Contains(reason, "EVAL:A") {
		t.Fatalf("expected index and symbol, got %s", reason)
	}

	if alerts := server.alerts(t, "one", ""); len(alerts) != 0 {
		t.Fatalf("uncommitted alerts visible: %v", alerts)
	}

	server.accept(t,
		`{"symbol":"EVAL:A","price":11,"timestamp":"2026-12-12T10:00:00.001234567Z"}`,
		`{"symbol":"EVAL:B","price":12,"timestamp":"2026-12-12T10:00:00Z"}`,
	)

	records := server.alerts(t, "one", "")
	if len(records) != 2 || records[0].TriggeredAt.Nanosecond() != 1234567 {
		t.Fatalf("wrong trigger times or ordering: %+v", records)
	}

	for index, record := range records {
		since := "?since=" + record.DetectedAt.Format(time.RFC3339Nano)
		if got := len(server.alerts(t, "one", since)); got != len(records)-index {
			t.Fatalf("inclusive since returned %d alerts at %s", got, since)
		}
	}

	if alerts := server.alerts(t, "two", ""); len(alerts) != 0 {
		t.Fatal("another user could see these alerts")
	}
}

func TestRestart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "restart.db")
	before := openAPI(t, path)
	before.request(t, http.MethodPost, createPath, threshold, http.StatusCreated)

	before.accept(t, `{"symbol":"EVAL:A","price":11,"timestamp":"2026-12-12T10:00:01Z"}`)

	if closeError := before.close(); closeError != nil {
		t.Fatal(closeError)
	}

	after := openAPI(t, path)
	invalid := `{"ticks":[{"symbol":"EVAL:A","price":9,"timestamp":"2026-12-12T10:00:00Z"}]}`
	after.request(t, http.MethodPost, evalPath, invalid, http.StatusBadRequest)
	after.accept(t,
		`{"symbol":"EVAL:A","price":12,"timestamp":"2026-12-12T10:00:02Z"}`,
		`{"symbol":"EVAL:A","price":10,"timestamp":"2026-12-12T10:00:03Z"}`,
		`{"symbol":"EVAL:A","price":11,"timestamp":"2026-12-12T10:00:04Z"}`,
	)

	records := after.alerts(t, "one", "")
	if len(records) != 2 || records[0].TriggeredAt.Second() != 1 || records[1].TriggeredAt.Second() != 4 {
		t.Fatalf("lost or duplicate firing after restart: %+v", records)
	}
}

func TestInvalidBatches(t *testing.T) {
	server := testAPI(t)
	cases := []string{
		`{}`,
		`{"ticks":null}`,
		`{"ticks":[{"symbol":"EVAL:A","price":1}]}`,
		`{"ticks":[{"price":1,"timestamp":"2026-12-12T10:00:00Z"}]}`,
		`{"ticks":[{"symbol":"EVAL:A","timestamp":"2026-12-12T10:00:00Z"}]}`,
		`{"ticks":[]} {}`,
	}

	for _, body := range cases {
		result := server.request(t, http.MethodPost, evalPath, body, http.StatusBadRequest)
		if !strings.Contains(result, `"error"`) {
			t.Errorf("no error for %s", body)
		}
	}
}
