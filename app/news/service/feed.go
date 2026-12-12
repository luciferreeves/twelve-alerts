package service

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"slices"
	"strconv"
	"time"

	market "alerts/app/market/service"
	"alerts/app/news"
)

const (
	Period   = time.Minute
	pageSize = 10
)

func (service Service) recent(ctx context.Context, symbol string, since time.Time) ([]news.Item, error) {
	var items []news.Item
	seen := make(map[string]bool)
	now := time.Now().UTC()

	for page := 1; ; page++ {
		query := url.Values{
			"page":       {strconv.Itoa(page)},
			"outputsize": {strconv.Itoa(pageSize)},
		}
		body, fetchError := service.Client.Fetch(ctx, "press_releases", symbol, query, market.After(Period))
		if fetchError != nil {
			return nil, fetchError
		}

		var response struct {
			Items []news.Item `json:"press_releases"`
		}

		if decodeError := json.Unmarshal(body, &response); decodeError != nil {
			return nil, fmt.Errorf("decode press releases: %w", decodeError)
		}

		complete := len(response.Items) < pageSize
		previous := len(items)
		for _, item := range response.Items {
			if item.Published.Before(since) {
				complete = true
				continue
			}

			if item.ID == "" || seen[item.ID] || item.Published.After(now) {
				continue
			}

			seen[item.ID] = true
			items = append(items, item)
		}

		if complete || len(items) == previous {
			break
		}
	}

	slices.SortFunc(items, func(left, right news.Item) int {
		return cmp.Or(left.Published.Compare(right.Published), cmp.Compare(left.ID, right.ID))
	})
	return items, nil
}
