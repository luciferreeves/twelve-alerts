package indicators

import (
	"maps"
	"slices"
)

func StreamNames() []string {
	return slices.Sorted(maps.Keys(defaults))
}

func MultiLineNames() []string {
	return slices.Sorted(maps.Keys(outputs))
}

func Lines(name string) []string {
	if lines, found := outputs[name]; found {
		return slices.Clone(lines)
	}

	return []string{name}
}
