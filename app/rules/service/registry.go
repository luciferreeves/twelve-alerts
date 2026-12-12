package service

import (
	"context"
	"fmt"
	"slices"
	"sync"

	"alerts/app/rules"
	repository "alerts/app/rules/repository"

	"gorm.io/gorm"
)

type Registry struct {
	mutex    sync.RWMutex
	store    *gorm.DB
	byID     map[string]*rules.Plan
	byUser   map[string][]*rules.Plan
	bySymbol map[string][]*rules.Plan
	changed  chan struct{}
}

func Restore(ctx context.Context, store *gorm.DB) (*Registry, error) {
	records, loadError := repository.All(ctx, store)
	if loadError != nil {
		return nil, loadError
	}

	registry := &Registry{
		store:    store,
		byID:     make(map[string]*rules.Plan),
		byUser:   make(map[string][]*rules.Plan),
		bySymbol: make(map[string][]*rules.Plan),
		changed:  make(chan struct{}),
	}

	for index := range records {
		plan, compileError := rules.Compile(&records[index])
		if compileError != nil {
			return nil, fmt.Errorf("restore rule %s: %w", records[index].ID, compileError)
		}

		registry.add(plan)
	}

	return registry, nil
}

func (registry *Registry) add(plan *rules.Plan) {
	registry.byID[plan.ID] = plan
	registry.byUser[plan.UserID] = append(registry.byUser[plan.UserID], plan)

	for _, symbol := range plan.Symbols {
		registry.bySymbol[symbol] = append(registry.bySymbol[symbol], plan)
	}
}

func (registry *Registry) notify() {
	close(registry.changed)
	registry.changed = make(chan struct{})
}

func (registry *Registry) Plans(userID string) []*rules.Plan {
	registry.mutex.RLock()
	defer registry.mutex.RUnlock()

	return slices.Clone(registry.byUser[userID])
}

func (registry *Registry) List(userID string) []*rules.Rule {
	registry.mutex.RLock()
	defer registry.mutex.RUnlock()

	plans := registry.byUser[userID]
	records := make([]*rules.Rule, len(plans))

	for index, plan := range plans {
		records[index] = plan.Rule
	}

	return records
}

func (registry *Registry) Find(userID, ruleID string) (*rules.Plan, error) {
	registry.mutex.RLock()
	defer registry.mutex.RUnlock()

	return registry.lookup(userID, ruleID)
}

func (registry *Registry) lookup(userID, ruleID string) (*rules.Plan, error) {
	plan, exists := registry.byID[ruleID]
	if !exists || plan.UserID != userID {
		return nil, ErrMissing
	}

	return plan, nil
}

func remove(index map[string][]*rules.Plan, key string, target *rules.Plan) {
	remaining := slices.DeleteFunc(index[key], func(plan *rules.Plan) bool {
		return plan == target
	})

	if len(remaining) == 0 {
		delete(index, key)
		return
	}

	index[key] = remaining
}
