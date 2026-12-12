package numbers

import "math"

// Neumaier summation keeps the low bits that would otherwise be lost to rounding.
func Accumulate(sum, remainder, value float64) (float64, float64) {
	total := sum + value
	if math.Abs(sum) >= math.Abs(value) {
		remainder += (sum - total) + value
	} else {
		remainder += (value - total) + sum
	}

	return total, remainder
}
