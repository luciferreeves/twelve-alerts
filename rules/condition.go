package rules

type Values map[string]float64

type Condition interface {
	Matches(previous, current Values) bool
}

type Result struct {
	Active bool
	Fired  bool
}

func Evaluate(condition Condition, previous, current Values, wasActive bool) Result {
	active := condition.Matches(previous, current)

	return Result{
		Active: active,
		Fired:  active && !wasActive,
	}
}

type All []Condition

func (conditions All) Matches(previous, current Values) bool {
	for _, condition := range conditions {
		if !condition.Matches(previous, current) {
			return false
		}
	}

	return true
}

type Any []Condition

func (conditions Any) Matches(previous, current Values) bool {
	for _, condition := range conditions {
		if condition.Matches(previous, current) {
			return true
		}
	}

	return false
}
