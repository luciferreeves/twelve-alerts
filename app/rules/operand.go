package rules

import (
	"encoding/json"
	"errors"
	"regexp"
	"strings"

	"alerts/app/indicators"
)

const Price = "price"

var endpoint = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9_-]*(/[a-zA-Z0-9_-]+)*$`)

func emptyObject(raw json.RawMessage) bool {
	var contents map[string]json.RawMessage
	return json.Unmarshal(raw, &contents) == nil && contents != nil && len(contents) == 0
}

func (plan *Plan) operand(raw json.RawMessage) (Operand, error) {
	var input map[string]json.RawMessage
	if parseError := json.Unmarshal(raw, &input); parseError != nil || len(input) != 1 {
		return Operand{}, errors.New("provide exactly one price, value, field or indicator")
	}

	if price, exists := input[Price]; exists {
		if !emptyObject(price) {
			return Operand{}, errors.New("price must be an empty object")
		}

		return Reference(Price), nil
	}

	if value, exists := input["value"]; exists {
		var number *float64
		if parseError := json.Unmarshal(value, &number); parseError != nil || number == nil {
			return Operand{}, errors.New("value must be a number")
		}

		return Constant(*number), nil
	}

	if field, exists := input["field"]; exists {
		return plan.field(field)
	}

	if indicator, exists := input["indicator"]; exists {
		definition, parseError := indicators.Parse(indicator)
		if parseError != nil {
			return Operand{}, parseError
		}

		plan.Indicators[definition.Key] = definition
		return Reference(definition.Key), nil
	}

	return Operand{}, errors.New("unknown operand, use price, value, field or indicator")
}

func (plan *Plan) field(raw json.RawMessage) (Operand, error) {
	var path string
	if parseError := json.Unmarshal(raw, &path); parseError != nil {
		return Operand{}, errors.New("field must be a string")
	}

	source, rest, found := strings.Cut(path, ".")
	if !found || !endpoint.MatchString(source) || strings.HasSuffix(path, ".") || strings.Contains(path, "..") {
		return Operand{}, errors.New("field must contain an endpoint and a dot-separated path")
	}

	plan.Fields[source] = append(plan.Fields[source], rest)
	return Reference(path), nil
}
