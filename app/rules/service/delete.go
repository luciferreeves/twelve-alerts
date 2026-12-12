package service

import (
	"context"

	repository "alerts/app/rules/repository"
)

func (registry *Registry) Delete(ctx context.Context, userID, ruleID string) error {
	registry.mutex.Lock()
	defer registry.mutex.Unlock()

	plan, findError := registry.lookup(userID, ruleID)
	if findError != nil {
		return findError
	}

	if deleteError := repository.Delete(ctx, registry.store, plan.Rule); deleteError != nil {
		return deleteError
	}

	delete(registry.byID, ruleID)
	remove(registry.byUser, userID, plan)

	for _, symbol := range plan.Symbols {
		remove(registry.bySymbol, symbol, plan)
	}

	registry.notify()
	return nil
}
