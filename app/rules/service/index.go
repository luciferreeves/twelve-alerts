package service

import "alerts/app/rules"

type Index struct {
	symbols map[string][]*rules.Plan
}

func (index Index) ForSymbol(symbol string) []*rules.Plan {
	return index.symbols[symbol]
}

func (registry *Registry) Read(visit func(Index) error) error {
	registry.mutex.RLock()
	defer registry.mutex.RUnlock()

	return visit(Index{
		symbols: registry.bySymbol,
	})
}
