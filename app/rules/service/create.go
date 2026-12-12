package service

import (
	"context"
	"crypto/rand"

	"alerts/app/rules"
	repository "alerts/app/rules/repository"
	"alerts/utils/collections"
)

func (registry *Registry) Create(ctx context.Context, userID string, definition rules.Definition) (string, error) {
	definition.Symbols = collections.Unique(definition.Symbols)

	record := &rules.Rule{
		ID:         rand.Text(),
		UserID:     userID,
		Definition: definition,
	}

	plan, compileError := rules.Compile(record)
	if compileError != nil {
		return "", Invalid{compileError}
	}

	registry.mutex.Lock()
	defer registry.mutex.Unlock()

	if createError := repository.Create(ctx, registry.store, record); createError != nil {
		return "", createError
	}

	registry.add(plan)
	registry.notify()
	return record.ID, nil
}
