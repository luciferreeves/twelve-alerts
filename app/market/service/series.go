package service

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"net/url"
	"strconv"
	"strings"
	"time"

	"alerts/app/indicators"
	"alerts/utils/numbers"
)

type Row map[string]any

type Day struct {
	Values   Row
	ClosedAt time.Time
}

type Series struct {
	Metadata Metadata `json:"meta"`
	Values   []Row    `json:"values"`
}

func (row Row) Price(field string, fallback float64) float64 {
	value, valid := numbers.Parse(row[field])
	if !valid {
		return fallback
	}

	return value
}

func (row Row) Date() string {
	timestamp, _ := row["datetime"].(string)
	date, _, _ := strings.Cut(timestamp, " ")
	return date
}

func (client *Client) Series(ctx context.Context, endpoint, symbol string, parameters url.Values, expires Expiry) (Series, error) {
	body, fetchError := client.Fetch(ctx, endpoint, symbol, parameters, expires)
	if fetchError != nil {
		return Series{}, fetchError
	}

	var series Series
	if parseError := json.Unmarshal(body, &series); parseError != nil {
		return Series{}, fmt.Errorf("decode %s values: %w", endpoint, parseError)
	}

	return series, nil
}

func (client *Client) Daily(ctx context.Context, symbol, endpoint string, parameters url.Values, count int) (map[string]Day, error) {
	query := make(url.Values)
	maps.Copy(query, parameters)
	query.Set("interval", indicators.Day)
	query.Set("order", "desc")

	rows := make(map[string]Day)
	now := time.Now().UTC()

	for len(rows) < count {
		size := min(MaximumPage, max(DailyPage, count-len(rows)+1))
		query.Set("outputsize", strconv.Itoa(size))

		page, loadError := client.Series(ctx, endpoint, symbol, query, dailyExpiry)
		if loadError != nil {
			return nil, loadError
		}

		var first time.Time
		for _, row := range page.Values {
			date, parseError := time.Parse(time.DateOnly, row.Date())
			if parseError != nil {
				return nil, fmt.Errorf("parse %s date: %w", endpoint, parseError)
			}

			if first.IsZero() || date.Before(first) {
				first = date
			}

			closedAt := page.Metadata.closeOn(date)
			if !now.Before(closedAt) {
				rows[row.Date()] = Day{
					Values:   row,
					ClosedAt: closedAt,
				}
			}
		}

		if len(page.Values) < size || first.IsZero() {
			break
		}

		end := first.AddDate(0, 0, -1).Format(time.DateOnly)
		if previous := query.Get("end_date"); previous != "" && end >= previous {
			break
		}

		query.Set("end_date", end)
	}

	return rows, nil
}
