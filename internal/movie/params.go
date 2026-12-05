package movie

const (
	FailFromIsLessThanOne   = "from_is_less_than_one"
	FailFromIsGreaterThanTo = "from_is_greater_than_to"
	FailRangeTooLarge       = "range_to_large"
	AllGood                 = "kakadu" //пасхалочка
	MaxRange                = 10_000
)

func ValidateRange(from, to int) string {
	if from < 1 {
		return FailFromIsLessThanOne
	}
	if from > to {
		return FailFromIsGreaterThanTo
	}
	if (to - from + 1) > MaxRange {
		return FailRangeTooLarge
	}

	return AllGood
}
