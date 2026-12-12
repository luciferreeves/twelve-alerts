package service

import (
	"maps"
	"slices"

	"alerts/app/rules"
)

func (registry *Registry) Watch() ([]*rules.Plan, <-chan struct{}) {
	registry.mutex.RLock()
	defer registry.mutex.RUnlock()

	return slices.Collect(maps.Values(registry.byID)), registry.changed
}
