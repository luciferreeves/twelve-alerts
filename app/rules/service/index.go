package service

import "alerts/app/rules"

type Index struct {
	plans   map[string]*rules.Plan
	symbols map[string][]*rules.Plan
}

func (index Index) Contains(plan *rules.Plan) bool {
	return index.plans[plan.ID] == plan
}

func (index Index) ForSymbol(symbol string) []*rules.Plan {
	return index.symbols[symbol]
}

func (registry *Registry) Read(visit func(Index) error) error {
	registry.mutex.RLock()
	defer registry.mutex.RUnlock()

	return visit(Index{
		plans:   registry.byID,
		symbols: registry.bySymbol,
	})
}
