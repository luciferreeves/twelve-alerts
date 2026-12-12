package rules

import (
	"slices"
	"testing"
)

func mustCompare(t *testing.T, left Operand, operator string, right Operand) Condition {
	t.Helper()

	condition, comparisonError := Compare(left, operator, right)
	if comparisonError != nil {
		t.Fatal(comparisonError)
	}

	return condition
}

func TestFiringSequence(t *testing.T) {
	prices := []float64{3, 2, 1, 2, 3, 4, 1}

	cases := []struct {
		operator      string
		firingIndexes []int
	}{
		{"gt", []int{0, 4}},
		{"gte", []int{0, 3}},
		{"lt", []int{2, 6}},
		{"lte", []int{1, 6}},
		{"crosses_above", []int{4}},
		{"crosses_below", []int{2, 6}},
	}

	for _, test := range cases {
		t.Run(test.operator, func(t *testing.T) {
			condition := mustCompare(t, Reference("price"), test.operator, Constant(2))
			var previous Values
			var result Result
			var fired []int

			for index, price := range prices {
				current := Values{"price": price}
				result = Evaluate(condition, previous, current, result.Active)
				if result.Fired {
					fired = append(fired, index)
				}

				previous = current
			}

			if !slices.Equal(fired, test.firingIndexes) {
				t.Fatalf("fired at %v, want %v", fired, test.firingIndexes)
			}
		})
	}
}

func TestNestedConditions(t *testing.T) {
	price := Reference("price")
	condition := All{
		mustCompare(t, price, "gt", Constant(0)),
		Any{
			mustCompare(t, price, "crosses_above", Reference("average")),
			mustCompare(t, Reference("earnings"), "lt", Constant(5)),
		},
	}

	previous := Values{
		"price":   10,
		"average": 11,
	}

	cases := []struct {
		name    string
		current Values
		want    bool
	}{
		{"moving threshold crosses price", Values{"price": 10, "average": 9}, true},
		{"missing values are not zero", Values{"price": 10}, false},
		{"zero is present", Values{"price": 10, "earnings": 0}, true},
		{"outer condition fails", Values{"price": 0, "earnings": 0}, false},
	}

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			if got := condition.Matches(previous, test.current); got != test.want {
				t.Fatalf("matched %t, want %t", got, test.want)
			}
		})
	}
}

func TestUnknownOperator(t *testing.T) {
	if _, comparisonError := Compare(Reference("price"), "between", Constant(2)); comparisonError == nil {
		t.Fatal("accepted an unknown operator")
	}
}
