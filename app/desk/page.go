package desk

import (
	"net/url"
	"strings"
	"time"

	"alerts/app/rules"
)

const PreviewSize = 5

type Page struct {
	User     string
	Section  string
	Cards    []Card
	Events   []Event
	Filter   string
	Search   string
	Error    string
	Count    int
	Revision string
	Updated  time.Time
}

func (page Page) Path() string {
	return "/desk/" + url.PathEscape(page.User)
}

func (page Page) ShowFilters() bool {
	return page.Section == "rules" || page.Count > PreviewSize ||
		page.Search != "" || page.Filter != "" && page.Filter != "All"
}

func (page Page) Link(section string) string {
	if section == "overview" {
		return page.Path()
	}

	return page.Path() + "?view=" + url.QueryEscape(section)
}

func (page Page) Initials() string {
	if strings.HasPrefix(page.User, "desk-") {
		return "TR"
	}
	text := []rune(strings.ToUpper(page.User))
	return string(text[:min(2, len(text))])
}

func (page Page) Display() string {
	if strings.HasPrefix(page.User, "desk-") {
		return "My workspace"
	}

	return page.User
}

type Card struct {
	*rules.Rule
	Summary  string
	Category string
	CanTest  bool
}

func (card Card) Title() string {
	if strings.TrimSpace(card.Name) == "" {
		return card.Summary
	}

	return card.Name
}

type Event struct {
	Title    string
	Rule     string
	Symbol   string
	Value    string
	Detail   string
	Time     time.Time
	Detected time.Time
}

type Shortcut struct {
	Code     string
	Title    string
	Subtitle string
	Symbol   string
}

var Shortcuts = []Shortcut{
	{"breakout", "Price breakout", "BTC/USD crosses a target", "BTC/USD"},
	{"oversold", "RSI oversold", "ETH/USD · 5 min RSI below 30", "ETH/USD"},
	{"earnings", "Earnings beat", "AAPL · Surprise above 5%", "AAPL"},
}

func (page Page) EventLimit() int {
	if page.Section == "activity" {
		return 200
	}

	return PreviewSize
}
