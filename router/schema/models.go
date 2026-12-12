package schema

import (
	"alerts/app/indicators"
	"alerts/app/rules"
)

func models() object {
	rule := object{
		"name":    text(),
		"symbols": list(object{"type": "string", "minLength": 1}, 1),
		"condition": object{
			"oneOf": []object{
				ref("Condition"),
				record(object{"news": record(object{})}),
			},
			"description": "Use news as the entire condition for one alert per fresh company press release. Keep intraday indicators separate from daily indicators and fundamentals.",
		},
	}

	creation := record(rule, "name")
	stored := object{
		"rule_id":   text(),
		"name":      rule["name"],
		"symbols":   rule["symbols"],
		"condition": rule["condition"],
	}

	return object{
		"Rule":       record(stored),
		"CreateRule": creation,
		"Created":    record(object{"rule_id": text()}),
		"Rules":      record(object{"rules": list(ref("Rule"), 0)}),
		"Condition":  condition(),
		"Operand":    operand(),
		"Indicator":  indicator(),
		"Alerts":     record(object{"alerts": list(ref("Alert"), 0)}),
		"Alert": record(object{
			"alert_id":     text(),
			"rule_id":      text(),
			"symbol":       text(),
			"triggered_at": timestamp(),
			"detected_at":  timestamp(),
			"values":       object{"type": "object"},
		}),
		"Backtest": record(object{"alerts": list(ref("HistoricalAlert"), 0)}),
		"HistoricalAlert": record(object{
			"symbol":       text(),
			"triggered_at": object{"type": "string", "format": "date"},
			"values":       object{"type": "object"},
		}),
		"Ticks": record(object{"ticks": list(ref("Tick"), 0)}),
		"Tick": record(object{
			"symbol":    object{"type": "string", "minLength": 1, "examples": []string{"EVAL:A"}},
			"price":     object{"type": "number"},
			"timestamp": timestamp(),
		}),
		"Accepted": record(object{"accepted": object{"type": "integer", "minimum": 0}}),
		"Error":    record(object{"error": text()}),
	}
}

func condition() object {
	group := list(ref("Condition"), 1)
	return object{
		"description": "Fire on each transition to true. A crossing needs both the previous and current values.",
		"oneOf": []object{
			record(object{"all": group}),
			record(object{"any": group}),
			record(object{
				"left":  ref("Operand"),
				"op":    object{"type": "string", "enum": rules.OperatorNames()},
				"right": ref("Operand"),
			}),
		},
	}
}

func operand() object {
	return object{
		"oneOf": []object{
			record(object{"value": object{"type": "number"}}),
			record(object{"price": record(object{})}),
			record(object{"indicator": ref("Indicator")}),
			record(object{"field": object{
				"type":        "string",
				"description": "An endpoint and dot-separated response path. Numeric segments are zero-based array indices.",
				"examples":    []string{"earnings.earnings.0.surprise_prc", "statistics.valuations_metrics.trailing_pe"},
			}}),
		},
	}
}

func indicator() object {
	return object{
		"type":     "object",
		"required": []string{"name", "interval"},
		"properties": object{
			"name":     object{"type": "string", "description": "Use a Twelve Data indicator name. Stream indicators use closed candles."},
			"interval": object{"type": "string", "enum": []string{indicators.Minute, indicators.FiveMinutes, indicators.Hour, indicators.Day}},
			"output":   object{"type": "string", "description": "Choose a response line. Defaults to the first line of the indicator."},
		},
		"additionalProperties": object{"type": []string{"string", "number", "boolean"}},
		"allOf":                indicatorRestrictions(),
		"examples": []object{
			{"name": "rsi", "time_period": 14, "interval": indicators.FiveMinutes},
			{"name": "macd", "interval": indicators.Day, "output": "macd_signal"},
		},
	}
}

func indicatorRestrictions() []object {
	restrictions := []object{
		{
			"if":   object{"properties": object{"interval": object{"const": indicators.Day}}},
			"else": object{"properties": object{"name": object{"enum": indicators.StreamNames()}}},
		},
	}

	for _, name := range indicators.MultiLineNames() {
		restrictions = append(restrictions, object{
			"if":   object{"properties": object{"name": object{"const": name}}},
			"then": object{"properties": object{"output": object{"enum": indicators.Lines(name)}}},
		})
	}

	return restrictions
}
