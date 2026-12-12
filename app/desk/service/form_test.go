package service

import (
	"net/url"
	"testing"

	"alerts/app/desk"
	"alerts/app/rules"
)

func TestGroupEdits(t *testing.T) {
	values := url.Values{
		"type":                    {"condition"},
		"symbols":                 {"AAPL, ETH/USD"},
		"root.count":              {"1"},
		"root.mode":               {"any"},
		"root.0.left.kind":        {"indicator"},
		"root.0.left.indicator":   {"rsi"},
		"root.0.left.previous":    {"rsi"},
		"root.0.left.time_period": {"20"},
		"root.0.left.interval":    {"5min"},
		"root.0.op":               {"lt"},
		"root.0.right.kind":       {"value"},
		"root.0.right.value":      {"35"},
	}

	for _, action := range []string{"add:root", "group:root", ""} {
		t.Run(action, func(t *testing.T) {
			values.Set("action", action)
			draft, parseError := Draft(desk.Page{}, values)
			if parseError != nil {
				t.Fatal(parseError)
			}

			if draft.Root.Any[0].Left.Indicator().Text("time_period") != "20" {
				t.Fatal("editing a group lost indicator settings")
			}

			if action != "" {
				if len(draft.Root.Any) != 2 {
					t.Fatalf("failed to append %q", action)
				}
				return
			}

			definition, buildError := draft.Definition()
			if buildError != nil {
				t.Fatal(buildError)
			}

			if _, compileError := rules.Compile(&rules.Rule{Definition: definition}); compileError != nil {
				t.Fatal(compileError)
			}
		})
	}
}
