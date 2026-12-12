package router

import (
	"encoding/json"
	"net/http"
	"testing"
)

func TestMachineReadableContract(t *testing.T) {
	server := testAPI(t)
	response := server.request(t, http.MethodGet, "/openapi.json", "", http.StatusOK)
	var spec struct {
		Version    string                                `json:"openapi"`
		Paths      map[string]map[string]json.RawMessage `json:"paths"`
		Components struct {
			Schemas map[string]json.RawMessage `json:"schemas"`
		} `json:"components"`
	}

	if parseError := json.Unmarshal([]byte(response), &spec); parseError != nil {
		t.Fatal(parseError)
	}

	if spec.Version != "3.1.0" {
		t.Errorf("unexpected schema version %q", spec.Version)
	}

	cases := []struct {
		path   string
		method string
	}{
		{"/users/{user_id}/rules", "post"},
		{"/users/{user_id}/rules", "get"},
		{"/users/{user_id}/rules/{rule_id}", "delete"},
		{"/users/{user_id}/rules/{rule_id}/backtest", "get"},
		{"/users/{user_id}/alerts", "get"},
		{"/eval/ticks", "post"},
	}

	for _, test := range cases {
		if spec.Paths[test.path][test.method] == nil {
			t.Errorf("missing %s %s", test.method, test.path)
		}
	}

	for _, name := range []string{"CreateRule", "Condition", "Operand", "Indicator", "Alert", "Tick", "Error"} {
		if spec.Components.Schemas[name] == nil {
			t.Errorf("missing %s schema", name)
		}
	}
}
