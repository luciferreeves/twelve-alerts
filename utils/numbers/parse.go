package numbers

import (
	"encoding/json"
	"math"
	"strconv"
)

func Parse(value any) (float64, bool) {
	var number float64
	var parseError error

	switch typed := value.(type) {
	case float64:
		number = typed
	case string:
		number, parseError = strconv.ParseFloat(typed, 64)
	case json.Number:
		number, parseError = typed.Float64()
	default:
		return 0, false
	}

	return number, parseError == nil && !math.IsInf(number, 0) && !math.IsNaN(number)
}
