package views

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"alerts/app/desk"
)

func join(values []string) string {
	return strings.Join(values, ", ")
}

func number(value int) string {
	return strconv.Itoa(value)
}

func child(path string, index int) string {
	return fmt.Sprintf("%s.%d", path, index)
}

func legend(chart desk.Market) string {
	encoded, encodeError := json.Marshal(chart.Points)
	if encodeError != nil {
		return "[]"
	}

	return string(encoded)
}

func view(page desk.Page, path string) string {
	return page.Path() + path + "?view=" + url.QueryEscape(page.Section)
}

func preset(page desk.Page, code string) string {
	return view(page, "/create") + "&preset=" + url.QueryEscape(code)
}

func ruleURL(page desk.Page, id string) string {
	return view(page, "/rules/"+url.PathEscape(id))
}

func initial(symbol string) string {
	letters := []rune(symbol)
	return string(letters[:min(1, len(letters))])
}

func active(selected bool) string {
	if selected {
		return "selected"
	}
	return ""
}

func defaultPeriod(name string) string {
	switch name {
	case "rsi":
		return "14"
	case "bbands":
		return "20"
	default:
		return "9"
	}
}
