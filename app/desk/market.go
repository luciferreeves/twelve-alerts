package desk

import (
	"fmt"
	"math"
	"net/url"
	"strconv"
	"strings"

	"alerts/app/market"
)

var Ranges = []string{"1D", "1W", "1M", "3M", "1Y"}

type Selection struct {
	Symbol  string
	Span    string
	Candles bool
}

func (selection Selection) URL(symbol, span string, candles bool) string {
	query := url.Values{
		"symbol": {symbol},
		"range":  {span},
	}

	if candles {
		query.Set("style", "candles")
	}

	return "/market?" + query.Encode()
}

func (selection Selection) Current() string {
	return selection.URL(selection.Symbol, selection.Span, selection.Candles)
}

type Quote struct {
	Symbol  string
	Points  []market.Bar
	Latest  float64
	Change  float64
	Percent float64
	Line    string
}

func (quote Quote) Direction() string {
	if quote.Change < 0 {
		return "negative"
	}

	return "positive"
}

func (quote Quote) Delta() string {
	return fmt.Sprintf("%+.2f%%", quote.Percent)
}

func (quote Quote) ChangeLabel() string {
	sign := "+"
	if quote.Change < 0 {
		sign = "−"
	}

	return sign + Price(math.Abs(quote.Change))
}

func Price(value float64) string {
	precision := 2
	if math.Abs(value) < 10 {
		precision = 4
	}
	if math.Abs(value) < 0.01 {
		precision = 6
	}

	digits := strconv.FormatFloat(math.Abs(value), 'f', precision, 64)
	integer, fraction, _ := strings.Cut(digits, ".")
	for index := len(integer) - 3; index > 0; index -= 3 {
		integer = integer[:index] + "," + integer[index:]
	}

	if value < 0 {
		integer = "-" + integer
	}

	return integer + "." + fraction
}

type Market struct {
	Selection
	Quote
	List    []Quote
	Enabled bool
}

func (chart Market) Timestamp() string {
	if len(chart.Points) == 0 {
		return ""
	}

	latest := chart.Points[len(chart.Points)-1].Time
	if chart.Span == "1D" || chart.Span == "1W" {
		return latest.Format("2 Jan, 15:04 UTC")
	}

	return latest.Format("2 Jan 2006")
}

var Names = map[string]string{
	"BTC/USD": "Bitcoin",
	"ETH/USD": "Ethereum",
	"SOL/USD": "Solana",
	"EUR/USD": "Euro / US dollar",
	"USD/JPY": "US dollar / Yen",
	"GBP/USD": "British pound",
	"AAPL":    "Apple",
	"TSLA":    "Tesla",
	"MSFT":    "Microsoft",
	"NVDA":    "NVIDIA",
	"SPY":     "S&P 500 ETF",
	"XAU/USD": "Gold",
}

func Instrument(symbol string) string {
	if name, found := Names[symbol]; found {
		return name
	}

	if strings.HasPrefix(symbol, "EVAL:") {
		return "Evaluation"
	}

	return "Market"
}
