package desk

import (
	"encoding/json"
	"fmt"
	"strings"

	"alerts/app/rules"
)

type Draft struct {
	Page
	Name    string
	Symbols string
	Root    Node
	News    bool
}

func Comparison() Node {
	return Node{
		Left:  Argument{"price": map[string]any{}},
		Op:    rules.GreaterThan,
		Right: Argument{"value": ""},
	}
}

func NewDraft(page Page, preset, symbol, price string) Draft {
	node := Comparison()
	draft := Draft{
		Page:    page,
		Symbols: symbol,
	}

	switch preset {
	case "breakout":
		draft.Symbols = "BTC/USD"
		draft.Name = "Bitcoin breakout"
		node.Op = rules.CrossesAbove
	case "oversold":
		draft.Name = "Ethereum oversold"
		draft.Symbols = "ETH/USD"
		node.Left = Argument{"indicator": Argument{"name": "rsi", "interval": "5min", "time_period": 14}}
		node.Op = rules.LessThan
		node.Right = Argument{"value": 30}
	case "earnings":
		draft.Name = "Apple earnings beat"
		draft.Symbols = "AAPL"
		node.Left = Argument{"field": "earnings.earnings.0.surprise_prc"}
		node.Right = Argument{"value": 5}
	case "news":
		draft.News = true
	}

	if price != "" && node.Left.Kind() == "price" {
		node.Right = Argument{"value": price}
	}
	draft.Root = Node{All: []Node{node}}
	return draft
}

func (node Node) Children() []Node {
	if node.Any != nil {
		return node.Any
	}
	return node.All
}

func Symbols(text string) []string {
	return strings.FieldsFunc(text, func(value rune) bool {
		return value == ',' || value == ' ' || value == '\n' || value == '\t'
	})
}

func (draft Draft) Definition() (rules.Definition, error) {
	name := strings.TrimSpace(draft.Name)
	instruments := Symbols(strings.TrimSpace(draft.Symbols))
	condition := draft.Root

	if len(condition.Children()) == 1 {
		condition = condition.Children()[0]
	}

	if name == "" && len(instruments) > 0 {
		name = instruments[0] + " · " + condition.Description()
		if draft.News {
			name = instruments[0] + " · Company news"
		}
	}

	encoded, encodeError := json.Marshal(condition)
	if encodeError != nil {
		return rules.Definition{}, fmt.Errorf("encode alert condition: %w", encodeError)
	}

	if draft.News {
		encoded = []byte(`{"news":{}}`)
	}

	return rules.Definition{
		Name:      name,
		Symbols:   instruments,
		Condition: encoded,
	}, nil
}
