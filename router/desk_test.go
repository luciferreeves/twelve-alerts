package router

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestWorkspace(t *testing.T) {
	server := testAPI(t)
	page := server.request(t, http.MethodGet, "/desk/one", "", http.StatusOK)

	for _, token := range []string{"Market overview", "New rule", "/assets/htmx.js", "Active rules", "Recent alerts"} {
		if !strings.Contains(page, token) {
			t.Errorf("page is missing %q", token)
		}
	}

	form := url.Values{
		"type":               {"condition"},
		"name":               {"<script>alert(1)</script>"},
		"symbols":            {"EVAL:A"},
		"root.count":         {"1"},
		"root.mode":          {"all"},
		"root.0.left.kind":   {"price"},
		"root.0.op":          {"gt"},
		"root.0.right.kind":  {"value"},
		"root.0.right.value": {"10"},
	}

	request := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/desk/one/save", strings.NewReader(form.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.Header.Set("HX-Request", "true")
	response := httptest.NewRecorder()
	server.handler.ServeHTTP(response, request)
	fragment := response.Body.String()

	if response.Code != http.StatusOK || response.Header().Get("HX-Retarget") != "#workspace" || strings.Contains(fragment, "<html") || strings.Contains(fragment, form.Get("name")) {
		t.Fatalf("expected an escaped workspace fragment, got status %d", response.Code)
	}

	saved := server.request(t, http.MethodGet, createPath, "", http.StatusOK)
	if !strings.Contains(saved, "EVAL:A") {
		t.Fatalf("UI rule missing from API: %s", saved)
	}

	server.accept(t, `{"symbol":"EVAL:A","price":11,"timestamp":"2026-12-12T10:00:00Z"}`)
	activity := server.request(t, http.MethodGet, "/desk/one/activity", "", http.StatusOK)
	if !strings.Contains(activity, "11.00") || strings.Contains(activity, form.Get("name")) {
		t.Errorf("missing or unsafe alert: %s", activity)
	}
}
