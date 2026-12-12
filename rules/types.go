package rules

import (
	"encoding/json"

	"alerts/indicators"
	"alerts/models"
)

type Plan struct {
	*models.Rule
	Test       Condition
	Indicators map[string]indicators.Definition
	Fields     map[string][]string
	Daily      bool
	News       bool
}

type expression struct {
	All      []expression    `json:"all"`
	Any      []expression    `json:"any"`
	Left     json.RawMessage `json:"left"`
	Operator string          `json:"op"`
	Right    json.RawMessage `json:"right"`
	News     json.RawMessage `json:"news"`
}
