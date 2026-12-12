package service

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"

	"alerts/app/alerts"
	history "alerts/app/alerts/repository"
	"alerts/app/desk"
	"alerts/app/rules"

	"gorm.io/gorm"
)

func Cards(plans []*rules.Plan, filter, query string) ([]desk.Card, error) {
	result := make([]desk.Card, 0, len(plans))
	for _, plan := range slices.Backward(plans) {
		card, describeError := desk.Describe(plan)
		if describeError != nil {
			return nil, describeError
		}

		if filter != "" && filter != "All" && card.Category != filter {
			continue
		}

		search := card.Title() + " " + strings.Join(card.Symbols, " ") + " " + card.Summary
		if query == "" || strings.Contains(strings.ToLower(search), strings.ToLower(query)) {
			result = append(result, card)
		}
	}

	return result, nil
}

func Events(ctx context.Context, store *gorm.DB, user string, plans []*rules.Plan, limit int) ([]desk.Event, error) {
	names := make(map[string]string, len(plans))
	for _, plan := range plans {
		names[plan.ID] = plan.Name
	}

	records, loadError := history.Recent(ctx, store, user, limit)
	if loadError != nil {
		return nil, loadError
	}

	events := make([]desk.Event, 0, len(records))
	for _, record := range records {
		event, parseError := readEvent(record, names)
		if parseError != nil {
			return nil, parseError
		}
		events = append(events, event)
	}

	return events, nil
}

func readEvent(record alerts.Alert, names map[string]string) (desk.Event, error) {
	var fields struct {
		Price *float64 `json:"price"`
		Title string   `json:"title"`
	}
	if parseError := json.Unmarshal(record.Values, &fields); parseError != nil {
		return desk.Event{}, fmt.Errorf("read alert values: %w", parseError)
	}

	title, active := names[record.RuleID]
	if title == "" {
		title = record.Symbol + " alert"
	}

	event := desk.Event{
		Title:    title,
		Symbol:   record.Symbol,
		Detail:   fields.Title,
		Time:     record.TriggeredAt.UTC(),
		Detected: record.DetectedAt.UTC(),
	}
	if fields.Price != nil {
		event.Value = desk.Price(*fields.Price)
	}
	if active {
		event.Rule = record.RuleID
	}

	return event, nil
}

func Relative(at time.Time) string {
	elapsed := time.Since(at)
	switch {
	case elapsed < time.Minute:
		return "Just now"
	case elapsed < time.Hour:
		return fmt.Sprintf("%dm ago", int(elapsed.Minutes()))
	case elapsed < 24*time.Hour:
		return fmt.Sprintf("%dh ago", int(elapsed.Hours()))
	default:
		return at.Format("2 Jan")
	}
}
