package desk

import (
	"encoding/json"
	"fmt"
	"strings"

	"alerts/app/rules"
)

type Node struct {
	All   []Node         `json:"all,omitempty"`
	Any   []Node         `json:"any,omitempty"`
	Left  Argument       `json:"left,omitempty"`
	Op    string         `json:"op,omitempty"`
	Right Argument       `json:"right,omitempty"`
	News  map[string]any `json:"news,omitempty"`
}

type Argument map[string]any

type Choice struct {
	Key  string
	Name string
}

var Operators = []Choice{
	{rules.GreaterThan, "is above"},
	{rules.LessThan, "is below"},
	{rules.GreaterThanOrEqual, "is at least"},
	{rules.LessThanOrEqual, "is at most"},
	{rules.CrossesAbove, "crosses above"},
	{rules.CrossesBelow, "crosses below"},
}

var Inputs = []Choice{
	{"price", "Price"},
	{"value", "Number"},
	{"indicator", "Indicator"},
	{"field", "Fundamental"},
}

var Indicators = []Choice{
	{"rsi", "RSI"},
	{"sma", "SMA"},
	{"ema", "EMA"},
	{"macd", "MACD"},
	{"bbands", "Bollinger bands"},
	{"roc", "Rate of change"},
}

var Intervals = []Choice{
	{"1min", "1 minute"},
	{"5min", "5 minutes"},
	{"1h", "1 hour"},
	{"1day", "Daily"},
}

func (argument Argument) Kind() string {
	for key := range argument {
		return key
	}

	return ""
}

func (argument Argument) Text(key string) string {
	if value, exists := argument[key]; exists {
		return fmt.Sprint(value)
	}

	return ""
}

func (argument Argument) Indicator() Argument {
	switch details := argument["indicator"].(type) {
	case map[string]any:
		return details
	case Argument:
		return details
	default:
		return nil
	}
}

func (argument Argument) Label() string {
	switch argument.Kind() {
	case "value":
		return argument.Text("value")
	case "indicator":
		settings := argument.Indicator()
		label := strings.ToUpper(settings.Text("name"))
		if period := settings.Text("time_period"); period != "" {
			label += "(" + period + ")"
		}
		if output := settings.Text("output"); output != "" {
			label += " " + strings.ReplaceAll(output, "_", " ")
		}

		return label + " · " + settings.Text("interval")
	case "field":
		path := strings.Split(argument.Text("field"), ".")
		return strings.ReplaceAll(path[len(path)-1], "_", " ")
	default:
		return "Price"
	}
}

func (node Node) Description() string {
	if node.News != nil {
		return "New company announcement"
	}

	if node.Op != "" {
		for _, operator := range Operators {
			if operator.Key == node.Op {
				return node.Left.Label() + " " + operator.Name + " " + node.Right.Label()
			}
		}
	}

	children, separator := node.All, " and "
	if len(node.Any) > 0 {
		children, separator = node.Any, " or "
	}

	parts := make([]string, 0, len(children))
	for _, child := range children {
		text := child.Description()
		if child.Op == "" && len(children) > 1 {
			text = "(" + text + ")"
		}
		parts = append(parts, text)
	}

	return strings.Join(parts, separator)
}

func Describe(plan *rules.Plan) (Card, error) {
	var node Node
	if parseError := json.Unmarshal(plan.Condition, &node); parseError != nil {
		return Card{}, fmt.Errorf("read rule condition: %w", parseError)
	}

	category := "Stream"
	if plan.News {
		category = "News"
	} else if plan.Daily {
		category = "Daily"
	}

	return Card{
		Rule:     plan.Rule,
		Summary:  node.Description(),
		Category: category,
		CanTest:  plan.CanBacktest(),
	}, nil
}
