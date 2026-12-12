package service

import (
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"alerts/app/desk"
)

type form struct {
	url.Values
	action string
	target string
}

func Draft(page desk.Page, values url.Values) (desk.Draft, error) {
	action, target, _ := strings.Cut(values.Get("action"), ":")
	data := form{
		Values: values,
		action: action,
		target: target,
	}

	draft := desk.Draft{
		Page:    page,
		Name:    values.Get("name"),
		Symbols: values.Get("symbols"),
		News:    values.Get("type") == "news",
	}

	if draft.News || values.Get("root.count") == "" {
		draft.Root = desk.Node{All: []desk.Node{desk.Comparison()}}
		return draft, nil
	}

	root, parseError := data.group("root")
	draft.Root = root
	return draft, parseError
}

func (data form) group(path string) (desk.Node, error) {
	length, parseError := strconv.Atoi(data.Get(path + ".count"))
	if parseError != nil || length < 1 || length > len(data.Values) {
		return desk.Node{}, errors.New("invalid condition group")
	}

	var children []desk.Node
	for index := range length {
		key := fmt.Sprintf("%s.%d", path, index)
		if data.action == "remove" && data.target == key {
			continue
		}

		var node desk.Node
		if data.Has(key + ".count") {
			child, childError := data.group(key)
			if childError != nil {
				return desk.Node{}, childError
			}

			node = child
		} else {
			node = desk.Node{
				Left:  data.argument(key + ".left"),
				Op:    data.Get(key + ".op"),
				Right: data.argument(key + ".right"),
			}
		}

		children = append(children, node)
	}

	if path == data.target {
		switch data.action {
		case "add":
			children = append(children, desk.Comparison())
		case "group":
			children = append(children, desk.Node{Any: []desk.Node{desk.Comparison(), desk.Comparison()}})
		}
	}

	if len(children) == 0 {
		children = append(children, desk.Comparison())
	}

	if data.Get(path+".mode") == "any" {
		return desk.Node{Any: children}, nil
	}

	return desk.Node{All: children}, nil
}

func (data form) argument(key string) desk.Argument {
	switch data.Get(key + ".kind") {
	case "indicator":
		settings := desk.Argument{
			"name":     data.Get(key + ".indicator"),
			"interval": data.Get(key + ".interval"),
		}

		if settings.Text("name") == "" {
			settings["name"] = "rsi"
		}
		if settings.Text("interval") == "" {
			settings["interval"] = "5min"
		}

		if data.Get(key+".previous") == settings.Text("name") {
			for _, field := range []string{"time_period", "fast_period", "slow_period", "signal_period", "sd", "output"} {
				if value := data.Get(key + "." + field); value != "" {
					settings[field] = numeric(value)
				}
			}
		}

		return desk.Argument{"indicator": settings}
	case "field":
		return desk.Argument{"field": strings.TrimSpace(data.Get(key + ".field"))}
	case "value":
		return desk.Argument{"value": numeric(data.Get(key + ".value"))}
	default:
		return desk.Argument{"price": map[string]any{}}
	}
}

func numeric(text string) any {
	value, parseError := strconv.ParseFloat(text, 64)
	if parseError != nil {
		return text
	}

	return value
}
