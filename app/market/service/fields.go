package service

import (
	"context"
	"encoding/json"

	"fmt"

	"strconv"
	"strings"
	"time"

	"alerts/app/rules"
	"alerts/utils/numbers"
)

func (client *Client) Fields(ctx context.Context, symbol, endpoint string, paths []string) (rules.Values, error) {
	values := make(rules.Values)
	body, fetchError := client.Fetch(ctx, endpoint, symbol, nil, After(24*time.Hour))

	if missingData(fetchError) {
		return values, nil
	}

	if fetchError != nil {
		return nil, fetchError
	}

	var source any
	if parseError := json.Unmarshal(body, &source); parseError != nil {
		return nil, fmt.Errorf("decode %s fields: %w", endpoint, parseError)
	}

	for _, path := range paths {
		if value, found := lookup(source, path); found {
			values[endpoint+"."+path] = value
		}
	}

	return values, nil
}

func lookup(source any, path string) (float64, bool) {
	for part := range strings.SplitSeq(path, ".") {
		switch current := source.(type) {
		case map[string]any:
			source = current[part]
		case []any:
			index, parseError := strconv.Atoi(part)
			if parseError != nil || index < 0 || index >= len(current) {
				return 0, false
			}

			source = current[index]
		default:
			return 0, false
		}
	}

	return numbers.Parse(source)
}
