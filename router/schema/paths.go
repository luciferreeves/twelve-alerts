package schema

import "net/http"

func paths() object {
	user := parameter("user_id", "path", text())
	rule := parameter("rule_id", "path", text())
	since := parameter("since", "query", timestamp())
	days := parameter("days", "query", object{
		"type":    "integer",
		"minimum": 1,
		"default": 30,
	})

	return object{
		"/users/{user_id}/rules": object{
			"parameters": []object{user},
			"post":       operation("createRule", "Create a rule for one or more instruments", "CreateRule", "201", "Created"),
			"get":        operation("listRules", "List active rules for this user", "", "200", "Rules"),
		},
		"/users/{user_id}/rules/{rule_id}": object{
			"parameters": []object{user, rule},
			"delete":     operation("deleteRule", "Remove a rule while preserving its alert history", "", "204", ""),
		},
		"/users/{user_id}/alerts": object{
			"parameters": []object{user, since},
			"get":        operation("listAlerts", "List alerts from the inclusive detection time, oldest first", "", "200", "Alerts"),
		},
		"/users/{user_id}/rules/{rule_id}/backtest": object{
			"parameters": []object{user, rule, days},
			"get":        operation("backtest", "Replay a daily or price-only rule over closed trading days", "", "200", "Backtest"),
		},
		"/eval/ticks": object{
			"post": operation("feedTicks", "Process an atomic batch in timestamp order per symbol. EVAL: symbols have no provider history.", "Ticks", "200", "Accepted"),
		},
	}
}

func parameter(name, location string, value object) object {
	return object{
		"name":     name,
		"in":       location,
		"required": location == "path",
		"schema":   value,
	}
}

func content(model string) object {
	return object{
		"application/json": object{
			"schema": ref(model),
		},
	}
}

func operation(id, summary, input, code, output string) object {
	success := object{"description": "Success"}
	if output != "" {
		success["content"] = content(output)
	}

	result := object{
		"operationId": id,
		"summary":     summary,
		"responses": object{
			code: success,
			"400": object{
				"description": http.StatusText(http.StatusBadRequest),
				"content":     content("Error"),
			},
			"default": object{
				"description": "Request failed",
				"content":     content("Error"),
			},
		},
	}

	if input != "" {
		result["requestBody"] = object{
			"required": true,
			"content":  content(input),
		}
	}

	return result
}
